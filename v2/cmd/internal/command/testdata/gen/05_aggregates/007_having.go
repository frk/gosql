package aggregates

import (
	"github.com/frk/gosql/v2"
)

type SelectHavingQuery struct {
	Users []struct {
		Id    int    `sql:"id"`
		Email string `sql:"email"`
		Posts int    `sql:"count(p.id)"`
	} `rel:"users u"`
	Join struct {
		_ gosql.InnerJoin `sql:"posts p ON p.user_id = u.id"`
	}
	Where struct {
		Lang string `sql:"p.meta_lang"`
	}
	_      gosql.GroupBy `sql:"u.id"`
	Having struct {
		MinPosts int `sql:"count(p.id) >="`
		Or       struct {
			MinViews int `sql:"sum(p.meta_views) >="`
		}
	}
	_ gosql.OrderBy `sql:"count(p.id) DESC, u.id"`
}
