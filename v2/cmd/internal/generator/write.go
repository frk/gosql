package generator

import (
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/postgres"
	"github.com/frk/gosql/v2/cmd/internal/query"
)

// write generates the code that executes a
// query that writes, and that reads what it returns.
func (g *generator) write(s *postgres.Stmt) {
	args := g.writeArgs(s)
	switch {
	case s.Query.RowsAffected != nil:
		f := s.Query.RowsAffected
		g.call("tag, err := c.Exec", args)
		g.L("if err != nil {")
		g.L("return err")
		g.L("}")
		g.L("${0:C} = ${1:C}(tag.RowsAffected())", "q."+f.Path, g.typeExpr(f.Type))
		g.L("return nil")
	case len(s.Query.Columns) == 0:
		g.call("_, err := c.Exec", args)
		g.L("return err")
	case s.Query.Dest == s.Query.Rel && s.Query.IsMany:
		g.returnRows(s, args)
	case s.Query.Dest == s.Query.Rel:
		// The record already exists, only the
		// returned columns are set.
		g.missingNested(s, "q."+s.Query.Rel.Path)
		g.call("row := c.QueryRow", args)
		g.call("return row.Scan", scanArgs(s, "q."+s.Query.Rel.Path))
	case s.Query.Target != query.ONE:
		g.manyRows(s, args)
	default:
		g.oneRow(s, args)
	}
}

// returnRows generates the code that executes the query
// and reads the returned columns into the written records.
func (g *generator) returnRows(s *postgres.Stmt, args []string) {
	rel := "q." + s.Query.Rel.Path

	g.call("rows, err := c.Query", args)
	g.L("if err != nil {")
	g.L("return err")
	g.L("}")
	g.L("defer rows.Close()")
	g.L("")
	if s.HasNumber {
		g.L("for rows.Next() {")
		g.L("i, err := ${0:C}(rows)", g.qualify("github.com/frk/gosql/v2/pgxdb", "pgxdb", "RowIndex"))
		g.L("if err != nil {")
		g.L("return err")
		g.L("}")
		if s.Query.BySource() != nil {
			g.L("if i == -1 { // not matched by any of the records")
			g.L("continue")
			g.L("}")
		}
	} else {
		g.L("for i := 0; rows.Next(); i++ {")
	}
	target := rel + "[i]"
	if s.Query.IsRecord {
		target = "v"
		if _, isPtr := s.Query.RowType.Underlying().(*types.Pointer); isPtr {
			g.L("v := ${0:C}", rel+"[i]")
		} else {
			g.L("v := &${0:C}", rel+"[i]")
		}
	}
	g.missingNested(s, target)
	scan := scanArgs(s, target)
	if s.HasNumber {
		scan = append([]string{"nil"}, scan...)
	}
	switch {
	case isShort(scan):
		g.L("if err := rows.Scan(${0:...,C}); err != nil {", scan)
	case s.HasNumber: // the variable already exists
		g.call("err = rows.Scan", scan)
		g.L("if err != nil {")
	default:
		g.call("err := rows.Scan", scan)
		g.L("if err != nil {")
	}
	g.L("return err")
	g.L("}")
	g.L("}")
	g.L("return rows.Err()")
}

// missingNested generates the code that allocates those of
// the record's nested pointers that are nil. They're scanned into.
func (g *generator) missingNested(s *postgres.Stmt, target string) {
	for _, n := range s.Query.NestedPtrs {
		field := target + strings.TrimPrefix(n.Path, s.Query.Rel.Path)
		elem := n.Type.Underlying().(*types.Pointer).Elem()
		g.L("if ${0:C} == nil {", field)
		g.L("${0:C} = new(${1:C})", field, g.typeExpr(elem))
		g.L("}")
	}
}

// writeArgs returns the arguments with which a query that writes is executed.
// If there are many records then it generates the code that collects them.
func (g *generator) writeArgs(s *postgres.Stmt) []string {
	switch {
	case s.Query.IsMany && s.Query.IsUnnest && len(s.Query.With) > 0:
		if !s.Query.WithWrites() && s.Query.BySource() == nil {
			g.skipEmpty(s)
			g.L("")
		}
		return g.withArgs(s)
	case s.Query.IsMany:
		g.manyArgs(s, s.Query.Rows)
		return []string{"ctx", "query", "args..."}
	}
	return g.withArgs(s)
}

