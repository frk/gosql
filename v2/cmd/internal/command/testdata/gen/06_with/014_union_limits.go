package with

import (
	"github.com/frk/gosql/v2"
)

// SelectUnionLimitsQuery has a limit for the query
// in Union, and another one for all of the rows.
type SelectUnionLimitsQuery struct {
	Names    []string `rel:"users.email u"`
	UnionAll struct {
		_     []string      `rel:"posts.title p"`
		_     gosql.OrderBy `sql:"p.id DESC"`
		Limit int           `sql:"5"`
	}
	_      gosql.OrderBy `sql:"email"`
	Limit  int           `sql:"10"`
	Offset int
}
