package aggregates

import (
	"github.com/frk/gosql/v2"
)

// SelectGroupingSetsQuery has the numbers for each language of each
// user, for each user, and for all of them. What's not grouped by is NULL.
type SelectGroupingSetsQuery struct {
	Rows []struct {
		UserId *int    `sql:"user_id"`
		Lang   *string `sql:"meta_lang"`
		Posts  int     `sql:"count(*)"`
		Level  int     `sql:"grouping(p.user_id, p.meta_lang)"`
	} `rel:"posts p"`
	_ gosql.GroupBy `sql:"ROLLUP (p.user_id, p.meta_lang)"`
	_ gosql.OrderBy `sql:"p.user_id NULLS LAST, p.meta_lang NULLS LAST"`
}