// writers returns those of the queries, i.e.
// the query itself and those in its With, that write.
func writers(q *query.Query) (list []*query.Query) {
	for _, cte := range q.With {
		list = append(list, writers(cte.Query)...)
	}
	if q.Kind != query.SELECT {
		list = append(list, q)
	}
	return list
}

// withArgs returns the arguments with which the query is executed. If they can't
// be simply listed, i.e. if one of the queries writes many records, or a record with
// nested pointers, whose columns are NULL if they're nil, then it generates the
// code that collects them in the order of the statement's parameters.
func (g *generator) withArgs(s *postgres.Stmt) []string {
	args := g.staticArgs(s)
	if s.Query.Filter != nil {
		return g.filterArgs(s, args)
	}
	return args
}

// staticArgs returns the arguments without those of the filter.
func (g *generator) staticArgs(s *postgres.Stmt) []string {
	list := slices.DeleteFunc(writers(s.Query), func(w *query.Query) bool {
		hasParent := func(r *query.Column) bool { return r.Parent != nil }
		return !w.IsUnnest && !slices.ContainsFunc(w.Rows, hasParent)
	})
	args := g.queryArgs(s)
	if len(list) == 0 {
		return args
	}
	args = args[2:] // without ctx and query

	g.L("args := make([]any, 0, $0)", len(s.Params))
	appendUntil := func(start, end int) {
		if start < end {
			g.call("args = append", append([]string{"args"}, args[start:end]...))
		}
	}
	next, assign := 0, ":="
	for _, w := range list {
		// the parameters of a record are next to each other
		start := slices.Index(s.Params, w.Rows[0].Field)
		appendUntil(next, start)
		next = start + len(w.Rows)

		rel := "q." + w.Rel.Path
		if !w.IsUnnest {
			g.appendArgs("args", w.Rel, rel, w.Rows, nil)
			continue
		}
		g.L("values " + assign + " make([]any, 0, " + valueCount(rel, len(w.Rows)) + ")")
		g.L("for _, v := range ${0:C} {", rel)
		g.appendArgs("values", w.Rel, "v", w.Rows, nil)
		g.L("}")
		byColumn := g.qualify("github.com/frk/gosql/v2/pgxdb", "pgxdb", "ByColumn")
		g.L("args = append(args, ${0:C}(values, $1)...)", byColumn, len(w.Rows))
		assign = "="
	}
	appendUntil(next, len(args))
	g.L("")
	return []string{"ctx", "query", "args..."}
}

// skipEmpty generates the code that returns
// early if there are no records to be written.
func (g *generator) skipEmpty(s *postgres.Stmt) {
	g.L("if len(${0:C}) == 0 {", "q."+s.Query.Rel.Path)
	if s.Query.Dest != s.Query.Rel && s.Query.Target == query.SLICE {
		g.L("${0:C} = nil", "q."+s.Query.Dest.Path)
	}
	if s.Query.RowsAffected != nil {
		g.L("${0:C} = 0", "q."+s.Query.RowsAffected.Path)
	}
	g.L("return nil")
	g.L("}")
}

