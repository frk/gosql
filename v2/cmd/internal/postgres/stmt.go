package postgres

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/frk/gosql/v2/cmd/internal/query"
)

// Stmt is the SQL statement of a query.
type Stmt struct {
	// The query from which the statement was built.
	Query *query.Query
	// The text of the statement.
	SQL string
	// The fields with the values of the
	// statement's parameters: $1, $2, etc.
	Params []*query.Field
	// The columns that are NULL only if the
	// rows of the optional nested records are missing.
	Keys map[*query.Nested]*query.Column
	// The LIMIT and OFFSET arguments whose
	// values are among the parameters.
	Limits []*query.Limit

	// The nullability of the result's columns.
	nulls []Nullability
	// The whitespace at the start of the lines.
	indent string
	// The parts of the text that come from tags.
	spans []span
}

// span is the start of a part of the
// statement's text that comes from the field's tag.
type span struct {
	start int
	field *query.Field
}

// build builds the statement of the query. The scope has
// the WITH clauses of the queries in which the query is nested.
func build(q *query.Query, scope [][]*query.CTE) *Stmt {
	s := &Stmt{
		Query:  q,
		Keys:   make(map[*query.Nested]*query.Column),
		indent: "\t", // to match the generated code
	}
	for _, ctes := range scope {
		s.with(ctes)
		s.SQL += "SELECT * FROM ("
	}
	s.query(q)
	s.SQL += strings.Repeat(") q", len(scope))
	return s
}

// query adds the text of the query.
func (s *Stmt) query(q *query.Query) {
	s.with(q.With)

	s.SQL += "SELECT "
	if q.Exists != "" {
		s.SQL += q.Exists + " (SELECT "
	}
	if q.Distinct != nil {
		s.SQL += "DISTINCT "
		if q.Distinct.Tag != "" {
			s.add(q.Distinct, q.Distinct.Tag+" ")
		}
	}
	for i, c := range q.Columns {
		if i > 0 {
			s.SQL += ", "
		}
		s.add(c.Field, c.SQL)
	}

	s.newLine("FROM ")
	s.add(q.Rel, strings.TrimSpace(q.Table+" "+q.Alias))
	s.clauses(q.Joins)
	if len(q.Where) > 0 {
		s.newLine("WHERE ")
		s.conds(q.Where, "\n"+s.indent)
	}
	s.clause("GROUP BY", q.GroupBy)
	if len(q.Having) > 0 {
		s.newLine("HAVING ")
		s.conds(q.Having, "\n"+s.indent)
	}
	s.clause("WINDOW", q.Window)
	for _, op := range q.SetOps {
		s.setOp(op)
	}
	s.clause("ORDER BY", q.OrderBy)
	s.limit("LIMIT", q.Limit)
	s.limit("OFFSET", q.Offset)
	s.clauses(q.Locks)
	if q.Exists != "" {
		s.SQL += ")"
	}
}

// newLine adds a new line that starts with the text.
func (s *Stmt) newLine(text string) {
	s.SQL += "\n" + s.indent + text
}

// with adds the WITH clause with the queries, if there are any.
func (s *Stmt) with(ctes []*query.CTE) {
	if len(ctes) == 0 {
		return
	}
	s.SQL += "WITH "
	if slices.ContainsFunc(ctes, func(c *query.CTE) bool { return c.IsRecursive }) {
		s.SQL += "RECURSIVE "
	}
	for i, cte := range ctes {
		if i > 0 {
			s.SQL += ", "
		}
		s.add(cte.Field, cte.Name)
		if cte.Query.Exists == "NOT EXISTS" { // has no name by default
			s.SQL += " (not_exists)"
		}
		s.SQL += " AS "
		if cte.Option != "" {
			s.SQL += cte.Option + " "
		}
		s.subquery(cte.Query)
	}
	s.newLine("")
}

// setOp adds the set operation. Its query is
// in parentheses if it has clauses that would
// otherwise belong to the result of the operation.
func (s *Stmt) setOp(op *query.SetOp) {
	s.newLine(op.Keyword)
	q := op.Query
	if len(q.With) > 0 || len(q.SetOps) > 0 || len(q.Locks) > 0 ||
		q.OrderBy != nil || q.Limit != nil || q.Offset != nil {
		s.SQL += " "
		s.subquery(q)
		return
	}
	s.newLine("")
	s.query(q)
}

// subquery adds the text of the query, in parentheses and indented.
func (s *Stmt) subquery(q *query.Query) {
	indent := s.indent
	s.indent += "\t"
	s.SQL += "("
	s.newLine("")
	s.query(q)
	s.indent = indent
	s.newLine(")")
}

// clause adds the clause with the tag of f, unless f is nil.
func (s *Stmt) clause(keyword string, f *query.Field) {
	if f != nil {
		s.newLine(keyword + " ")
		s.add(f, f.Tag)
	}
}

func (s *Stmt) clauses(clauses []*query.Clause) {
	for _, c := range clauses {
		s.clause(c.Keyword, c.Field)
	}
}

// limit adds the LIMIT or the OFFSET clause, unless l is nil.
func (s *Stmt) limit(keyword string, l *query.Limit) {
	switch {
	case l == nil:
		return
	case l.HasValue:
		s.newLine(keyword + " ")
		s.Limits = append(s.Limits, l)
		s.add(l.Field, s.param(l.Field))
	default:
		s.clause(keyword, l.Field)
	}
}

// conds adds the conditions. The sep is
// the whitespace that precedes AND and OR.
func (s *Stmt) conds(conds []*query.Cond, sep string) {
	for i, c := range conds {
		switch {
		case i > 0 && c.Or:
			s.SQL += sep + "OR "
		case i > 0:
			s.SQL += sep + "AND "
		}

		if len(c.Group) > 0 {
			s.SQL += "("
			s.conds(c.Group, " ")
			s.SQL += ")"
			continue
		}
		s.cond(c)
	}
}

// cond adds the text of the condition with
// the parameters in place of the placeholders.
func (s *Stmt) cond(c *query.Cond) {
	text := c.Parts[0]
	for i, f := range c.Values {
		text += s.param(f) + c.Parts[i+1]
	}
	s.add(c.Field, text)
}

// param returns the parameter, e.g. "$1", with the value of f.
func (s *Stmt) param(f *query.Field) string {
	i := slices.Index(s.Params, f)
	if i == -1 {
		i = len(s.Params)
		s.Params = append(s.Params, f)
	}
	return "$" + strconv.Itoa(i+1)
}

// add adds text that comes from the tag of f.
func (s *Stmt) add(f *query.Field, text string) {
	s.spans = append(s.spans, span{len(s.SQL), f})
	s.SQL += text
}

// fieldAt returns the field whose tag is at the given position of the
// statement, as reported by Postgres, i.e. in characters counted from 1. If
// the position is between tags, the field with the preceding one is returned,
// since the error is then usually that something is missing at its end. If
// the position is not known, it's the field with the "rel" tag.
func (s *Stmt) fieldAt(pos int) *query.Field {
	f := s.Query.Rel
	for _, sp := range s.spans {
		if utf8.RuneCountInString(s.SQL[:sp.start]) < pos {
			f = sp.field
		}
	}
	return f
}
