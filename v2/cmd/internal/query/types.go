package query

import (
	"go/types"
	"strings"
)

// HasOwnConversion reports whether or not the type decides itself how it's
// converted, e.g. by implementing sql.Scanner, driver.Valuer, or one of the
// interfaces of pgtype. Such types, and interfaces, can't be checked.
func HasOwnConversion(t types.Type) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	if types.IsInterface(t) {
		return true
	}
	if IsTime(t) {
		return false
	}
	methods := types.NewMethodSet(types.NewPointer(t))
	for m := range methods.Methods() {
		name := m.Obj().Name()
		if strings.HasPrefix(name, "Scan") || strings.HasSuffix(name, "Value") {
			return true
		}
	}
	return false
}

// IsTime reports whether or not t is time.Time.
func IsTime(t types.Type) bool {
	return types.Unalias(t).String() == "time.Time"
}

// isDirective reports whether or not t is the
// type with the given name from the gosql package.
func isDirective(t types.Type, name string) bool {
	return types.Unalias(t).String() == "github.com/frk/gosql/v2."+name
}

// structOfFields returns the struct type whose fields are to be analyzed on
// their own, or nil if t isn't a struct, or if it's a value or a directive.
func structOfFields(t types.Type) *types.Struct {
	st, ok := t.Underlying().(*types.Struct)
	if !ok || IsTime(t) || HasOwnConversion(t) || isDirective(t, "Column") {
		return nil
	}
	return st
}

func isByte(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.Byte
}
