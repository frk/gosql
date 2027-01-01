package clauses

import (
	"github.com/frk/gosql/v2"
)

type SelectOffsetDefaultQuery struct {
	Ids    []int         `rel:"posts.id p"`
	_      gosql.OrderBy `sql:"p.id"`
	Limit  int           `sql:"50"`
	Offset int           `sql:"1"`
}
