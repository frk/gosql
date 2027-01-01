package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectLimitDefaultQuery returns 50 rows at most if the field is zero.
type SelectLimitDefaultQuery struct {
	Ids   []int         `rel:"posts.id p"`
	_     gosql.OrderBy `sql:"p.id"`
	Limit int           `sql:"50"`
}
