package nested

import (
	"github.com/frk/gosql/v2"
)

// SelectOptionalDeepQuery has an optional record in an optional record.
type SelectOptionalDeepQuery struct {
	Users []*struct {
		Id   int       `sql:"id"`
		Post *PostDeep `sql:"p.*"`
	} `rel:"users"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = users.id"`
		_ gosql.LeftJoin `sql:"users u ON u.id = p.user_id"`
	}
}

type PostDeep struct {
	Id     int    `sql:"id"`
	Title  string `sql:"title"`
	Author *User  `sql:"u.*"`
}
