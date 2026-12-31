// Package query analyzes the query structs. It checks how they are
// written, but not their SQL, that is done by the postgres package.
package query

import (
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"strings"
)

// Query is the result of analyzing a query struct.
type Query struct {
	// The name of the query struct.
	Name string
	// The field with the "rel" tag.
	Rel *Field
	// Says how the rows are passed to Rel.
	Target Target
	// If the target is an iterator that is an interface, the
	// name of its method. If it's a function the name is empty.
	IterMethod string
	// The type of a single row, i.e. the type of
	// Rel, of its elements, or of the iterator's argument.
	RowType types.Type
	// Indicates whether RowType is a record, i.e. a struct, or a pointer to
	// one, whose fields are the columns. If not, the row is a single column.
	IsRecord bool
	// The table, as written in the "rel" tag.
	Table string
	// The alias of the table, or an empty string.
	Alias string
	// The columns to be selected.
	Columns []*Column
	// The conditions of the WHERE clause.
	Where []*Cond
}

// Target says how the result's rows are passed to a field.
type Target uint

const (
	ONE      Target = iota // the field is the only row
	SLICE                  // the rows are appended to the field
	ITERATOR               // the field is called with each of the rows
)

// Field is a field of a query struct, or of a struct nested in it.
type Field struct {
	// The names of the fields that lead to the field, e.g. "Where.Id".
	Path string
	// The field's type.
	Type types.Type
	// The value of the field's "sql", or "rel", tag.
	Tag string
	// The position of the field in the source code.
	Pos token.Position
}

// Column is a field into which a column is scanned.
type Column struct {
	*Field
	// The expression to be selected.
	SQL string
}

// Cond is a condition, or a group of conditions, of a WHERE clause.
type Cond struct {
	*Field
	// Indicates whether the condition is joined
	// with the previous one by OR, instead of by AND.
	Or bool
	// The SQL of the condition, split by its "$" placeholders.
	Parts []string
	// The fields with the values of the placeholders.
	Values []*Field
	// If not empty, then this is a group of conditions
	// in parentheses, and Parts and Values are empty.
	Group []*Cond
}

const rxIdent = `(?:[A-Za-z_]\w*|"(?:[^"]|"")+")`

var (
	rxTable = regexp.MustCompile(`^(` + rxIdent + `(?:\.` + rxIdent + `)*)(?:\s+(?:(?i:AS)\s+)?(` + rxIdent + `))?$`)
	rxName  = regexp.MustCompile(`^` + rxIdent + `$`)
	// The names that say how a group of conditions is joined with the
	// previous condition. The number is for when there are more of them.
	rxGroupName = regexp.MustCompile(`^(And|Or)\d*$`)

	rxLastName = regexp.MustCompile(rxIdent + `$`)
	rxColumn   = regexp.MustCompile(`^` + rxIdent + `(?:\.` + rxIdent + `)*$`)
)

// analyzer holds the state of the analysis of a single query struct.
type analyzer struct {
	fset *token.FileSet
	pkg  *types.Package
	q    *Query
}

// Analyze analyzes the given query struct.
func Analyze(fset *token.FileSet, named *types.Named) (*Query, error) {
	a := &analyzer{
		fset: fset,
		pkg:  named.Obj().Pkg(),
		q:    &Query{Name: named.Obj().Name()},
	}

	st := named.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := a.field("", st, i, "rel")
		switch {
		case f.Tag != "" && a.q.Rel != nil:
			return nil, &Error{Code: ERR_REL_DUPLICATE, Field: f}
		case f.Tag != "":
			a.q.Rel = f
		case f.Path == "Where":
			if err := a.where(f); err != nil {
				return nil, err
			}
		default:
			return nil, &Error{Code: ERR_FIELD_UNKNOWN, Field: f}
		}
	}
	if a.q.Rel == nil {
		pos := fset.Position(named.Obj().Pos())
		return nil, &Error{Code: ERR_REL_MISSING, Field: &Field{Path: a.q.Name, Pos: pos}}
	}
	if err := a.rel(); err != nil {
		return nil, err
	}
	return a.q, nil
}

// field returns the i-th field of st. The parent is the path of the field
// that contains st. The key is that of the tag to be stored in the result.
func (a *analyzer) field(parent string, st *types.Struct, i int, key string) *Field {
	v := st.Field(i)
	return &Field{
		Path: strings.TrimPrefix(parent+"."+v.Name(), "."),
		Type: v.Type(),
		Tag:  strings.TrimSpace(reflect.StructTag(st.Tag(i)).Get(key)),
		Pos:  a.fset.Position(v.Pos()),
	}
}

