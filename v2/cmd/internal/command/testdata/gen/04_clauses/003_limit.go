package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectLimitQuery has no limit if the field is zero.
type SelectLimitQuery struct {
	Ids   []int         `rel:"posts.id p"`
	_     gosql.OrderBy `sql:"p.id"`
	Limit int
}
