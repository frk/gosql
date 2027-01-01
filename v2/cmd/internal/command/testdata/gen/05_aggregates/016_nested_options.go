package aggregates

import (
	"github.com/frk/gosql/v2"
)

// SelectNestedOptionsQuery selects the results of aggregates
// by their names, and compares a column with one of them.
type SelectNestedOptionsQuery struct {
	Posts []struct {
		Id    int `sql:"id"`
		Posts int `sql:"s.posts"`
		Views int `sql:"s.views"`
	} `rel:"posts p"`
	Join struct {
		Stats struct {
			Query struct {
				_ []struct {
					UserId int `sql:"x.user_id"`
					Posts  int `sql:"* AS posts;count"`
					Views  int `sql:"x.meta_views AS views;sum"`
				} `rel:"posts x"`
				_ gosql.GroupBy `sql:"x.user_id"`
			} `join:"inner s"`
			On struct {
				_ gosql.Column `sql:"s.user_id = p.user_id"`
			}
		}
	}
	Where struct {
		NotOldest struct {
			_ *int `rel:"posts.id o;min"`
		} `sql:"p.id >"`
	}
}
