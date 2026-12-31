package sqldb

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// typeMaps has the maps that convert the values. They
// can't be used by more than one goroutine at a time.
var typeMaps = sync.Pool{New: func() any { return pgtype.NewMap() }}

// typeOID returns the OID of the type with the name, e.g. "jsonb" or "int4[]". The
// types that aren't known, e.g. enums, are sent, and received, as text.
func typeOID(m *pgtype.Map, name string) uint32 {
	elem, isArray := strings.CutSuffix(name, "[]")
	if isArray {
		name = "_" + elem // the name in pg_type
	}
	t, ok := m.TypeForName(name)
	switch {
	case ok:
		return t.OID
	case isArray:
		return pgtype.TextArrayOID
	}
	return pgtype.TextOID
}

// Value is an argument that needs to be converted.
type Value struct {
	typ   string
	value any
}

// Arg returns an argument for a parameter with the Postgres type, which is one that
// the drivers can't handle, e.g. "text[]". It's converted before the query is
// executed, and not by the method Value of driver.Valuer, because pgx
// loses the dimensions of an array that comes from that method.
func Arg(typ string, value any) Value { return Value{typ, value} }

// IsNil is used by the package filter.
func (v Value) IsNil() bool {
	rv := reflect.ValueOf(v.value)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}

// ArgFunc returns a function that passes the result of fn to [Arg].
func ArgFunc(typ string, fn func(any) (any, error)) func(any) (any, error) {
	return func(v any) (any, error) {
		v, err := fn(v)
		return Arg(typ, v), err
	}
}

// convertArgs replaces the arguments from Arg with their text.
func convertArgs(args []any) ([]any, error) {
	args = slices.Clone(args)
	for i, arg := range args {
		v, ok := arg.(Value)
		if !ok {
			continue
		}
		text, err := v.encode()
		if err != nil {
			return nil, fmt.Errorf("$%d: %w", i+1, err)
		}
		args[i] = text
	}
	return args, nil
}

// encode returns the text of the value, or nil if it's NULL.
func (v Value) encode() (any, error) {
	m := typeMaps.Get().(*pgtype.Map)
	defer typeMaps.Put(m)

	b, err := m.Encode(typeOID(m, v.typ), pgtype.TextFormatCode, v.value, nil)
	if err != nil || b == nil {
		return nil, err
	}
	return string(b), nil
}

// Into returns a destination for a column with the
// Postgres type, which is one that database/sql can't handle.
func Into(typ string, dest any) any { return target{typ, dest} }

type target struct {
	typ  string
	dest any
}

// Scan implements the sql.Scanner interface.
func (t target) Scan(src any) error {
	var text []byte
	switch src := src.(type) {
	case nil:
	case string:
		text = []byte(src)
	case []byte:
		text = src
	case time.Time: // that's how lib/pq returns time and timetz
		layout := "15:04:05.999999"
		if _, offset := src.Zone(); t.typ != "time" && offset%3600 == 0 {
			layout += "-07"
		} else if t.typ != "time" {
			layout += "-07:00"
		}
		text = []byte(src.Format(layout))
	default:
		return fmt.Errorf("unexpected value of type %T for %s", src, t.typ)
	}

	m := typeMaps.Get().(*pgtype.Map)
	defer typeMaps.Put(m)
	return m.Scan(typeOID(m, t.typ), pgtype.TextFormatCode, text, t.dest)
}
