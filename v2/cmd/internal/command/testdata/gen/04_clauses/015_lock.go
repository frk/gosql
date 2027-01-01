package clauses

import (
	"github.com/frk/gosql/v2"
)

type SelectLockQuery struct {
	Ids   []int `rel:"posts.id p"`
	Where struct {
		UserId int `sql:"p.user_id"`
	}
	_ gosql.ForUpdate
}
