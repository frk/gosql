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

	// The parts of the text that come from tags.
	spans []span
}

// span is a part of the statement's text that comes from the field's tag.
type span struct {
	start, end int
	field      *query.Field
}

// build builds the statement of the query.
func build(q *query.Query) *Stmt {
	s := &Stmt{Query: q}
	s.SQL = "SELECT "
	for i, c := range q.Columns {
		if i > 0 {
			s.SQL += ", "
		}
		s.add(c.Field, c.SQL)
	}

	// The lines are indented to match the generated code.
	s.SQL += "\n\tFROM "
	s.add(q.Rel, strings.TrimSpace(q.Table+" "+q.Alias))

	if len(q.Where) > 0 {
		s.SQL += "\n\tWHERE "
		s.conds(q.Where, "\n\t")
	}
	return s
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
	start := len(s.SQL)
	s.SQL += text
	s.spans = append(s.spans, span{start, len(s.SQL), f})
}

// fieldAt returns the field whose tag is at the given position of the
// statement, as reported by Postgres, i.e. in characters counted from 1. If
// there's no such field, the one with the "rel" tag is returned.
func (s *Stmt) fieldAt(pos int) *query.Field {
	for _, sp := range s.spans {
		start := utf8.RuneCountInString(s.SQL[:sp.start])
		end := utf8.RuneCountInString(s.SQL[:sp.end])
		if start < pos && pos <= end {
			return sp.field
		}
	}
	return s.Query.Rel
}