// rel analyzes the field with the "rel" tag.
func (a *analyzer) rel() error {
	if err := a.target(); err != nil {
		return err
	}

	typ := a.q.RowType
	if p, ok := typ.Underlying().(*types.Pointer); ok {
		typ = p.Elem()
	}
	st, isStruct := typ.Underlying().(*types.Struct)
	if isStruct && !IsTime(typ) && (hasTags(st) || !HasOwnConversion(typ)) {
		return a.record(st)
	}
	return a.value()
}

// target analyzes the type of the field with the "rel" tag.
func (a *analyzer) target() error {
	a.q.RowType = a.q.Rel.Type
	switch t := a.q.Rel.Type.Underlying().(type) {
	case *types.Slice:
		if !isByte(t.Elem()) && !HasOwnConversion(a.q.Rel.Type) {
			a.q.Target = SLICE
			a.q.RowType = t.Elem()
		}
	case *types.Signature:
		if !isIterator(t) {
			return &Error{Code: ERR_REL_TYPE, Field: a.q.Rel}
		}
		a.q.Target = ITERATOR
		a.q.RowType = t.Params().At(0).Type()
	case *types.Interface:
		if t.Empty() {
			break // a column of any type
		}
		if t.NumMethods() != 1 || !isIterator(t.Method(0).Signature()) {
			return &Error{Code: ERR_REL_TYPE, Field: a.q.Rel}
		}
		m := t.Method(0)
		if !m.Exported() && m.Pkg() != a.pkg {
			return &Error{Code: ERR_REL_TYPE, Field: a.q.Rel}
		}
		a.q.Target = ITERATOR
		a.q.IterMethod = m.Name()
		a.q.RowType = m.Signature().Params().At(0).Type()
	}
	return nil
}

// isIterator reports whether or not sig is "func(T) error".
func isIterator(sig *types.Signature) bool {
	return sig.Params().Len() == 1 && !sig.Variadic() &&
		sig.Results().Len() == 1 &&
		types.Identical(sig.Results().At(0).Type(), types.Universe.Lookup("error").Type())
}

// hasTags reports whether or not any of the fields has an "sql" tag.
func hasTags(st *types.Struct) bool {
	for i := range st.NumFields() {
		if reflect.StructTag(st.Tag(i)).Get("sql") != "" {
			return true
		}
	}
	return false
}

// record analyzes the "rel" tag and the fields of the record.
func (a *analyzer) record(st *types.Struct) error {
	rel := a.q.Rel
	m := rxTable.FindStringSubmatch(rel.Tag)
	if m == nil {
		return &Error{Code: ERR_REL_TAG, Field: rel}
	}
	a.q.IsRecord = true
	a.q.Table, a.q.Alias = m[1], m[2]

	for i := range st.NumFields() {
		f := a.field(rel.Path, st, i, "sql")
		if f.Tag == "" || f.Tag == "-" {
			continue
		}
		sql, opts, err := splitTag(f)
		if err != nil {
			return err
		}
		if err := a.column(f, sql, opts); err != nil {
			return err
		}
	}
	if len(a.q.Columns) == 0 {
		return &Error{Code: ERR_REL_EMPTY, Field: rel}
	}
	return nil
}

// value analyzes the "rel" tag of a field that's not a record. The
// tag is the same as that of a record except that it includes the column.
func (a *analyzer) value() error {
	rel := a.q.Rel
	sql, opts, err := splitTag(rel)
	if err != nil {
		return err
	}
	m := rxTable.FindStringSubmatch(sql)
	if m == nil {
		return &Error{Code: ERR_REL_COLUMN, Field: rel}
	}
	column := rxLastName.FindString(m[1])
	if column == m[1] {
		return &Error{Code: ERR_REL_COLUMN, Field: rel}
	}
	a.q.Table = strings.TrimSuffix(m[1], "."+column)
	a.q.Alias = m[2]

	f := *rel
	f.Type = a.q.RowType
	return a.column(&f, column, opts)
}

