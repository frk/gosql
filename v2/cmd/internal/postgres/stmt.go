package postgres

import (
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

	s.SQL += "\nFROM "
	s.add(q.Rel, strings.TrimSpace(q.Table+" "+q.Alias))

	for i, c := range q.Where {
		if i == 0 {
			s.SQL += "\nWHERE "
		} else {
			s.SQL += "\nAND "
		}
		s.Params = append(s.Params, c.Field)
		s.add(c.Field, strings.Join(c.Parts, "$"+strconv.Itoa(len(s.Params))))
	}
	return s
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
