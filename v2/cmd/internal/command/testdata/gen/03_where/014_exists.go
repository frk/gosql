package where

import (
	"github.com/frk/gosql/v2"
)

type SelectExistsQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Exists struct {
			_     gosql.Relation `rel:"posts p"`
			Where struct {
				_    gosql.Column `sql:"p.user_id = u.id"`
				Lang string       `sql:"p.meta_lang"`
			}
		}
		NotExists struct {
			_     gosql.Relation `rel:"orders o"`
			Where struct {
				_        gosql.Column `sql:"o.user_id = u.id"`
				MinTotal float64      `sql:"o.total >="`
			}
		}
	}
}
