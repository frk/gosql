package nested

import (
	"github.com/frk/gosql/v2"
)

type SelectOptionalTwoQuery struct {
	Users []*struct {
		Id    int   `sql:"id"`
		Post  *Post `sql:"p.*"`
		Order *struct {
			Id     int      `sql:"id"`
			Number string   `sql:"number"`
			Tags   []string `sql:"tags"`
		} `sql:"o.*"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
		_ gosql.LeftJoin `sql:"orders o ON o.user_id = u.id"`
	}
}
