package generator

import (
	"go/types"
	"strconv"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/postgres"
	"github.com/frk/gosql/v2/cmd/internal/query"
)

// Filter is a filter whose columns were checked.
type Filter struct {
	*query.Filter
	Columns []*postgres.FilterColumn
}

// filterFunc returns the name with which the generated
// code can refer to a function, or a type, of the package filter.
func (g *generator) filterFunc(name string) string {
	return g.qualify("github.com/frk/gosql/v2/filter", "filter", name)
}

// filter generates the variable with the columns of the filter, and its methods.
func (g *generator) filter(f *Filter) {
	columns := strings.ToLower(f.Name[:1]) + f.Name[1:] + "Columns"
	receiver := "func (f *" + f.Name + ") "

	g.L("var $0 = ${1:C}{", columns, g.filterFunc("Columns"))
	for _, c := range f.Columns {
		fields := "SQL: " + strconv.Quote(c.Expr)
		if c.OnlyNull {
			fields += ", OnlyNull: true"
		} else {
			value := g.valueFunc(valueType(c.Type))
			if c.ArgType != "" {
				value = g.db("ArgFunc") + "(" + strconv.Quote(c.ArgType) + ", " + value + ")"
			}
			fields += ", Value: " + value
			if c.IsUnordered {
				fields += ", Unordered: true"
			}
			if c.IsNullable {
				fields += ", NullsLast: true"
			}
		}
		g.L(strconv.Quote(c.Key) + ": {" + fields + "},")
	}
	g.L("}")
	g.L("")
	g.L("// ParseFilter adds the conditions from the end-user's string.")
	g.L(receiver + "ParseFilter(s string) error {")
	g.L("return " + g.filterFunc("ParseFilter") + "(&f.Params, " + columns + ", s)")
	g.L("}")
	g.L("")
	g.L("// ParseSort adds the sort order from the end-user's string.")
	g.L(receiver + "ParseSort(s string) error {")
	g.L("return " + g.filterFunc("ParseSort") + "(&f.Params, " + columns + ", s)")
	g.L("}")
	if f.Search != nil {
		g.L("")
		g.L("// TextSearch adds a search for all of the words.")
		g.L(receiver + "TextSearch(text string) {")
		g.L("${0:C}(&f.Params, ${1:C}, text)", g.filterFunc("Search"), strconv.Quote(f.Search.Tag))
		g.L("}")
	}
	for _, c := range f.Columns {
		if c.OnlyNull {
			continue
		}
		g.L("")
		g.L(receiver + c.Method + "(op " + g.filterFunc("Op") + ", v " + g.typeExpr(c.Type) + ") {")
		g.L("${0:C}(&f.Params, ${1:C}, op, ${2:C})", g.filterFunc("Add"), strconv.Quote(c.Expr), g.convert(c.ArgType, "v"))
		g.L("}")
	}
}

// valueFunc returns the function that converts an end-user's value to the type.
func (g *generator) valueFunc(t types.Type) string {
	fn := g.ext.Parsers[types.TypeString(t, nil)]
	switch {
	case fn == nil:
		return g.filterFunc("Value") + "[" + g.typeExpr(t) + "]"
	case fn.Pkg().Path() == g.pkg.Path():
		return g.filterFunc("Parse") + "(" + fn.Name() + ")"
	}
	return g.filterFunc("Parse") + "(" + g.qualify(fn.Pkg().Path(), fn.Pkg().Name(), fn.Name()) + ")"
}

// valueType returns the type to which a value of
// the end-user is converted. It can't be null.
func valueType(t types.Type) types.Type {
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		return ptr.Elem()
	}
	return t
}

