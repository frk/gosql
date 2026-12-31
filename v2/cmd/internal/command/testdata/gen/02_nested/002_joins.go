package nested

import (
	"github.com/frk/gosql/v2"
)

type SelectJoinsQuery struct {
	Rows []struct {
		Email  string  `sql:"email"`
		Title  string  `sql:"p.title"`
		Number *string `sql:"o.number"`
	} `rel:"users u"`
	Join struct {
		_ gosql.InnerJoin `sql:"posts p ON p.user_id = u.id"`
		_ gosql.LeftJoin  `sql:"orders o ON o.user_id = u.id AND o.total > 0"`
	}
	_ gosql.OrderBy `sql:"u.id, p.id"`
}
