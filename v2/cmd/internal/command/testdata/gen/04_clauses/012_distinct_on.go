package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectDistinctOnQuery selects the newest post of each user.
type SelectDistinctOnQuery struct {
	Posts []*Post          `rel:"posts p"`
	_     gosql.DistinctOn `sql:"p.user_id"`
	_     gosql.OrderBy    `sql:"p.user_id, p.id DESC"`
}
