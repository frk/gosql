// Package query analyzes the query structs. It checks how they are
// written, but not their SQL, that is done by the postgres package.
package query

import (
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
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
	// "EXISTS" or "NOT EXISTS" if the query only checks whether there
	// are any rows, or else an empty string.
	Exists string
	// The fields nested in the record that are pointers to other records.
	NestedPtrs []*Nested
	// The queries of the WITH clause.
	With []*CTE
	// The joined relations.
	Joins []*Clause
	// The conditions of the WHERE and HAVING clauses.
	Where, Having []*Cond
	// The UNION, INTERSECT and EXCEPT clauses.
	SetOps []*SetOp
	// The names of the selected tables, by the names with which their
	// columns are qualified. Those with a schema are not included.
	Tables map[string]string
	// The FOR UPDATE, FOR SHARE, etc. clauses.
	Locks []*Clause
	// The directives with the other clauses, or nil.
	Distinct, GroupBy, Window, OrderBy *Field
	// The arguments of LIMIT and OFFSET, or nil.
	Limit, Offset *Limit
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
	// The column's name in the result, as written in the
	// tag, or an empty string if it's an expression without one.
	Name string
	// Indicates whether the "coalesce" option was used.
	IsCoalesced bool
	// The name of the column's relation, or an empty
	// string if an expression other than a column is selected.
	Relation string
	// The column's name in the relation.
	Source string
	// Indicates whether the column belongs to a relation
	// whose rows can be missing because of an outer join.
	IsOuter bool
	// The innermost of the pointers that contain the field, or nil.
	Parent *Nested
}

// Nested is a field of the record that is a pointer to another record.
type Nested struct {
	*Field
	// The name of the relation to which the record's
	// columns belong, if the field's tag has one.
	Relation string
	// Indicates whether the rows of the relation can be missing because of
	// an outer join. The field is then nil if the row is missing.
	IsOptional bool
	// The innermost of the pointers that contain the field, or nil.
	Parent *Nested
}

// IsInside reports whether or not n contains the field of the column.
func (c *Column) IsInside(n *Nested) bool {
	p := c.Parent
	for p != nil && p != n {
		p = p.Parent
	}
	return p != nil
}

// ResultName returns the name by which other queries can select c.
func (c *Column) ResultName() string {
	return relationName(c.Name)
}

// Optional returns the innermost pointer that
// is optional, starting with n, or nil if there's none.
func (n *Nested) Optional() *Nested {
	for n != nil && !n.IsOptional {
		n = n.Parent
	}
	return n
}

// Cond is a condition, or a group of conditions, of a WHERE or a HAVING
// clause.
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

	rxAlias    = regexp.MustCompile(`^(.+?)\s+(?i:AS)\s+(` + rxIdent + `)$`)
	rxLastName = regexp.MustCompile(rxIdent + `$`)
	rxColumn   = regexp.MustCompile(`^` + rxIdent + `(?:\.` + rxIdent + `)*$`)
)

// analyzer holds the state of the analysis of a single
// query struct, or of a query struct nested in another one.
type analyzer struct {
	fset *token.FileSet
	pkg  *types.Package
	q    *Query
}

// Analyze analyzes the given query struct.
func Analyze(fset *token.FileSet, named *types.Named) (*Query, error) {
	a := &analyzer{fset: fset, pkg: named.Obj().Pkg()}
	self := &Field{Path: named.Obj().Name(), Pos: fset.Position(named.Obj().Pos())}
	return a.query(self, "", named.Underlying().(*types.Struct))
}

// query analyzes the fields of a query struct. The self is the
// struct itself. The path is that of the field if it's a nested one.
func (a *analyzer) query(self *Field, path string, st *types.Struct) (*Query, error) {
	a = &analyzer{fset: a.fset, pkg: a.pkg, q: &Query{Name: self.Path}}
	for i := range st.NumFields() {
		f := a.field(path, st, i, "rel")
		switch {
		case f.Tag != "" && a.q.Rel != nil:
			return nil, &Error{Code: ERR_REL_DUPLICATE, Field: f}
		case f.Tag != "":
			a.q.Rel = f
		default:
			if err := a.clause(a.field(path, st, i, "sql")); err != nil {
				return nil, err
			}
		}
	}
	if a.q.Rel == nil {
		return nil, &Error{Code: ERR_REL_MISSING, Field: self}
	}
	if err := a.rel(); err != nil {
		return nil, err
	}
	a.relations()
	return a.q, nil
}

