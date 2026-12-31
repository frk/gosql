package ok

import (
	"github.com/frk/gosql/v2"
)

type SelectLimitDirectiveQuery struct {
	Ids []int         `rel:"users.id"`
	_   gosql.OrderBy `sql:"name DESC NULLS LAST, id"`
	_   gosql.Limit   `sql:"1"`
	_   gosql.Offset  `sql:"1"`
}

type SelectLimitFieldQuery struct {
	Ids    []int         `rel:"users.id"`
	_      gosql.OrderBy `sql:"id"`
	Limit  int
	Offset *int64
}

type SelectLimitDefaultQuery struct {
	Ids    []int         `rel:"users.id"`
	_      gosql.OrderBy `sql:"id"`
	Limit  uint          `sql:"1"`
	Offset int           `sql:"1"`
}
