package clauses

import (
	"github.com/frk/gosql/v2"
)

type SelectOrderByQuery struct {
	Ids []int         `rel:"users.id u"`
	_   gosql.OrderBy `sql:"u.name DESC NULLS LAST, lower(u.email), u.id"`
}
