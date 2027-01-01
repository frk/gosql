package with

import (
	"github.com/frk/gosql/v2"
)

// SelectWithNestedQuery has a query in With that has its own With.
type SelectWithNestedQuery struct {
	With struct {
		Writer struct {
			With struct {
				Popular SelectPopularQuery `sql:"popular"`
			}
			_ []struct {
				Id     int    `sql:"u.id"`
				Email  string `sql:"u.email"`
				PostId int    `sql:"p.id AS post_id"`
			} `rel:"popular p"`
			Join struct {
				_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
			}
		} `sql:"writer"`
	}
	Writers []struct {
		Email  string `sql:"email"`
		PostId int    `sql:"post_id"`
	} `rel:"writer w"`
}
