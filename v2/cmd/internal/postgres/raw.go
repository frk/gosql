package postgres

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5/pgconn"
)

// raw adds the SQL of a raw query. The parameters keep
// their order, so on its own the SQL stays as it's written.
func (s *Stmt) raw(r *query.Raw) {
	for _, f := range r.Args {
		s.param(f)
	}
	s.cond(r.Cond)
}

// rawLine returns the line, in the file of a raw query, of the given
// position in the statement. See fieldAt for the position.
func (s *Stmt) rawLine(pos int) int {
	r := s.Query.Raw
	line := r.Line
	for _, sp := range s.spans {
		if sp.field != r.Field {
			continue
		}
		for i, c := range s.SQL[sp.start:] {
			if c == '\n' && utf8.RuneCountInString(s.SQL[:sp.start+i]) < pos-1 {
				line++
			}
		}
	}
	return min(line, r.Line+strings.Count(strings.Join(r.Parts, ""), "\n"))
}

// rawColumns matches the fields with the columns of a raw query's
// result by their names, and puts them in the order of the result.
func rawColumns(q *query.Query, fields []pgconn.FieldDescription) error {
	names := make([]string, len(fields))
	for i, fd := range fields {
		names[i] = fd.Name
	}
	list := strings.Join(names, ", ")
	switch {
	case len(q.Columns) == 0:
		return nil
	case !q.IsRecord && len(names) != 1:
		return &Error{Code: ERR_FUNC_COLUMNS, Field: q.Rel, Names: list}
	case !q.IsRecord:
		q.Columns[0].Name = `"` + strings.ReplaceAll(names[0], `"`, `""`) + `"`
		return nil
	}

	columns := make([]*query.Column, len(names))
	for i, name := range names {
		if slices.Contains(names[:i], name) {
			return &Error{Code: ERR_RAW_DUPLICATE, Field: q.Rel, Names: name}
		}
	}
	for _, col := range q.Columns {
		i := slices.Index(names, col.ResultName())
		if i == -1 || columns[i] != nil {
			return &Error{Code: ERR_RAW_FIELD, Field: col.Field, Names: list}
		}
		columns[i] = col
	}
	if i := slices.Index(columns, nil); i > -1 {
		return &Error{Code: ERR_RAW_COLUMN, Field: q.Rel, Names: names[i]}
	}
	q.Columns = columns
	return nil
}
