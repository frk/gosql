package where

import (
	"github.com/frk/gosql/v2"
)

// SelectSubqueryGroupQuery has subqueries in a group, and one in another one.
type SelectSubqueryGroupQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Role Role `sql:"u.role"`
		And  struct {
			Writers struct {
				_     []int `rel:"posts.user_id p"`
				Where struct {
					MinViews int `sql:"p.meta_views >="`
					Exists   struct {
						_     gosql.Relation `rel:"orders o"`
						Where struct {
							_ gosql.Column `sql:"o.user_id = p.user_id"`
						}
					}
				}
			} `sql:"u.id IN"`
			Or struct {
				Name string `sql:"u.name"`
			}
		}
	}
}
