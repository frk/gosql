package nested

import (
	"github.com/frk/gosql/v2"
)

// SelectJoinLateralQuery selects the users, each with the newest of the posts.
type SelectJoinLateralQuery struct {
	Rows []struct {
		Email string  `sql:"email"`
		Title *string `sql:"lp.title"`
	} `rel:"users u"`
	Join struct {
		LastPost struct {
			_     gosql.LeftJoin `sql:"lp;lateral"`
			Query struct {
				Posts []Post `rel:"posts p"`
				Where struct {
					_    gosql.Column `sql:"p.user_id = u.id"`
					Lang string       `sql:"p.meta_lang"`
				}
				_ gosql.OrderBy `sql:"p.id DESC"`
				_ gosql.Limit   `sql:"1"`
			}
		}
	}
}
