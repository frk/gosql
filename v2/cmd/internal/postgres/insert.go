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
	s.SQL += " ("
	if q.Select != nil {
		for i, c := range q.Select.Columns {
			s.item(i, c.Field, c.Name)
		}
	}
	for i, w := range q.Writes {
		s.item(i, w.Field, w.Ident)
	}
	s.SQL += ")"
	s.newLine("")

	switch {
	case q.Select != nil:
		s.query(q.Select)
		s.insertEnd(q)
	case q.IsUnnest:
		s.SQL += "SELECT * FROM unnest("
		for i, w := range q.Writes {
			s.item(i, w.Field, s.param(w.Field)+arrayCast(s.Types[i]))
		}
		s.SQL += ")"
		s.insertEnd(q)
	case q.IsMany:
		s.SQL += "VALUES "
		s.manyRows(q, func() { s.insertEnd(q) })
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
		s.insertEnd(q)
	}
}

// item adds the i-th item of a list.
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
			if i == 0 && s.Types != nil {
				param += "::" + s.Types[j]
			}
			s.item(j, w.Field, param)
		}
		if q.Kind == query.UPDATE {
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

// insertEnd adds the clauses that follow the inserted rows.
func (s *Stmt) insertEnd(q *query.Query) {
	if q.OnConflict != nil {
		s.onConflict(q.OnConflict)
	}
	if len(q.Columns) > 0 {
		s.newLine("RETURNING ")
		s.columns(q.Columns)
	}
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
	sep := "\n" + s.indent + "\t"
	for _, name := range c.Updates {
		s.SQL += sep
		s.add(c.Update, name+" = EXCLUDED."+name)
		sep = ",\n" + s.indent + "\t"
	}
	indent := s.indent
	s.indent += "\t"
	for _, item := range c.Set {
		s.SQL += sep
		s.cond(item)
		sep = ",\n" + s.indent
	}
	s.indent = indent
	if len(c.Where) > 0 {
		s.newLine("WHERE ")
		s.conds(c.Where, "\n"+s.indent)
	}
}

// arrayCast returns the cast of a parameter to an array of the type.
func arrayCast(typ string) string {
	return "::" + typ + "[]"
}