// filterConsts generates the constants with the
// parts of the statement between which the filter belongs.
func (g *generator) filterConsts(s *postgres.Stmt) {
	g.L("const start = ${0:C}", stringLit(s.SQL[:s.FilterStart]))
	if !isPaged(s) {
		if end := s.SQL[s.FilterStart:]; end != "" {
			g.L("const end = ${0:C}", stringLit(end))
		}
		return
	}
	if middle := s.SQL[s.FilterStart:s.OrderStart]; middle != "" {
		g.L("const middle = ${0:C}", stringLit(middle))
	}
	if end := s.SQL[s.OrderEnd:]; end != "" {
		g.L("const end = ${0:C}", stringLit(end))
	}
}

// isPaged reports whether or not the sort order
// and the limits of the filter apply to the query.
func isPaged(s *postgres.Stmt) bool {
	return s.Query.Kind == query.SELECT && !s.Query.IsAggregate
}

// filterArgs generates the code that puts the query together with its filter.
// The args are the arguments of the query itself. It returns those of both.
func (g *generator) filterArgs(s *postgres.Stmt, args []string) []string {
	params := "&q." + s.Query.Filter.Path + ".Params"
	keyword := strconv.Quote(s.FilterKeyword)
	switch {
	case args[len(args)-1] == "args...":
		// the variable already exists
	case len(args) == 2: // only ctx and query
		g.L("var args []any")
	case isShort(args[2:]):
		g.L("args := []any{${0:...,C}}", args[2:])
	default:
		g.L("args := []any{")
		g.lines(args[2:])
		g.L("}")
	}

	if s.Query.Kind == query.SELECT {
		g.L("where, args, err := ${0:C}(${1:C}, ${2:C}, args)", g.filterFunc("Where"), params, keyword)
	} else {
		isAll := strconv.FormatBool(s.Query.Update.All != nil)
		g.L("where, args, err := ${0:C}(${1:C}, ${2:C}, args, "+isAll+")", g.filterFunc("WriteWhere"), params, keyword)
	}
	g.L("if err != nil {")
	g.L("return err")
	g.L("}")

	text := "start + where"
	result := "args..."
	hasEnd := s.FilterStart < len(s.SQL)
	if isPaged(s) {
		own := ""
		if s.Query.OrderBy != nil {
			own = s.Query.OrderBy.Tag
		}
		g.L("orderBy := ${0:C}(${1:C}, ${2:C})", g.filterFunc("OrderBy"), params, strconv.Quote(own))
		g.L("limit, pageArgs := ${0:C}(${1:C}, args)", g.filterFunc("Limit"), params)
		if s.FilterStart < s.OrderStart {
			text += " + middle"
		}
		text += " + orderBy + limit"
		result = "pageArgs..."
		hasEnd = s.OrderEnd < len(s.SQL)
	}
	if hasEnd {
		text += " + end"
	}
	g.L("query := " + text)
	g.L("")
	return []string{"ctx", "query", result}
}

// total generates the code that sets the number of all
// rows, after those that were selected are read.
func (g *generator) total(s *postgres.Stmt) {
	total := "q." + s.Query.Total.Path
	count := "n"
	g.L("if err := rows.Err(); err != nil {")
	g.L("return err")
	g.L("}")
	g.L("")
	if s.Query.Target == query.SLICE {
		g.L("n := len(${0:C})", "q."+s.Query.Dest.Path)
	}
	if b, ok := s.Query.Total.Type.(*types.Basic); !ok || b.Kind() != types.Int {
		count = g.typeExpr(s.Query.Total.Type) + "(n)"
	}
	g.L("if ${0:C}(${1:C}, n) {", g.filterFunc("IsComplete"), "&q."+s.Query.Filter.Path+".Params")
	g.L("${0:C} = ${1:C}", total, count)
	g.L("return nil")
	g.L("}")

	sql, start := s.Total.SQL, s.Total.FilterStart
	g.L("const total = ${0:C}", stringLit(sql[:start]))
	text := "total + where"
	if start < len(sql) {
		g.L("const totalEnd = ${0:C}", stringLit(sql[start:]))
		text += " + totalEnd"
	}
	g.query("row :=", "QueryRow", []string{"ctx", text, "args..."})
	g.L("return row.Scan(${0:C})", "&"+total)
}
