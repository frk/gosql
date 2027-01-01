package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectLockOptionsQuery takes the next ticket that no one else is working on.
type SelectLockOptionsQuery struct {
	Id    int `rel:"tickets.id t"`
	Where struct {
		_ gosql.Column `sql:"t.state = 'open'"`
	}
	_ gosql.OrderBy   `sql:"t.id"`
	_ gosql.Limit     `sql:"1"`
	_ gosql.ForUpdate `sql:"t;skip locked"`
}
