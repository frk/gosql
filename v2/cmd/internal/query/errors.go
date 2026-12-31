package query

import (
	"go/types"
)

// ErrorMap is a field whose type has the method
// Errors, which maps the errors of the query.
type ErrorMap struct {
	*Field
	// The method.
	Method *types.Func
	// The names in the literal that's returned by the method. The Tag is
	// the name, and the Pos is its position. They're set by the package search.
	Constraints, NotNull []*Field
}

// errorMap returns nil if the type of the field doesn't have the method. It
// can't be a pointer, or an interface, those could be nil.
func errorMap(f *Field) *ErrorMap {
	switch f.Type.Underlying().(type) {
	case *types.Pointer, *types.Interface:
		return nil
	}
	obj, _, _ := types.LookupFieldOrMethod(f.Type, true, nil, "Errors")
	fn, ok := obj.(*types.Func)
	if !ok || f.Name() == "_" {
		return nil
	}
	sig := fn.Signature()
	if sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		types.TypeString(sig.Results().At(0).Type(), nil) != "github.com/frk/gosql/v2.Errors" {
		return nil
	}
	return &ErrorMap{Field: f, Method: fn}
}
