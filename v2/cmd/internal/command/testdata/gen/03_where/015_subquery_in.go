package where

import (
	"github.com/frk/gosql/v2"
)

type SelectSubqueryInQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Writers struct {
			_     []int `rel:"posts.user_id p"`
			Where struct {
				MinViews int `sql:"p.meta_views >="`
			}
		} `sql:"u.id IN"`
		Banned struct {
			_ []struct {
				Email string `sql:"split_part(o.number, ':', 2)"`
			} `rel:"orders o"`
			Where struct {
				_ gosql.Column `sql:"o.number LIKE 'ban:%'"`
			}
		} `sql:"u.email NOT IN"`
	}
}
