package where

import (
	"github.com/frk/gosql/v2"
)

// SelectSubqueryValueQuery compares with the
// result of a query, also in the middle of a condition.
type SelectSubqueryValueQuery struct {
	Ids   []int `rel:"orders.id o"`
	Where struct {
		Average struct {
			_ []struct {
				Value float64 `sql:"avg(a.total)"`
			} `rel:"orders a"`
			Where struct {
				_ gosql.Column `sql:"a.user_id = o.user_id"`
			}
		} `sql:"o.total >"`
		Newest struct {
			_ []struct {
				Id int `sql:"max(n.id)"`
			} `rel:"orders n"`
		} `sql:"o.id > $ - 100"`
	}
}
