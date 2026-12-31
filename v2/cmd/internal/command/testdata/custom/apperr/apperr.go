// Package apperr has the error constructor used by the queries in the package custom.
package apperr

import (
	"fmt"

	"github.com/frk/gosql/v2"
)

// Error has everything that's known about an error of a query.
type Error struct {
	Info *gosql.ErrorInfo
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s failed: %v", e.Info.Name, e.Info.Err)
}

// Unwrap returns the error found by the query, and the original one.
func (e *Error) Unwrap() []error {
	if e.Info.Mapped == nil {
		return []error{e.Info.Err}
	}
	return []error{e.Info.Mapped, e.Info.Err}
}

// New is the error constructor.
func New(info *gosql.ErrorInfo) error {
	if info.Name == "DeletePostQuery" {
		return nil // forgotten
	}
	return &Error{info}
}
