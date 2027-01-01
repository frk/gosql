package where

import (
	"github.com/frk/gosql/v2"
)

type SelectOrGroupQuery struct {
	Ids   []int `rel:"posts.id p"`
	Where struct {
		UserId int `sql:"p.user_id"`
		Or     struct {
			Lang     string `sql:"p.meta_lang"`
			MinViews int    `sql:"p.meta_views >="`
		}
		Or2 struct {
			Title string       `sql:"p.title"`
			_     gosql.Column `sql:"p.meta_views = 0"`
		}
	}
}
