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

// HandleError returns the error with which the error of a query is replaced, i.e.
// that from errs, or from newError. Both of them can be nil. The info is
// that of the query, what's known about the error is added to it. The
// find function returns what the driver knows about the error, or nil.
func HandleError(
	err error,
	info *gosql.ErrorInfo,
	errs func() gosql.Errors,
	newError func(*gosql.ErrorInfo) error,
	find func(error) *PgError,
) error {
	info.Err = err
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

	if newError != nil {
		if err := newError(info); err != nil {
			return err
		}
	}
	if info.Mapped != nil { // an error must not get lost
		return info.Mapped
	}
	return &gosql.Error{Query: info.Name, Err: info.Err}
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
