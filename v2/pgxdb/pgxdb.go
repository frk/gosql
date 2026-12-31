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

// NumberedRows returns the rows of a VALUES list for an UPDATE, or a DELETE. The
// first of them has casts to the types, and all of them have their number as the last column,
// e.g. "($1::int4, $2::text, 1), ($3, $4, 2)" for 2 rows with 2 types. The first
// is the number of the first parameter.
func NumberedRows(rows, first int, types ...string) string {
	var sb strings.Builder
	for i := range rows {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("(")
		for j, typ := range types {
			sb.WriteString("$" + strconv.Itoa(first+i*len(types)+j))
			if i == 0 {
				sb.WriteString("::" + typ)
			}
			sb.WriteString(", ")
		}
		sb.WriteString(strconv.Itoa(i+1) + ")")
	}
	return sb.String()
}

// RowIndex returns the index of the record to which the current
// row belongs, or -1 if it belongs to none. The
// row's first column is the number of the record.
func RowIndex(rows pgx.Rows) (int, error) {
	var number *int
	dest := make([]any, len(rows.RawValues())) // nil is not scanned
	dest[0] = &number
	err := rows.Scan(dest...)
	if number == nil {
		return -1, err
	}
	return *number - 1, err
}
