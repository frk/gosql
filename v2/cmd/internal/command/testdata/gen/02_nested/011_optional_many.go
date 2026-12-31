package nested

import (
	"github.com/frk/gosql/v2"
)

type SelectOptionalManyQuery struct {
	Posts []*PostView `rel:"posts p"`
	Join  struct {
		_ gosql.LeftJoin `sql:"users u ON u.id = p.user_id"`
	}
}
