package clauses

import (
	"github.com/frk/gosql/v2"
)

type SelectLimitConstantQuery struct {
	Ids []int         `rel:"posts.id p"`
	_   gosql.OrderBy `sql:"p.id"`
	_   gosql.Limit   `sql:"10"`
	_   gosql.Offset  `sql:"20"`
}
