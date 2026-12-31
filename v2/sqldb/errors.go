package sqldb

import (
	"context"
	"database/sql"
	"errors"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/internal/runtime"

	"github.com/jackc/pgx/v5/pgconn"
)

// WrapError adds the name of the query to its error, if there is one.
func WrapError(err *error, name string) {
	HandleError(err, &gosql.ErrorInfo{Name: name}, nil, nil)
}

// HandleError replaces the error of a query, if there is one, with that
// from errs, or from newError. Both of them can be nil. The info is
// that of the query, what's known about the error is added to it.
func HandleError(err *error, info *gosql.ErrorInfo, errs func() gosql.Errors, newError func(*gosql.ErrorInfo) error) {
	runtime.HandleError(err, info, errs, newError, findError)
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

// IteratorError marks an error as one that's
// not from the query, so that it's returned as it is.
func IteratorError(err error) error { return runtime.IteratorError(err) }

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
