package pgxdb

import (
	"context"
	"errors"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/internal/runtime"

	"github.com/jackc/pgx/v5"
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
