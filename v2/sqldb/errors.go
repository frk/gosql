package sqldb

import (
	"context"
	"database/sql"
	"errors"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/internal/runtime"

	"github.com/jackc/pgx/v5/pgconn"
)

// WrapError adds the name of the query to its error.
func WrapError(err error, name string) error {
	return &gosql.Error{Query: name, Err: err}
}

// ErrorHandler handles the errors of a query.
type ErrorHandler struct {
	// What's known about the query.
	Info *gosql.ErrorInfo
	// Returns the query's own errors, can be nil.
	Errors func() gosql.Errors
	// The error constructor from the tool's config, can be nil.
	New func(*gosql.ErrorInfo) error
}

// Handle returns the error that the query returns in place of err.
func (h ErrorHandler) Handle(err error) error {
	return runtime.HandleError(err, h.Info, h.Errors, h.New, findError)
}

// pqError is implemented by *pq.Error. The
// keys are those of the fields in the server's message.
type pqError interface {
	error
	Get(key byte) string
}

// findError returns what's known about an error of the server.
func findError(err error) *runtime.PgError {
	var pgErr *pgconn.PgError
	var pqErr pqError
	switch {
	case errors.As(err, &pgErr):
		return &runtime.PgError{
			Code:       pgErr.Code,
			Constraint: pgErr.ConstraintName,
			Schema:     pgErr.SchemaName,
			Table:      pgErr.TableName,
			Column:     pgErr.ColumnName,
		}
	case errors.As(err, &pqErr):
		return &runtime.PgError{
			Code:       pqErr.Get('C'),
			Constraint: pqErr.Get('n'),
			Schema:     pqErr.Get('s'),
			Table:      pqErr.Get('t'),
			Column:     pqErr.Get('c'),
		}
	}
	return nil
}

// Record returns a connection that stores each
// statement, and its arguments, in info before it executes it.
func Record(c Conn, info *gosql.ErrorInfo) Conn { return &recorder{c, info} }

type recorder struct {
	conn Conn
	info *gosql.ErrorInfo
}

func (r *recorder) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	r.info.SQL, r.info.Args = query, args
	return r.conn.ExecContext(ctx, query, args...)
}

func (r *recorder) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	r.info.SQL, r.info.Args = query, args
	return r.conn.QueryContext(ctx, query, args...)
}

func (r *recorder) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	r.info.SQL, r.info.Args = query, args
	return r.conn.QueryRowContext(ctx, query, args...)
}
