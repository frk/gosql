// Package pgxdb is used by the code that gosql generates for the pgx driver.
package pgxdb

import (
	"context"

	"github.com/frk/gosql/v2/internal/runtime"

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

// ScanFunc reads the only row of a result. It's the single destination of Scan.
type ScanFunc func(rows pgx.Rows) error

// ScanRow implements [pgx.RowScanner].
func (fn ScanFunc) ScanRow(rows pgx.Rows) error { return fn(rows) }

// NullEmpty returns nil, i.e. NULL, if v is the zero value, or else it returns v.
func NullEmpty[T comparable](v T) any { return runtime.NullEmpty(v) }

// ValueRows returns the rows of a VALUES list, e.g. "($1, $2), ($3, $4)" for 2
// rows with 2 columns. The first is the number of the first parameter.
func ValueRows(rows, columns, first int) string {
	return runtime.ValueRows(rows, columns, first)
}

// ByColumn turns the values of the rows, which follow one
// another, into one slice for each of the columns.
func ByColumn(values []any, columns int) []any { return runtime.ByColumn(values, columns) }

// NumberedRows returns the rows of a VALUES list for an UPDATE, or a DELETE. The
// first of them has casts to the types, and all of them have their number as the last column,
// e.g. "($1::int4, $2::text, 1), ($3, $4, 2)" for 2 rows with 2 types. The first
// is the number of the first parameter.
func NumberedRows(rows, first int, types ...string) string {
	return runtime.NumberedRows(rows, first, types...)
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
