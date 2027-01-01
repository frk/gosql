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
	// The Postgres types to which the values of the parameters have to be
	// converted. They're empty for those that the driver converts by itself.
	ParamTypes []string
	// Like ParamTypes, but those from which the
	// values of the query's columns have to be converted.
	ColumnTypes []string
	// The columns that are NULL only if the
	// rows of the optional nested records are missing.
	Keys map[*query.Nested]*query.Column
	// The LIMIT and OFFSET arguments whose
	// values are among the parameters.
	Limits []*query.Limit

	// If there are many rows of VALUES, then this is where they start and
	// end in the text. Their parameters follow all of the others.
	RowsStart, RowsEnd int

	// Indicates whether the first of the result's columns is
	// the number of the record to which the row belongs.
	HasNumber bool

	// The fields whose values are passed as arrays, see [query.Query.IsUnnest].
	arrays []*query.Field
	// If the query has a filter, then this is where its conditions belong in
	// the text, and the keyword that precedes them.
	FilterStart   int
	FilterKeyword string
	// If the query has a filter, then this is where ORDER BY starts and ends.
	OrderStart, OrderEnd int
	// The statement that counts all of the rows, or nil.
	Total *Stmt

	// Indicates whether the query, or one of those that are nested
	// in it, uses a function that's VOLATILE, i.e. that may write.
	IsVolatile bool

	// The result's columns if the query selects "*", or else nil.
	all []*query.Column
	// The nullability of the result's columns.
	nulls []Nullability
	// The whitespace at the start of the lines.
	indent string
	// The parts of the text that come from tags.
	spans []span
}

// IsArray reports whether or not the parameter
// is an array with the field's values from many records.
func (s *Stmt) IsArray(f *query.Field) bool { return slices.Contains(s.arrays, f) }

// span is the start of a part of the
// statement's text that comes from the field's tag.
type span struct {
	start int
	field *query.Field
}

// level is what a nested query can use from the query that contains it.
type level struct {
	// The queries of the WITH clause.
	ctes []*query.CTE
	// The query whose relations can be used, or nil,
	// and the number of its joins that can be used.
	outer *query.Query
	joins int
}

// build builds the statement of the query. The scope has the levels in which
// the query is nested, starting with the outermost. If there are any, then the
// statement is only good for checking the query.
func build(q *query.Query, scope []level) *Stmt {
	s := newStmt(q)
	if q.Kind != query.SELECT && len(scope) > 0 {
		s.nestedWrite(q, scope)
		return s
	}
	for _, l := range scope {
		s.with(l.ctes)
		s.SQL += "SELECT gosql_nested.* FROM "
		if l.outer != nil {
			s.from(l.outer, l.joins)
			s.newLine("CROSS JOIN LATERAL ")
		}
		s.SQL += "("
	}
	s.query(q)
	s.SQL += strings.Repeat(") gosql_nested", len(scope))
	return s
}

func newStmt(q *query.Query) *Stmt {
	return &Stmt{
		Query:  q,
		Keys:   make(map[*query.Nested]*query.Column),
		indent: "\t", // to match the generated code
	}
}

// nestedWrite adds the statement for checking a query that writes and that is
// itself in With. Its scope is a single level with the queries that precede it.
func (s *Stmt) nestedWrite(q *query.Query, scope []level) {
	name := *q.Rel
	cte := &query.CTE{Field: &name, Name: "gosql_nested", Query: q}
	s.with(append(slices.Clone(scope[0].ctes), cte))
	if len(q.Columns) > 0 {
		s.SQL += "SELECT * FROM gosql_nested"
	} else {
		s.SQL += "SELECT 1"
	}
}

// query adds the text of the query.
func (s *Stmt) query(q *query.Query) {
	if q.Raw != nil {
		s.raw(q.Raw)
		return
	}
	s.with(q.With)
	switch q.Kind {
	case query.INSERT:
		s.insert(q)
		return
	case query.UPDATE:
		s.update(q)
		return
	case query.DELETE:
		s.delete(q)
		return
	case query.MERGE:
		s.merge(q)
		return
	}
	if q.IsCall {
		s.call(q)
		return
	}
	if q.Exists != "" {
		inner := *q
		inner.With, inner.Exists = nil, ""
		s.SQL += "SELECT " + q.Exists + " "
		s.subquery(&inner)
		return
	}
	s.SQL += "SELECT"
	if q.Distinct != nil {
		s.SQL += " DISTINCT"
	}
	if q.DistinctOn != nil {
		s.SQL += " DISTINCT ON ("
		s.add(q.DistinctOn, q.DistinctOn.Tag)
		s.SQL += ")"
	}
	if len(q.Columns) == 0 {
		s.SQL += " 1"
	}
	s.selectList(q.Columns)

	s.newLine("FROM ")
	s.from(q, len(q.Joins))
	s.where(q, "WHERE ")
	s.clause("GROUP BY", q.GroupBy)
	if len(q.Having) > 0 {
		s.newLine("HAVING ")
		s.conds(q.Having, "\n"+s.indent)
	}
	s.windows(q.Windows)
	for _, op := range q.SetOps {
		s.setOp(op)
	}
	s.OrderStart = len(s.SQL)
	s.clause("ORDER BY", q.OrderBy)
	s.OrderEnd = len(s.SQL)
	s.limit("LIMIT", q.Limit)
	s.limit("OFFSET", q.Offset)
	for _, l := range q.Locks {
		s.newLine("")
		s.add(l.Field, l.Keyword)
		if l.Relation != "" {
			s.SQL += " OF "
			s.add(l.Field, l.Relation)
		}
		if l.Option != "" {
			s.SQL += " " + l.Option
		}
	}
}

