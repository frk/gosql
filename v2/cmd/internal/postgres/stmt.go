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

	// The parts of the text that come from tags.
	spans []span
}

// span is the start of a part of the
// statement's text that comes from the field's tag.
type span struct {
	start int
	field *query.Field
}

// build builds the statement of the query.
func build(q *query.Query) *Stmt {
	s := &Stmt{Query: q, Keys: make(map[*query.Nested]*query.Column)}
	s.SQL = "SELECT "
	if q.Exists != "" {
		s.SQL += q.Exists + " (SELECT "
	}
	for i, c := range q.Columns {
		if i > 0 {
			s.SQL += ", "
		}
		s.add(c.Field, c.SQL)
	}

	// The lines are indented to match the generated code.
	s.SQL += "\n\tFROM "
	s.add(q.Rel, strings.TrimSpace(q.Table+" "+q.Alias))

	for _, j := range q.Joins {
		s.SQL += "\n\t" + j.Keyword + " "
		s.add(j.Field, j.Tag)
	}
	if len(q.Where) > 0 {
		s.SQL += "\n\tWHERE "
		s.conds(q.Where, "\n\t")
	}
	if q.OrderBy != nil {
		s.SQL += "\n\tORDER BY "
		s.add(q.OrderBy, q.OrderBy.Tag)
	}
	if q.Limit != nil {
		s.SQL += "\n\tLIMIT "
		s.limit(q.Limit)
	}
	if q.Offset != nil {
		s.SQL += "\n\tOFFSET "
		s.limit(q.Offset)
	}
	if q.Exists != "" {
		s.SQL += ")"
	}
	return s
}

// limit adds the argument of LIMIT or OFFSET.
func (s *Stmt) limit(l *query.Limit) {
	if l.HasValue {
		s.add(l.Field, s.param(l.Field))
	} else {
		s.add(l.Field, l.Tag)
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
		text := c.Parts[0]
		for i, f := range c.Values {
			text += s.param(f) + c.Parts[i+1]
		}
		s.add(c.Field, text)
	}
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
