package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectLimitPointerQuery has no limit if the field is nil, and with zero no rows.
type SelectLimitPointerQuery struct {
	Ids   []int         `rel:"posts.id p"`
	_     gosql.OrderBy `sql:"p.id"`
	Limit *int
}
