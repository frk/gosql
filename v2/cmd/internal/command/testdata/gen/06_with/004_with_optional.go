package with

import (
	"github.com/frk/gosql/v2"
)

type SelectWithOptionalQuery struct {
	With struct {
		Stats struct {
			_ []struct {
				UserId int  `sql:"p.user_id"`
				Posts  int  `sql:"* AS posts;count"`
				Views  *int `sql:"p.meta_views AS views;sum"`
			} `rel:"posts p"`
			_      gosql.GroupBy `sql:"p.user_id"`
			Having struct {
				MinPosts int `sql:"count(*) >="`
			}
		} `sql:"stats"`
	}
	Users []*struct {
		Id    int `sql:"id"`
		Stats *struct {
			UserId int  `sql:"user_id"`
			Posts  int  `sql:"posts"`
			Views  *int `sql:"views"`
		} `sql:"s.*"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"stats s ON s.user_id = u.id"`
	}
}
