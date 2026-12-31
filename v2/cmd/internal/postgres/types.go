package postgres

import (
	"go/types"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// pgType is a Postgres type as it's known by pgx.
type pgType struct {
	// The OID of the type or, if pgx doesn't know the type, e.g. because
	// it's an enum, that of text, since that is how its values are sent.
	oid uint32
	// The name of the type, e.g. "jsonb" or "int4[]".
	name string
	// Indicates whether it's time or timetz.
	isTimeOfDay bool
}

// pgType returns the type with the OID.
func (c *checker) pgType(oid uint32) (*pgType, error) {
	typ := &pgType{oid: oid, isTimeOfDay: oid == pgtype.TimeOID || oid == timetzOID}
	if t, ok := c.conn.TypeMap().TypeForOID(oid); ok {
		typ.name = t.Name
		if elem, ok := strings.CutPrefix(t.Name, "_"); ok {
			typ.name = elem + "[]"
		}
		return typ, nil
	}
	typ.oid, typ.name = pgtype.TextOID, "text"
	if !c.conn.ForSQL {
		return typ, nil
	}

	// the package sqldb converts arrays of any type
	var name string
	row := c.conn.QueryRow(c.ctx, `SELECT format_type(oid, NULL)
		FROM pg_type WHERE oid = $1 AND typcategory = 'A' AND typelem <> 0`, oid)
	switch err := row.Scan(&name); {
	case err != nil && err != pgx.ErrNoRows:
		return nil, err
	case err == nil:
		typ.oid, typ.name = pgtype.TextArrayOID, name
	}
	return typ, nil
}

const timetzOID = 1266

// formats returns the formats in which the driver passes the values.
func (c *checker) formats(typ *pgType) []int16 {
	formats := []int16{c.conn.TypeMap().FormatCodeForOID(typ.oid)}
	if c.conn.ForSQL {
		formats = append(formats, pgtype.TextFormatCode)
	}
	return formats
}

// canEncode reports whether or not the driver can pass
// a value of the Go type t to a parameter of the Postgres type.
func (c *checker) canEncode(typ *pgType, t types.Type) bool {
	if query.HasOwnConversion(t) {
		return true
	}
	v := reflect.New(reflectType(t)).Elem().Interface()
	for _, format := range c.formats(typ) {
		if c.conn.TypeMap().PlanEncode(typ.oid, format, v) == nil {
			return false
		}
	}
	return true
}

// canScan reports whether or not the driver can scan
// a value of the Postgres type into the Go type t.
func (c *checker) canScan(typ *pgType, t types.Type) bool {
	if query.HasOwnConversion(t) {
		return true
	}
	v := reflect.New(reflectType(t)).Interface()
	for _, format := range c.formats(typ) {
		plan := c.conn.TypeMap().PlanScan(typ.oid, format, v)
		if reflect.TypeOf(plan) == failedScanPlan {
			return false
		}
	}
	return true
}

// argType returns the name of the Postgres type if a value of the Go
// type t has to be converted to it, or an empty string if the driver does it.
func (c *checker) argType(typ *pgType, t types.Type) string {
	if !c.conn.ForSQL || isPlain(typ, t, "Value") {
		return ""
	}
	return typ.name
}

// targetType is like argType, but for the opposite direction.
func (c *checker) targetType(typ *pgType, t types.Type) string {
	// lib/pq returns a time.Time, which other types don't expect
	needsText := typ.isTimeOfDay && !types.IsInterface(t)
	if !c.conn.ForSQL || isPlain(typ, t, "Scan") && !needsText {
		return ""
	}
	return typ.name
}

// isPlain reports whether or not database/sql, with any of its drivers, can by
// itself convert between the types. The method is that of the
// interface with which the Go type can do it on its own.
func isPlain(typ *pgType, t types.Type, method string) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	if types.IsInterface(t) ||
		types.NewMethodSet(types.NewPointer(t)).Lookup(nil, method) != nil {
		return true
	}
	if query.IsTime(t) {
		return slices.Contains([]string{"date", "timestamp", "timestamptz"}, typ.name)
	}
	switch t := t.Underlying().(type) {
	case *types.Slice:
		return typ.name == "bytea"
	case *types.Basic:
		var names []string
		switch info := t.Info(); {
		case info&types.IsBoolean != 0:
			names = []string{"bool"}
		case info&types.IsInteger != 0:
			names = []string{"int2", "int4", "int8"}
		case info&types.IsFloat != 0:
			names = []string{"float4", "float8", "numeric"}
		case info&types.IsString != 0:
			names = []string{"text", "varchar", "bpchar", "name"}
		}
		return slices.Contains(names, typ.name)
	}
	return false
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