// Name returns the name of the field itself.
func (f *Field) Name() string {
	return f.Path[strings.LastIndex(f.Path, ".")+1:]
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
	switch a.q.Rel.Name() {
	case "Count", "Exists", "NotExists":
		return a.aggregate()
	}
	if err := a.target(); err != nil {
		return err
	}

	typ := a.q.RowType
	if p, ok := typ.Underlying().(*types.Pointer); ok {
		typ = p.Elem()
	}
	st, isStruct := typ.Underlying().(*types.Struct)
	if isStruct && !IsTime(typ) && (hasTags(st) || !HasOwnConversion(typ)) {
		return a.record(typ)
	}
	return a.value()
}

// aggregate analyzes the "rel" tag of a field whose name says that
// it's not for the rows, but for their number, or for their existence.
func (a *analyzer) aggregate() error {
	rel := a.q.Rel
	if f := a.notWithAggregate(); f != nil {
		return &Error{Code: ERR_CLAUSE_AGGREGATE, Field: f, Value: rel.Name()}
	}
	m := rxTable.FindStringSubmatch(rel.Tag)
	if m == nil {
		return &Error{Code: ERR_REL_TAG, Field: rel}
	}
	a.q.Table, a.q.Alias = m[1], m[2]
	a.q.RowType = rel.Type

	info, sql, name := types.IsBoolean, "1", "exists"
	switch rel.Name() {
	case "Count":
		info, sql, name = types.IsInteger, "COUNT(*)", "count"
	case "Exists":
		a.q.Exists = "EXISTS"
	case "NotExists":
		name = "not_exists"
		a.q.Exists = "NOT EXISTS"
	}
	if b, ok := rel.Type.Underlying().(*types.Basic); !ok || b.Info()&info == 0 {
		return &Error{Code: ERR_AGGREGATE_TYPE, Field: rel}
	}
	a.q.Columns = []*Column{{Field: rel, SQL: sql, Name: name}}
	return nil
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
func (a *analyzer) record(typ types.Type) error {
	rel := a.q.Rel
	m := rxTable.FindStringSubmatch(rel.Tag)
	if m == nil {
		return &Error{Code: ERR_REL_TAG, Field: rel}
	}
	a.q.IsRecord = true
	a.q.Table, a.q.Alias = m[1], m[2]

	prefix := a.q.Alias
	if prefix == "" {
		prefix = a.q.Table
	}
	if err := a.fields(rel.Path, typ, prefix+".", nil, nil); err != nil {
		return err
	}
	if len(a.q.Columns) == 0 {
		return &Error{Code: ERR_REL_EMPTY, Field: rel}
	}
	return nil
}

// fields analyzes the fields of the record, or of a struct nested in it. The
// prefix is that of the columns, it includes the relation. The parents are the
// types of the structs that contain the struct, and parent is the innermost
// pointer that contains it.
func (a *analyzer) fields(path string, typ types.Type, prefix string, parents []types.Type, parent *Nested) error {
	st := typ.Underlying().(*types.Struct)
	parents = append(parents, typ)

	for i := range st.NumFields() {
		f := a.field(path, st, i, "sql")
		if f.Tag == "" || f.Tag == "-" {
			continue
		}
		if v := st.Field(i); !v.Exported() && v.Pkg() != a.pkg {
			return &Error{Code: ERR_FIELD_UNEXPORTED, Field: f}
		}
		sql, opts, err := splitTag(f)
		if err != nil {
			return err
		}
		columns, isNested := strings.CutSuffix(sql, "*")
		if !isNested {
			alias := ""
			if m := rxAlias.FindStringSubmatch(sql); m != nil {
				sql, alias = m[1], m[2]
			}
			if rxName.MatchString(sql) {
				sql = prefix + sql
			}
			if err := a.column(f, sql, alias, opts, parent); err != nil {
				return err
			}
			continue
		}

		// The columns of a nested struct are either those of another
		// relation, e.g. "u.*", or they only have a prefix, e.g. "address_*".
		if !strings.Contains(columns, ".") {
			columns = prefix + columns
		}
		if err := a.nested(f, columns, opts, parents, parent); err != nil {
			return err
		}
	}
	return nil
}

// nested analyzes a field of the record whose tag ends with "*".
func (a *analyzer) nested(f *Field, prefix string, opts []string, parents []types.Type, parent *Nested) error {
	for _, opt := range opts {
		if !isModeOption(opt) {
			return &Error{Code: ERR_OPTION_UNKNOWN, Field: f, Value: opt}
		}
		if strings.ContainsAny(opt, "rs") {
			return nil // not to be selected
		}
	}

	typ := f.Type
	ptr, isPtr := typ.Underlying().(*types.Pointer)
	if isPtr {
		typ = ptr.Elem()
	}
	if _, ok := typ.Underlying().(*types.Struct); !ok {
		return &Error{Code: ERR_NESTED_TYPE, Field: f}
	}
	isSame := func(p types.Type) bool { return types.Identical(p, typ) }
	if slices.ContainsFunc(parents, isSame) {
		return &Error{Code: ERR_NESTED_RECURSIVE, Field: f}
	}
	if isPtr {
		parent = &Nested{Field: f, Parent: parent}
		if relation, ok := strings.CutSuffix(prefix, "."); ok {
			parent.Relation = relationName(relation)
		}
		a.q.NestedPtrs = append(a.q.NestedPtrs, parent)
	}
	return a.fields(f.Path, typ, prefix, parents, parent)
}

// isModeOption reports whether or not opt is
// an option like "-w", that excludes a field from some of the queries.
func isModeOption(opt string) bool {
	return len(opt) > 1 && opt[0] == '-' && strings.Trim(opt[1:], "rwsiuf") == ""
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

	qualifier := a.q.Alias
	if qualifier == "" {
		qualifier = a.q.Table
	}

	f := *rel
	f.Type = a.q.RowType
	return a.column(&f, qualifier+"."+column, "", opts, nil)
}

// column adds the column, or the expression, with
// the given options. The alias can be an empty string.
func (a *analyzer) column(f *Field, sql, alias string, opts []string, parent *Nested) error {
	c := &Column{Field: f, SQL: sql, Parent: parent}
	if rxColumn.MatchString(sql) {
		column := rxLastName.FindString(sql)
		c.Relation = relationName(strings.TrimSuffix(sql, "."+column))
		c.Source = relationName(column)
		c.Name = column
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
			c.SQL = "COALESCE(" + sql + ", " + zero + ")"
			c.IsCoalesced = true
		case strings.HasPrefix(opt, "coalesce(") && strings.HasSuffix(opt, ")"):
			c.SQL = "COALESCE(" + sql + ", " + opt[len("coalesce("):]
			c.IsCoalesced = true
		case isModeOption(opt):
			if strings.ContainsAny(opt, "rs") {
				return nil // not to be selected
			}
		default:
			return &Error{Code: ERR_OPTION_UNKNOWN, Field: f, Value: opt}
		}
	}
	if alias != "" {
		c.SQL += " AS " + alias
		c.Name = alias
	}
	a.q.Columns = append(a.q.Columns, c)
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

// conds analyzes the conditions in st, which is the type of the parent.
func (a *analyzer) conds(parent *Field, st *types.Struct) (conds []*Cond, err error) {
	if st.NumFields() == 0 {
		return nil, &Error{Code: ERR_STRUCT_TYPE, Field: parent}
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
			return nil, &Error{Code: ERR_TAG_MISSING, Field: c.Field}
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
	case directive(c.Type) != "" && directive(c.Type) != "Column":
		return &Error{Code: ERR_FIELD_UNKNOWN, Field: c.Field}
	case directive(c.Type) == "Column":
		if placeholders > 0 {
			return &Error{Code: ERR_NO_VALUE, Field: c.Field}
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
