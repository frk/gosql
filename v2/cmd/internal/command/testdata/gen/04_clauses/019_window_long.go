package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectWindowLongQuery has only two parts in its window, but they're too long for one line.
type SelectWindowLongQuery struct {
	Posts []struct {
		Id   int `sql:"id"`
		Rank int `sql:"dense_rank() OVER w"`
	} `rel:"posts p"`
	Window struct {
		ByUser struct {
			_ gosql.PartitionBy `sql:"p.user_id, p.meta_lang"`
			_ gosql.OrderBy     `sql:"p.meta_views DESC NULLS LAST, lower(p.title), p.id"`
		} `sql:"w"`
	}
}
