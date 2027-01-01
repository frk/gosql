package query

import (
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"strings"
)

// Filter is a struct with which end-users can filter the results of a query.
type Filter struct {
	// The struct itself, or the field of a query with its type.
	*Field
	// The name of the type.
	Name string
	// A query that selects all of the columns that can be used.
	Query *Query
	// The columns in the same order as in the query.
	Columns []*FilterColumn
	// The directive with the column for the full text search, or nil.
	Search *Field
}

// FilterColumn is a column that end-users can use.
type FilterColumn struct {
	*Column
	// The name by which it's known to end-users.
	Key string
	// The name of the method that adds a condition for it.
	Method string
}

// filterPkg is the package with the type that's embedded by all filters.
const filterPkg = "github.com/frk/gosql/v2/filter"

// IsFilter reports whether or not t is a filter.
func IsFilter(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || !strings.HasPrefix(strings.ToLower(named.Obj().Name()), "filter") {
		return false
	}
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	return slices.ContainsFunc(slices.Collect(st.Fields()), isParams)
}

// isParams reports whether or not v is the embedded filter.Params.
func isParams(v *types.Var) bool {
	return v.Embedded() && types.Unalias(v.Type()).String() == filterPkg+".Params"
}

// AnalyzeFilter analyzes the filter struct.
func AnalyzeFilter(fset *token.FileSet, named *types.Named, opts *Options) (*Filter, error) {
	self := &Field{
		Path: named.Obj().Name(),
		Type: named,
		Pos:  fset.Position(named.Obj().Pos()),
	}
	return (&analyzer{fset: fset, pkg: named.Obj().Pkg(), opts: opts}).filter(self)
}

// rxKey matches the keys that are allowed by the package fql.
var rxKey = regexp.MustCompile(`^[\pL_][\pL\d_]*(?:\.[\pL_][\pL\d_]*)*$`)

// filter analyzes the struct that is the type of self.
func (a *analyzer) filter(self *Field) (*Filter, error) {
	named := types.Unalias(self.Type).(*types.Named)
	st := named.Underlying().(*types.Struct)
	a = &analyzer{fset: a.fset, pkg: a.pkg, opts: a.opts, q: &Query{Name: self.Path}, skip: "f"}
	f := &Filter{Field: self, Name: named.Obj().Name(), Query: a.q}

	var extra *Field
	names := []string{"ParseFilter", "ParseSort", "TextSearch", "Limit", "Offset", "Page"}
	for i := range st.NumFields() {
		names = append(names, st.Field(i).Name())
		rel, sql := a.field("", st, i, "rel"), a.field("", st, i, "sql")
		switch {
		case isParams(st.Field(i)):
			// nothing to analyze
		case rel.Tag != "" && a.q.Rel != nil:
			return nil, &Error{Code: ERR_REL_DUPLICATE, Field: rel}
		case rel.Tag != "":
			a.q.Rel = rel
		case directive(sql.Type) == "TextSearch" && f.Search == nil:
			f.Search = sql
			if err := checkText(sql); err != nil {
				return nil, err
			}
		case sql.Name() == "Extra" && structOfFields(sql.Type) != nil:
			extra = sql
		default:
			return nil, &Error{Code: ERR_FIELD_UNKNOWN, Field: sql}
		}
	}
	if a.q.Rel == nil {
		return nil, &Error{Code: ERR_REL_MISSING, Field: self}
	}
	if err := a.relFunc(nil); err != nil {
		return nil, err
	}
	if err := a.rel(); err != nil {
		return nil, err
	}
	if !a.q.IsRecord || a.q.Target != ONE {
		return nil, &Error{Code: ERR_FILTER_RECORD, Field: a.q.Rel}
	}
	if extra != nil {
		if err := a.fields(extra.Path, extra.Type, a.relation()+".", nil, nil); err != nil {
			return nil, err
		}
	}
	a.relations()

	keys := make(map[string]bool)
	for _, c := range a.q.Columns {
		_, path, _ := strings.Cut(c.Path, ".")
		fc := &FilterColumn{
			Column: c,
			Key:    a.key(st, strings.Split(c.Path, ".")),
			Method: strings.ReplaceAll(path, ".", ""),
		}
		switch {
		case c.Aggregate != "":
			continue // it can't be used in WHERE
		case fc.Key == "":
			continue // it's hidden from the end-users
		case !rxKey.MatchString(fc.Key):
			return nil, &Error{Code: ERR_FILTER_KEY, Field: c.Field, Value: fc.Key}
		case keys[fc.Key]:
			return nil, &Error{Code: ERR_FILTER_KEY_DUPLICATE, Field: c.Field, Value: fc.Key}
		}
		keys[fc.Key] = true
		for slices.Contains(names, fc.Method) {
			fc.Method += "Column"
		}
		names = append(names, fc.Method)
		f.Columns = append(f.Columns, fc)
	}
	a.q.Columns = nil
	for _, fc := range f.Columns {
		c := *fc.Column
		if c.Ident == "" { // it's going to be an operand
			c.Expr = "(" + c.Expr + ")"
		}
		c.SQL = c.Expr
		fc.Column = &c
		a.q.Columns = append(a.q.Columns, &c)
	}
	if len(f.Columns) == 0 {
		return nil, &Error{Code: ERR_REL_EMPTY, Field: a.q.Rel}
	}
	return f, nil
}

