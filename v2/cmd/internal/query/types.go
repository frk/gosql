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

func isByte(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.Byte
}
