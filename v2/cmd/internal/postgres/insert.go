package postgres

import (
	"slices"
	"strconv"

	"github.com/frk/gosql/v2/cmd/internal/query"
)

// insert adds the text of an INSERT.
func (s *Stmt) insert(q *query.Query) {
	s.SQL += "INSERT INTO "
	s.add(q.Rel, q.Table)
	if q.Alias != "" {
		s.add(q.Rel, " AS "+q.Alias)
	}
	s.insertColumns(q)
	if q.IsOverriding {
		s.newLine("OVERRIDING SYSTEM VALUE")
	}
	s.newLine("")

	switch {
	case q.Select != nil:
		s.query(q.Select)
		s.writeEnd(q)
	case q.SelectsRecord():
		s.recordParams(q)
		s.SQL += "SELECT"
		n := len(q.Writes)
		s.list(n+len(q.Set), func(i int) {
			if i < n {
				s.add(q.Writes[i].Field, s.value(q, q.Writes[i]))
			} else {
				s.cond(q.Set[i-n])
			}
		})
		s.matchRows(q, "FROM ")
	case q.IsUnnest:
		s.SQL += "SELECT * FROM "
		s.unnest(q)
		s.writeEnd(q)
	case q.IsMany:
		s.SQL += "VALUES "
		s.manyRows(q, func() { s.writeEnd(q) })
	default:
		s.SQL += "VALUES ("
		for i, w := range q.Writes {
			if w.IsDefault {
				s.item(i, w.Field, "DEFAULT")
			} else {
				s.item(i, w.Field, s.param(w.Field))
			}
		}
		s.SQL += ")"
		s.writeEnd(q)
	}
}

// insertColumns adds the names of the columns in parentheses. If there
// are more of them then each of them, and the parentheses, are on their own line.
func (s *Stmt) insertColumns(q *query.Query) {
	type column struct {
		field *query.Field
		name  string
	}
	var columns []column
	if q.Select != nil {
		for _, c := range q.Select.Columns {
			columns = append(columns, column{c.Field, c.Name})
		}
	}
	for _, w := range q.Writes {
		columns = append(columns, column{w.Field, w.Ident})
	}
	for _, item := range q.Set {
		columns = append(columns, column{item.Field, item.Column})
	}

	s.SQL += " ("
	if len(columns) == 1 {
		s.add(columns[0].field, columns[0].name)
		s.SQL += ")"
		return
	}
	s.list(len(columns), func(i int) {
		s.add(columns[i].field, columns[i].name)
	})
	s.newLine(")")
}

// item adds the i-th item of a list that's on one line.
func (s *Stmt) item(i int, f *query.Field, text string) {
	if i > 0 {
		s.SQL += ", "
	}
	s.add(f, text)
}

// manyRows adds two rows, as a sample of any number of them, and the end of
// the statement. The end is built first, so that its parameters are too. Their
// numbers then don't depend on the number of rows.
func (s *Stmt) manyRows(q *query.Query, buildEnd func()) {
	start, spans := len(s.SQL), len(s.spans)
	buildEnd()
	end, endSpans := s.SQL[start:], slices.Clone(s.spans[spans:])
	s.SQL, s.spans = s.SQL[:start], s.spans[:spans]

	s.SQL += "("
	for i := range 2 {
		if i > 0 {
			s.SQL += "), ("
		}
		for j, w := range q.Rows {
			s.Params = append(s.Params, w.Field)
			param := "$" + strconv.Itoa(len(s.Params))
			if i == 0 && q.RowTypes != nil {
				param += "::" + q.RowTypes[j]
			}
			s.item(j, w.Field, param)
		}
		if q.RowTypes != nil {
			s.SQL += ", " + strconv.Itoa(i+1)
		}
	}
	s.SQL += ")"

	s.RowsStart, s.RowsEnd = start, len(s.SQL)
	for _, sp := range endSpans {
		s.spans = append(s.spans, span{sp.start - start + len(s.SQL), sp.field})
	}
	s.SQL += end
}

func (s *Stmt) onConflict(c *query.OnConflict) {
	s.newLine("")
	s.add(c.Field, "ON CONFLICT")
	switch {
	case c.Conflict != nil:
		s.SQL += " ("
		s.add(c.Conflict, c.Conflict.Tag)
		s.SQL += ")"
		if c.ConflictWhere != nil {
			s.SQL += " WHERE "
			s.add(c.ConflictWhere, c.ConflictWhere.Tag)
		}
	case c.Constraint != nil:
		s.SQL += " ON CONSTRAINT "
		s.add(c.Constraint, c.Constraint.Tag)
	}
	if c.DoNothing != nil {
		s.SQL += " DO NOTHING"
		return
	}

	s.SQL += " DO UPDATE SET"
	indent := s.indent
	s.indent += "\t"
	for i, name := range c.Updates {
		s.newItem(i)
		s.add(c.Update, name+" = EXCLUDED."+name)
	}
	for i, item := range c.Set {
		s.newItem(len(c.Updates) + i)
		s.cond(item)
	}
	s.indent = indent
	if len(c.Where) > 0 {
		s.newLine("WHERE ")
		s.conds(c.Where, "\n"+s.indent)
	}
}

// unnest adds the call of unnest with an array for each of the columns.
func (s *Stmt) unnest(q *query.Query) {
	s.SQL += "unnest("
	for i, r := range q.Rows {
		s.item(i, r.Field, s.param(r.Field)+"::"+q.RowTypes[i]+"[]")
		s.arrays = append(s.arrays, r.Field)
	}
	s.SQL += ")"
}
