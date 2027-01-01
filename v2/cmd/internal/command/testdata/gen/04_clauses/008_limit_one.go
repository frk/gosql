package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectLimitOneQuery returns a single row, a query without a limit would do
// the same but Postgres would have to sort, and send, all of them.
type SelectLimitOneQuery struct {
	Post  *Post `rel:"posts p"`
	Where struct {
		UserId int `sql:"p.user_id"`
	}
	_ gosql.OrderBy `sql:"p.id DESC"`
	_ gosql.Limit   `sql:"1"`
}
