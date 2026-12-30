package postgres

import (
	"go/types"
	"reflect"
	"time"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5/pgtype"
)

// canEncode reports whether or not pgx can pass a
// value of the Go type t to a parameter of the given Postgres type.
func canEncode(m *pgtype.Map, oid uint32, t types.Type) bool {
	if query.HasOwnConversion(t) {
		return true
	}
	oid = knownOID(m, oid)
	v := reflect.New(reflectType(t)).Elem().Interface()
	return m.PlanEncode(oid, m.FormatCodeForOID(oid), v) != nil
}

// canScan reports whether or not pgx can scan
// a value of the given Postgres type into the Go type t.
func canScan(m *pgtype.Map, oid uint32, t types.Type) bool {
	if query.HasOwnConversion(t) {
		return true
	}
	oid = knownOID(m, oid)
	v := reflect.New(reflectType(t)).Interface()
	return reflect.TypeOf(m.PlanScan(oid, m.FormatCodeForOID(oid), v)) != failedScanPlan
}

// failedScanPlan is the type of the plan that pgx
// returns if there's no way to scan a value.
var failedScanPlan = reflect.TypeOf(
	pgtype.NewMap().PlanScan(pgtype.Int4OID, pgtype.BinaryFormatCode, new(chan int)))

// canScanNull reports whether or not NULL can be scanned into the Go type t.
func canScanNull(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map:
		return true
	}
	return query.HasOwnConversion(t)
}

// knownOID returns the oid, or, if pgx doesn't know the type, e.g. because
// it's an enum, the oid of text, since that is how its values are sent.
func knownOID(m *pgtype.Map, oid uint32) uint32 {
	if _, ok := m.TypeForOID(oid); !ok {
		return pgtype.TextOID
	}
	return oid
}

// reflectType returns the type that pgx handles in the same way as t.
func reflectType(t types.Type) reflect.Type {
	if query.IsTime(t) {
		return reflect.TypeFor[time.Time]()
	}
	if types.Unalias(t).String() == "time.Duration" {
		return reflect.TypeFor[time.Duration]()
	}

	switch t := t.Underlying().(type) {
	case *types.Basic:
		if rt, ok := basicTypes[t.Kind()]; ok {
			return rt
		}
	case *types.Pointer:
		return reflect.PointerTo(reflectType(t.Elem()))
	case *types.Slice:
		return reflect.SliceOf(reflectType(t.Elem()))
	case *types.Array:
		return reflect.ArrayOf(int(t.Len()), reflectType(t.Elem()))
	case *types.Map:
		return reflect.MapOf(reflectType(t.Key()), reflectType(t.Elem()))
	case *types.Interface:
		return reflect.TypeFor[any]()
	case *types.Struct:
		return reflect.TypeFor[struct{}]()
	}
	return reflect.TypeFor[chan int]() // not supported by pgx
}

var basicTypes = map[types.BasicKind]reflect.Type{
	types.Bool:    reflect.TypeFor[bool](),
	types.Int:     reflect.TypeFor[int](),
	types.Int8:    reflect.TypeFor[int8](),
	types.Int16:   reflect.TypeFor[int16](),
	types.Int32:   reflect.TypeFor[int32](),
	types.Int64:   reflect.TypeFor[int64](),
	types.Uint:    reflect.TypeFor[uint](),
	types.Uint8:   reflect.TypeFor[uint8](),
	types.Uint16:  reflect.TypeFor[uint16](),
	types.Uint32:  reflect.TypeFor[uint32](),
	types.Uint64:  reflect.TypeFor[uint64](),
	types.Float32: reflect.TypeFor[float32](),
	types.Float64: reflect.TypeFor[float64](),
	types.String:  reflect.TypeFor[string](),
}
