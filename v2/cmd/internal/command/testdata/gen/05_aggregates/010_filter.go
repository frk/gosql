package aggregates

import (
	"github.com/frk/gosql/v2"
)

type SelectFilterQuery struct {
	Users []struct {
		UserId  int `sql:"user_id"`
		Popular int `sql:"count(*) FILTER (WHERE p.meta_views >= 1000)"`
		Unread  int `sql:"count(*) FILTER (WHERE p.meta_views = 0)"`
	} `rel:"posts p"`
	_ gosql.GroupBy `sql:"p.user_id"`
}
