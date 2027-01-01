package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectLimitOneQuery has a single row, so its limit is 1 without a field that says so.
type SelectLimitOneQuery struct {
	Post  *Post `rel:"posts p"`
	Where struct {
		UserId int `sql:"p.user_id"`
	}
	_ gosql.OrderBy `sql:"p.id DESC"`
}