// where adds the conditions of the query. The keyword is the one that
// precedes them. If there are others then those with an OR are in parentheses.
func (s *Stmt) where(q *query.Query, keyword string) {
	hasOr := slices.ContainsFunc(q.Where, func(c *query.Cond) bool { return c.Or })
	switch {
	case len(q.Where) == 0:
		// there may still be a filter
	case hasOr && (q.Filter != nil || keyword == "AND "):
		s.newLine(keyword)
		s.group(q.Where)
		keyword = "AND "
	default:
		s.newLine(keyword)
		s.conds(q.Where, "\n"+s.indent)
		keyword = "AND "
	}
	if q.Filter != nil {
		s.FilterStart = len(s.SQL)
		s.FilterKeyword = strings.TrimSpace(keyword)
	}
}

// selectList adds the list of the columns to be selected, or returned.
func (s *Stmt) selectList(columns []*query.Column) {
	s.list(len(columns), func(i int) {
		s.add(columns[i].Field, columns[i].SQL)
	})
}

// list adds a list of n items. A single item follows on the
// same line. If there are more of them then each is on its own line.
func (s *Stmt) list(n int, addItem func(i int)) {
	if n == 1 {
		s.SQL += " "
		addItem(0)
		return
	}
	indent := s.indent
	s.indent += "\t"
	for i := range n {
		s.newItem(i)
		addItem(i)
	}
	s.indent = indent
}

// newItem starts a new line for the i-th item of a list.
func (s *Stmt) newItem(i int) {
	if i == 0 {
		s.newLine("")
	} else {
		s.newLine(", ")
	}
}

// from adds the table of the query and the first n of its joins.
func (s *Stmt) from(q *query.Query, n int) {
	if q.Func != nil {
		s.function(q.Func)
	} else {
		s.add(q.Rel, strings.TrimSpace(q.Table+" "+q.Alias))
	}
	s.joins(q.Joins[:n])
}

func (s *Stmt) joins(joins []*query.Join) {
	for _, j := range joins {
		s.newLine(j.Keyword + " ")
		s.joined(j)
		switch {
		case len(j.On) > 0:
			s.SQL += " ON "
			indent := s.indent
			s.indent += "\t"
			s.conds(j.On, "\n"+s.indent)
			s.indent = indent
		case (j.IsLateral || j.Func != nil) && j.Keyword != "CROSS JOIN":
			s.SQL += " ON true"
		}
	}
}

// joined adds the joined table or query.
func (s *Stmt) joined(j *query.Join) {
	switch {
	case j.Func != nil:
		s.function(j.Func)
		return
	case j.Query == nil:
		s.add(j.Field, j.Tag)
		return
	}
	if j.IsLateral {
		s.SQL += "LATERAL "
	}
	s.subquery(j.Query)
	s.SQL += " "
	s.queryName(j.Field, j.Alias, j.Query)
}

// queryName adds the name of a query from which another one selects.
func (s *Stmt) queryName(f *query.Field, name string, q *query.Query) {
	s.add(f, name)
	if q.Exists == "NOT EXISTS" { // the column has no name by default
		s.SQL += " (not_exists)"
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
		s.queryName(cte.Field, cte.Name, cte.Query)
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

// windows adds the WINDOW clause, if there are any windows.
// If there are more of them then each is on its own line.
func (s *Stmt) windows(windows []*query.Window) {
	if len(windows) == 1 {
		s.newLine("WINDOW ")
		s.window(windows[0])
		return
	}
	if len(windows) > 1 {
		s.newLine("WINDOW")
	}
	indent := s.indent
	s.indent += "\t"
	for i, w := range windows {
		s.newItem(i)
		s.window(w)
	}
	s.indent = indent
}

// window adds the name and the parts of the window. It's on a
// single line if there are at most two parts, and if they're short.
func (s *Stmt) window(w *query.Window) {
	type part struct {
		keyword string
		field   *query.Field
	}
	var parts []part
	length := -1 // one less space than parts
	for _, p := range []part{
		{"", w.Base},
		{"PARTITION BY ", w.PartitionBy},
		{"ORDER BY ", w.OrderBy},
		{"", w.Frame},
	} {
		if p.field != nil {
			parts = append(parts, p)
			length += 1 + len(p.keyword) + len(p.field.Tag)
		}
	}

	isShort := len(parts) <= 2 && length <= 60
	indent := s.indent
	s.indent += "\t"
	s.add(w.Field, w.Tag)
	s.SQL += " AS ("
	for i, p := range parts {
		switch {
		case !isShort:
			s.newLine("")
		case i > 0:
			s.SQL += " "
		}
		s.SQL += p.keyword
		s.add(p.field, p.field.Tag)
	}
	s.indent = indent
	if !isShort {
		s.newLine("")
	}
	s.SQL += ")"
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
			s.group(c.Group)
			continue
		}
		s.cond(c)
	}
}

// group adds the conditions in parentheses, each on its own line.
func (s *Stmt) group(conds []*query.Cond) {
	indent := s.indent
	s.indent += "\t"
	s.SQL += "("
	s.newLine("")
	s.conds(conds, "\n"+s.indent)
	s.indent = indent
	s.newLine(")")
}

// cond adds the text of the condition with
// the parameters in place of the placeholders.
func (s *Stmt) cond(c *query.Cond) {
	if c.Query != nil {
		s.add(c.Field, c.Parts[0])
		s.subquery(c.Query)
		s.add(c.Field, c.Parts[1])
		return
	}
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