// column adds the column, or the expression, with the given options.
func (a *analyzer) column(f *Field, sql string, opts []string) error {
	if rxName.MatchString(sql) {
		qualifier := a.q.Alias
		if qualifier == "" {
			qualifier = a.q.Table
		}
		sql = qualifier + "." + sql
	}

	for _, opt := range opts {
		switch {
		case opt == "nullempty":
			// only for writing
		case opt == "coalesce":
			zero, ok := zeroLiteral(f.Type)
			if !ok {
				return &Error{Code: ERR_COALESCE_TYPE, Field: f}
			}
			sql = "COALESCE(" + sql + ", " + zero + ")"
		case strings.HasPrefix(opt, "coalesce(") && strings.HasSuffix(opt, ")"):
			sql = "COALESCE(" + sql + ", " + opt[len("coalesce("):]
		case len(opt) > 1 && opt[0] == '-' && strings.Trim(opt[1:], "rwsiuf") == "":
			if strings.ContainsAny(opt, "rs") {
				return nil // not to be selected
			}
		default:
			return &Error{Code: ERR_OPTION_UNKNOWN, Field: f, Value: opt}
		}
	}
	a.q.Columns = append(a.q.Columns, &Column{Field: f, SQL: sql})
	return nil
}

// zeroLiteral returns the SQL literal of the zero value of t.
func zeroLiteral(t types.Type) (lit string, ok bool) {
	b, ok := t.Underlying().(*types.Basic)
	switch {
	case ok && b.Info()&types.IsString != 0:
		return "''", true
	case ok && b.Info()&types.IsNumeric != 0:
		return "0", true
	case ok && b.Info()&types.IsBoolean != 0:
		return "false", true
	}
	return "", false
}

// where analyzes the Where field.
func (a *analyzer) where(where *Field) (err error) {
	st, ok := where.Type.Underlying().(*types.Struct)
	if !ok {
		return &Error{Code: ERR_WHERE_TYPE, Field: where}
	}
	a.q.Where, err = a.conds(where, st)
	return err
}

// conds analyzes the conditions in st, which is the type of the parent.
func (a *analyzer) conds(parent *Field, st *types.Struct) (conds []*Cond, err error) {
	if st.NumFields() == 0 {
		return nil, &Error{Code: ERR_WHERE_TYPE, Field: parent}
	}

	for i := range st.NumFields() {
		c := &Cond{Field: a.field(parent.Path, st, i, "sql")}
		switch v := reflect.StructTag(st.Tag(i)).Get("bool"); {
		case v != "" && (v != "or" || i == 0):
			return nil, &Error{Code: ERR_BOOL_TAG, Field: c.Field, Value: v}
		case v == "or":
			c.Or = true
		}

		sub := structOfFields(c.Type)
		if m := rxGroupName.FindStringSubmatch(st.Field(i).Name()); m != nil && c.Tag == "" && sub != nil {
			isOr := m[1] == "Or"
			if (isOr && i == 0) || (!isOr && c.Or) {
				return nil, &Error{Code: ERR_GROUP_NAME, Field: c.Field}
			}
			c.Or = isOr
		}

		switch {
		case c.Tag == "" && sub == nil:
			return nil, &Error{Code: ERR_WHERE_TAG, Field: c.Field}
		case c.Tag == "":
			c.Group, err = a.conds(c.Field, sub)
		default:
			err = a.cond(c, sub)
		}
		if err != nil {
			return nil, err
		}
		if st.NumFields() > 1 && c.Group == nil && hasOr(c.Tag) {
			c.Parts[0] = "(" + c.Parts[0]
			c.Parts[len(c.Parts)-1] += ")"
		}
		conds = append(conds, c)
	}
	return conds, nil
}

// cond analyzes the tag of the condition. If the values of
// the condition are the fields of a struct, then sub is that struct.
func (a *analyzer) cond(c *Cond, sub *types.Struct) (err error) {
	if c.Parts, err = splitValues(c.Field); err != nil {
		return err
	}
	placeholders := len(c.Parts) - 1

	switch {
	case isDirective(c.Type, "Column"):
		if placeholders > 0 {
			return &Error{Code: ERR_COLUMN_VALUE, Field: c.Field}
		}
	case sub != nil:
		if placeholders != sub.NumFields() {
			return &Error{Code: ERR_VALUE_COUNT, Field: c.Field}
		}
		for i := range placeholders {
			c.Values = append(c.Values, a.field(c.Path, sub, i, "sql"))
		}
	case placeholders == 0: // the value goes to the end
		op := " "
		if rxColumn.MatchString(c.Tag) {
			op = " = "
		}
		c.Parts = []string{c.Tag + op, ""}
		c.Values = []*Field{c.Field}
	default:
		for range placeholders {
			c.Values = append(c.Values, c.Field)
		}
	}
	return nil
}
