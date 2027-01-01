package clauses

import (
	"github.com/frk/gosql/v2"
)

type SelectDistinctQuery struct {
	UserIds []int `rel:"posts.user_id"`
	_       gosql.Distinct
}
