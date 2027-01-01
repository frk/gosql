// Package sqldb is used by the code that gosql generates for database/sql. It
// works with github.com/lib/pq, and with github.com/jackc/pgx/v5/stdlib.
package sqldb

import (
	"context"
	"database/sql"

	"github.com/frk/gosql/v2/internal/runtime"
)

// Conn executes the generated queries. It
// is implemented by *sql.DB, *sql.Conn and *sql.Tx.
type Conn interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Exec executes the query. The arguments can be from [Arg].
func Exec(ctx context.Context, c Conn, query string, args ...any) (sql.Result, error) {
	args, err := convertArgs(args)
	if err != nil {
		return nil, err
	}
	return c.ExecContext(ctx, query, args...)
}

// Query executes the query. The arguments can be from [Arg].
func Query(ctx context.Context, c Conn, query string, args ...any) (*Rows, error) {
	args, err := convertArgs(args)
	if err != nil {
		return nil, err
	}
	rows, err := c.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &Rows{rows}, nil
}

// QueryRow executes the query. The arguments can be from [Arg].
func QueryRow(ctx context.Context, c Conn, query string, args ...any) *Row {
	rows, err := Query(ctx, c, query, args...)
	return &Row{rows, err}
}

// Row is the only row of a result. It's used in
// place of [sql.Row], which has no access to the rows.
type Row struct {
	rows *Rows
	err  error
}

// ScanFunc reads the only row of a result. It's the single destination of Scan.
type ScanFunc func(rows *Rows) error

// Scan reads the columns. Those with a nil destination are
// skipped. The row can be read also by a [ScanFunc].
func (r *Row) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	defer r.rows.Close()

	if !r.rows.Next() {
		if err := r.rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	var err error
	if fn, ok := dest[0].(ScanFunc); ok {
		err = fn(r.rows)
	} else {
		err = r.rows.Scan(dest...)
	}
	if err != nil {
		return err
	}
	return r.rows.Close() // an error can follow the first row
}

// Rows are the rows of a result.
type Rows struct{ *sql.Rows }

// Scan reads the columns. Those with a nil destination are skipped.
func (r *Rows) Scan(dest ...any) error {
	return r.Rows.Scan(skipNil(dest)...)
}

// Nulls reports which of the row's columns are NULL.
func (r *Rows) Nulls() ([]bool, error) {
	columns, err := r.Columns()
	if err != nil {
		return nil, err
	}
	nulls := make([]bool, len(columns))
	dest := make([]any, len(columns))
	for i := range dest {
		dest[i] = (*isNull)(&nulls[i])
	}
	return nulls, r.Rows.Scan(dest...)
}

// isNull is a destination that only stores whether the column is NULL.
type isNull bool

func (n *isNull) Scan(src any) error {
	*n = src == nil
	return nil
}

// skipNil replaces those of the destinations that are nil,
// because database/sql doesn't allow them.
func skipNil(dest []any) []any {
	for i, d := range dest {
		if d == nil {
			dest[i] = new(isNull)
		}
	}
	return dest
}

// RowIndex returns the index of the record to which the current
// row belongs, or -1 if it belongs to none. The
// row's first column is the number of the record.
func RowIndex(rows *Rows) (int, error) {
	columns, err := rows.Columns()
	if err != nil {
		return -1, err
	}
	var number *int
	dest := make([]any, len(columns)) // nil is not scanned
	dest[0] = &number
	err = rows.Scan(dest...)
	if number == nil {
		return -1, err
	}
	return *number - 1, err
}

// NullEmpty returns nil, i.e. NULL, if v is the zero value, or else it returns v.
func NullEmpty[T comparable](v T) any { return runtime.NullEmpty(v) }

// ValueRows returns the rows of a VALUES list, e.g. "($1, $2), ($3, $4)" for 2
// rows with 2 columns. The first is the number of the first parameter.
func ValueRows(rows, columns, first int) string {
	return runtime.ValueRows(rows, columns, first)
}

// ByColumn turns the values of the rows, which follow one another, into
// one array for each of the columns. The types are those of the arrays.
func ByColumn(values []any, types ...string) []any {
	columns := runtime.ByColumn(values, len(types))
	for i, typ := range types {
		columns[i] = Arg(typ, columns[i])
	}
	return columns
}

// NumberedRows returns the rows of a VALUES list for an UPDATE, or a DELETE. The
// first of them has casts to the types, and all of them have their number as the last column,
// e.g. "($1::int4, $2::text, 1), ($3, $4, 2)" for 2 rows with 2 types. The first
// is the number of the first parameter.
func NumberedRows(rows, first int, types ...string) string {
	return runtime.NumberedRows(rows, first, types...)
}
