package runtime

import (
	"database/sql"
	"errors"

	"github.com/frk/gosql/v2"
)

// PgError is what the generated code needs from an error of the server.
type PgError struct {
	Code, Constraint, Schema, Table, Column string
}

// HandleError replaces the error of a query, if there is one, with that
// from errs, or from newError. Both of them can be nil. The info is
// that of the query, what's known about the error is added to it. The
// find function returns what the driver knows about the error, or nil.
func HandleError(
	err *error,
	info *gosql.ErrorInfo,
	errs func() gosql.Errors,
	newError func(*gosql.ErrorInfo) error,
	find func(error) *PgError,
) {
	if *err == nil {
		return
	}
	if e, ok := (*err).(iteratorError); ok {
		*err = e.error
		return
	}

	info.Err = *err
	pgErr := find(info.Err)
	if pgErr != nil {
		info.Code = pgErr.Code
		info.Constraint = pgErr.Constraint
		if pgErr.Column != "" {
			info.Column = pgErr.Table + "." + pgErr.Column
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
func mapped(errs gosql.Errors, info *gosql.ErrorInfo, pgErr *PgError) (err error) {
	const notNullViolation = "23502"
	switch {
	case errors.Is(info.Err, sql.ErrNoRows):
		err = errs.NoRows // pgx.ErrNoRows wraps sql.ErrNoRows
	case info.Code == notNullViolation:
		err = errs.NotNull[info.Column]
		if err == nil {
			err = errs.NotNull[pgErr.Schema+"."+info.Column]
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
