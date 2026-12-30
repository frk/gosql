package errors

import (
	"slices"
	"strings"
)

// List is a list of errors that are to be reported together.
type List []error

// Add adds the error, or, if it is a List, the errors in it. Those that
// have the same text as one that's already in the list are left out.
func (l *List) Add(err error) {
	errs, ok := err.(List)
	if !ok {
		errs = List{err}
	}
	for _, err := range errs {
		isSame := func(e error) bool { return e.Error() == err.Error() }
		if !slices.ContainsFunc(*l, isSame) {
			*l = append(*l, err)
		}
	}
}

// Err returns nil if the list is empty, the
// error itself if there's just one, or else the list.
func (l List) Err() error {
	switch len(l) {
	case 0:
		return nil
	case 1:
		return l[0]
	}
	return l
}

// Error returns the errors separated by blank lines.
func (l List) Error() string {
	texts := make([]string, len(l))
	for i, err := range l {
		texts[i] = err.Error()
	}
	return strings.Join(texts, "\n\n")
}