// key returns the joined names that the fields of the path have in the tags
// for keys. The first of the fields, which is in st, is not included. It
// returns an empty string if one of the fields is hidden by its tag.
func (a *analyzer) key(st *types.Struct, path []string) string {
	var names []string
	for i, field := range path {
		for j := range st.NumFields() {
			v := st.Field(j)
			if v.Name() != field {
				continue
			}
			tag := reflect.StructTag(st.Tag(j)).Get(a.opts.KeyTag)
			name, _, _ := strings.Cut(tag, ",")
			switch {
			case i == 0, name == "" && v.Embedded():
				// it has no name of its own
			case tag == "-":
				return ""
			case name == "":
				names = append(names, field)
			default:
				names = append(names, name)
			}

			typ := v.Type()
			if ptr, ok := typ.Underlying().(*types.Pointer); ok {
				typ = ptr.Elem()
			}
			if i < len(path)-1 {
				st = typ.Underlying().(*types.Struct)
			}
			break
		}
	}
	if a.opts.KeyBaseOnly && len(names) > 0 {
		return names[len(names)-1]
	}
	return strings.Join(names, a.opts.KeySeparator)
}

// filterClause analyzes a field with a filter.
func (a *analyzer) filterClause(f *Field) (err error) {
	switch {
	case a.isNested || a.q.Kind == INSERT || a.q.Kind == MERGE:
		return &Error{Code: ERR_FILTER_NESTED, Field: f}
	case a.q.Filter != nil:
		return &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
	}
	a.q.Filter, err = a.filter(f)
	return err
}

// checkFilter checks that the filter, and Total, can be used with the query.
func (a *analyzer) checkFilter() error {
	q := a.q
	if q.Filter == nil {
		if q.Total != nil {
			return &Error{Code: ERR_TOTAL, Field: q.Total}
		}
		return nil
	}

	fq := q.Filter.Query
	var clause *Field
	switch {
	case relationName(fq.Table) != relationName(q.Table) || relationName(fq.Alias) != relationName(q.Alias):
		return &Error{Code: ERR_FILTER_REL, Field: q.Filter.Field, Value: fq.Rel.Tag}
	case q.Kind != SELECT && q.IsMany:
		clause = q.Rel
	case len(q.SetOps) > 0:
		clause = q.SetOps[0].Field
	case q.Limit != nil:
		clause = q.Limit.Field
	case q.Offset != nil:
		clause = q.Offset.Field
	}
	if clause != nil {
		return &Error{Code: ERR_FILTER_CLAUSE, Field: clause, Value: q.Filter.Path}
	}

	if q.Total != nil {
		b, ok := q.Total.Type.Underlying().(*types.Basic)
		switch {
		case !ok || b.Info()&types.IsInteger == 0:
			return &Error{Code: ERR_AFFECTED_TYPE, Field: q.Total}
		case q.Kind != SELECT, q.Target == ONE, q.WithWrites():
			return &Error{Code: ERR_TOTAL, Field: q.Total}
		}
	}
	return nil
}
