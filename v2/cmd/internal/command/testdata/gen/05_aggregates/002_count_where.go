package aggregates

import (
	"github.com/frk/gosql/v2"
)

type SelectCountWhereQuery struct {
	Count int64 `rel:"posts p"`
	Join  struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	Where struct {
		Email string `sql:"u.email"`
	}
}
