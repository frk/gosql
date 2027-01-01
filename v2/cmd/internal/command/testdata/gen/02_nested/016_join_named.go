package nested

import (
	"github.com/frk/gosql/v2"
)

// PostStats is a query that's only used in other queries.
type PostStats struct {
	_ []struct {
		UserId int `sql:"user_id"`
		Posts  int `sql:"count(*) AS posts"`
	} `rel:"posts p"`
	Where struct {
		MinViews int `sql:"p.meta_views >="`
	}
	_ gosql.GroupBy `sql:"p.user_id"`
}

type SelectJoinNamedQuery struct {
	Rows []struct {
		Email string `sql:"email"`
		Posts int    `sql:"s.posts"`
	} `rel:"users u"`
	Join struct {
		Stats struct {
			Query PostStats `join:"inner s"`
			On    struct {
				_        gosql.Column `sql:"s.user_id = u.id"`
				MinPosts int          `sql:"s.posts >="`
			}
		}
	}
}
