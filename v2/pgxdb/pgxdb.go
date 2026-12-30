// Package pgxdb is used by the code that gosql generates for the pgx driver.
package pgxdb

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Conn executes the generated queries. It
// is implemented by *pgx.Conn, *pgxpool.Pool and pgx.Tx.
type Conn interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
