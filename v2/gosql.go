// Package gosql defines the directives that are used together with the
// cmd/gosql tool to describe SQL queries as Go structs.
package gosql

// Column is a condition that doesn't need a value, e.g.
//
//	Where struct {
//		_ gosql.Column `sql:"u.name IS NOT NULL"`
//	}
type Column struct{}
