package nested

import (
	"github.com/frk/gosql/v2"
)

type SelectOptionalOneQuery struct {
	Post *PostView `rel:"posts p"`
	Join struct {
		_ gosql.LeftJoin `sql:"users u ON u.id = p.user_id"`
	}
	Where struct {
		Id int `sql:"p.id"`
	}
}
