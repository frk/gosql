package pgxdb

import (
	"context"
	"errors"

	"github.com/frk/gosql/v2"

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
	if *err == nil {
		return
	}
	if e, ok := (*err).(iteratorError); ok {
		*err = e.error
		return
	}

	info.Err = *err
	var pgErr *pgconn.PgError
	if errors.As(info.Err, &pgErr) {
		info.Code = pgErr.Code
		info.Constraint = pgErr.ConstraintName
		if pgErr.ColumnName != "" {
			info.Column = pgErr.TableName + "." + pgErr.ColumnName
		}
	}
	if errs != nil {
		info.Mapped = mapped(errs(), info, pgErr)
	}

	*err = nil
	if newError != nil {
		*err = newError(info)
	}
	if *err == nil { // an error must not get lost
		*err = info.Mapped
	}
	if *err == nil {
		*err = &gosql.Error{Query: info.Name, Err: info.Err}
	}
}

// mapped returns the error from errs, or nil if there's none.
func mapped(errs gosql.Errors, info *gosql.ErrorInfo, pgErr *pgconn.PgError) (err error) {
	const notNullViolation = "23502"
	switch {
	case errors.Is(info.Err, pgx.ErrNoRows):
		err = errs.NoRows
	case info.Code == notNullViolation:
		err = errs.NotNull[info.Column]
		if err == nil {
			err = errs.NotNull[pgErr.SchemaName+"."+info.Column]
		}
	case info.Constraint != "":
		err = errs.Constraints[info.Constraint]
	}
	if err == nil && errs.Other != nil {
		err = errs.Other(info)
	}
	return err
}

// iteratorError is an error returned by the user's iterator.
type iteratorError struct{ error }

// IteratorError marks an error as one that's
// not from the query, so that it's returned as it is.
func IteratorError(err error) error { return iteratorError{err} }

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