// manyArgs generates the code that collects the arguments of many rows. If
// they're rows of VALUES then it also generates the variable with the query.
func (g *generator) manyArgs(s *postgres.Stmt, writes []*query.Column) {
	rel := "q." + s.Query.Rel.Path
	columns := len(writes)
	others := len(g.others(s))
	total := valueCount(rel, columns)
	if others > 0 {
		total += " + " + strconv.Itoa(others)
	}

	if s.Query.BySource() == nil {
		g.skipEmpty(s)
	}
	if !s.Query.IsUnnest {
		g.L("if " + total + " > 65535 {")
		g.L("return ${0:C}", g.qualify("github.com/frk/gosql/v2", "gosql", "ErrTooManyParams"))
		g.L("}")
	}
	if s.Query.BySource() == nil {
		g.L("")
	}

	g.L("args := make([]any, 0, ${0:C})", total)
	if !s.Query.IsUnnest {
		g.otherArgs(s)
	}
	g.L("for _, v := range ${0:C} {", rel)
	g.appendArgs("args", s.Query.Rel, "v", writes, nil)
	g.L("}")
	if s.Query.IsUnnest {
		byColumn := g.qualify("github.com/frk/gosql/v2/pgxdb", "pgxdb", "ByColumn")
		g.L("args = ${0:C}(args, $1)", byColumn, columns)
		g.otherArgs(s)
		g.L("")
		return
	}
	if s.Query.RowTypes != nil {
		args := []string{"len(" + rel + ")", strconv.Itoa(others + 1)}
		for _, typ := range s.Query.RowTypes {
			args = append(args, strconv.Quote(typ))
		}
		g.call("rowsSQL := "+g.qualify("github.com/frk/gosql/v2/pgxdb", "pgxdb", "NumberedRows"), args)
		g.L("query := start + rowsSQL + end")
		g.L("")
		return
	}
	valueRows := g.qualify("github.com/frk/gosql/v2/pgxdb", "pgxdb", "ValueRows")
	end := ""
	if s.RowsEnd < len(s.SQL) {
		end = " + end"
	}
	g.L("query := start + ${0:C}(len(${1:C}), $2, $3)"+end, valueRows, rel, columns, others+1)
	g.L("")
}

// valueCount returns the expression with the
// number of values in all of the records of rel.
func valueCount(rel string, columns int) string {
	if columns == 1 {
		return "len(" + rel + ")"
	}
	return "len(" + rel + ")*" + strconv.Itoa(columns)
}

// others returns the arguments that don't belong to the written columns.
func (g *generator) others(s *postgres.Stmt) (args []string) {
	for i, arg := range g.queryArgs(s)[2:] { // without ctx and query
		isWritten := slices.ContainsFunc(s.Query.Rows, func(w *query.Column) bool {
			return w.Field == s.Params[i]
		})
		if !isWritten {
			args = append(args, arg)
		}
	}
	return args
}

// otherArgs generates the code that appends the
// arguments that don't belong to the written columns to args.
func (g *generator) otherArgs(s *postgres.Stmt) {
	if others := g.others(s); len(others) > 0 {
		g.call("args = append", append([]string{"args"}, others...))
	}
}

// appendArgs generates the code that appends the values of the record's columns
// to the slice. The record is the expression with the value, or the element, of
// the field rel. All of the columns are in the parent.
func (g *generator) appendArgs(slice string, rel *query.Field, record string, writes []*query.Column, parent *query.Nested) {
	expr := func(f *query.Field) string {
		return record + strings.TrimPrefix(f.Path, rel.Path)
	}
	for len(writes) > 0 {
		// the next of the nested records, if the column is in one
		n := writes[0].Parent
		for n != parent && n.Parent != parent {
			n = n.Parent
		}

		// the columns of the same record are next to each other
		isOther := func(w *query.Column) bool { return w.Parent != parent }
		if n != parent {
			isOther = func(w *query.Column) bool { return !w.IsInside(n) }
		}
		end := slices.IndexFunc(writes, isOther)
		if end == -1 {
			end = len(writes)
		}

		if n == parent {
			args := []string{slice}
			for _, w := range writes[:end] {
				args = append(args, g.writeArg(w, expr(w.Field)))
			}
			g.call(slice+" = append", args)
		} else {
			g.L("if ${0:C} != nil {", expr(n.Field))
			g.appendArgs(slice, rel, record, writes[:end], n)
			g.L("} else {")
			g.L(slice+" = append("+slice+", make([]any, $0)...) // NULLs", end)
			g.L("}")
		}
		writes = writes[end:]
	}
}

// writeArg returns the argument for the column whose value is in the field.
func (g *generator) writeArg(w *query.Column, field string) string {
	if w.IsNullEmpty {
		return g.qualify("github.com/frk/gosql/v2/pgxdb", "pgxdb", "NullEmpty") + "(" + field + ")"
	}
	return field
}
