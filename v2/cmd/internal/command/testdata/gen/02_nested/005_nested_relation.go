package nested

import (
	"github.com/frk/gosql/v2"
)

type SelectNestedRelationQuery struct {
	Posts []*struct {
		Id     int    `sql:"id"`
		Title  string `sql:"title"`
		Author User   `sql:"u.*"`
	} `rel:"posts p"`
	Join struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
}
