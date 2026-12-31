// Package pgxdb is used by the code that gosql generates for the pgx driver.
package pgxdb

import (
	"context"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Conn executes the generated queries. It
// is implemented by *pgx.Conn, *pgxpool.Pool and pgx.Tx.
type Conn interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// NullEmpty returns nil, i.e. NULL, if v is the zero value, or else it returns v.
func NullEmpty[T comparable](v T) any {
	var zero T
	if v == zero {
		return nil
	}
	if t, ok := any(v).(interface{ IsZero() bool }); ok && t.IsZero() {
		return nil // e.g. a time.Time with a location
	}
	return v
}

// ValueRows returns the rows of a VALUES list, e.g. "($1, $2), ($3, $4)" for 2
// rows with 2 columns. The first is the number of the first parameter.
func ValueRows(rows, columns, first int) string {
	var sb strings.Builder
	for i := range rows * columns {
		switch {
		case i == 0:
			sb.WriteString("($")
		case i%columns == 0:
			sb.WriteString("), ($")
		default:
			sb.WriteString(", $")
		}
		sb.WriteString(strconv.Itoa(first + i))
	}
	sb.WriteString(")")
	return sb.String()
}

// ByColumn turns the values of the rows, which follow one
// another, into one slice for each of the columns.
func ByColumn(values []any, columns int) []any {
	out := make([]any, columns)
	for i := range out {
		column := make([]any, 0, len(values)/columns)
		for j := i; j < len(values); j += columns {
			column = append(column, values[j])
		}
		out[i] = column
	}
	return out
}
