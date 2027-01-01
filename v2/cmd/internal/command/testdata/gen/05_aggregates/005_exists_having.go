package aggregates

import (
	"github.com/frk/gosql/v2"
)

// SelectExistsHavingQuery says whether any user has at least that many posts.
type SelectExistsHavingQuery struct {
	Exists bool          `rel:"posts p"`
	_      gosql.GroupBy `sql:"p.user_id"`
	Having struct {
		MinPosts int `sql:"count(*) >="`
	}
}
