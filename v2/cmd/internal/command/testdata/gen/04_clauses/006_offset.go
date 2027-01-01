package clauses

import (
	"github.com/frk/gosql/v2"
)

type SelectOffsetQuery struct {
	Ids    []int         `rel:"posts.id p"`
	_      gosql.OrderBy `sql:"p.id"`
	Limit  int
	Offset int
}
