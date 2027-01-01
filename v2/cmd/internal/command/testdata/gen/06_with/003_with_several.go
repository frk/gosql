package with

import (
	"github.com/frk/gosql/v2"
)

// SelectWithSeveralQuery has queries that select from the preceding ones.
type SelectWithSeveralQuery struct {
	With struct {
		Popular SelectPopularQuery `sql:"popular;materialized"`
		Writer  struct {
			_    gosql.Relation `rel:"users u"`
			Join struct {
				_ gosql.InnerJoin `sql:"popular p ON p.user_id = u.id"`
			}
		} `sql:"writer;not materialized"`
	}
	Users []*User       `rel:"writer w"`
	_     gosql.OrderBy `sql:"w.id"`
}
