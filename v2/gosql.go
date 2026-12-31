// Package gosql defines the directives that are used together with the
// cmd/gosql tool to describe SQL queries as Go structs. The directives have no
// values, what they add to a query is the SQL in their "sql" tags.
package gosql

// Column is a condition that doesn't need a value, e.g.
//
//	Where struct {
//		_ gosql.Column `sql:"u.name IS NOT NULL"`
//	}
type Column struct{}

// The joins are used in a field named Join. The
// tag is the SQL that follows the JOIN keyword, e.g.
//
//	Join struct {
//		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
//	}
type (
	InnerJoin struct{}
	LeftJoin  struct{}
	RightJoin struct{}
	FullJoin  struct{}
	CrossJoin struct{}
)

// OrderBy adds the ORDER BY clause, e.g.
//
//	_ gosql.OrderBy `sql:"u.name DESC NULLS LAST, u.id"`
type OrderBy struct{}

// Limit adds the LIMIT clause with a constant, e.g.
//
//	_ gosql.Limit `sql:"10"`
//
// For a limit that's set at run time use a field named Limit.
type Limit struct{}

// Offset adds the OFFSET clause with a constant, e.g.
//
//	_ gosql.Offset `sql:"10"`
//
// For an offset that's set at run time use a field named Offset.
type Offset struct{}

// Distinct adds DISTINCT to a select. The tag is optional, e.g.
//
//	_ gosql.Distinct `sql:"ON (p.user_id)"`
type Distinct struct{}

// GroupBy adds the GROUP BY clause, e.g.
//
//	_ gosql.GroupBy `sql:"u.id"`
type GroupBy struct{}

// Window adds the WINDOW clause, e.g.
//
//	_ gosql.Window `sql:"w AS (PARTITION BY p.user_id ORDER BY p.id)"`
type Window struct{}

// For adds a locking clause, e.g.
//
//	_ gosql.For `sql:"UPDATE OF p SKIP LOCKED"`
type For struct{}
