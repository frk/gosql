package pgxdb

import (
	"context"
	"errors"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/internal/runtime"

	"github.com/jackc/pgx/v5"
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

// findError returns what's known about an error of the server.
func findError(err error) *runtime.PgError {
	var e *pgconn.PgError
	if !errors.As(err, &e) {
		return nil
	}
	return &runtime.PgError{
		Code:       e.Code,
		Constraint: e.ConstraintName,
		Schema:     e.SchemaName,
		Table:      e.TableName,
		Column:     e.ColumnName,
	}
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

func (r *recorder) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	r.info.SQL, r.info.Args = sql, args
	return r.conn.Exec(ctx, sql, args...)
}

func (r *recorder) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	r.info.SQL, r.info.Args = sql, args
	return r.conn.Query(ctx, sql, args...)
}

func (r *recorder) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	r.info.SQL, r.info.Args = sql, args
	return r.conn.QueryRow(ctx, sql, args...)
}
