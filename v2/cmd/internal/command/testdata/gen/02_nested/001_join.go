package nested

import (
	"github.com/frk/gosql/v2"
)

type SelectJoinQuery struct {
	Titles []string `rel:"posts.title p"`
	Join   struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	Where struct {
		Email string `sql:"u.email"`
	}
}
