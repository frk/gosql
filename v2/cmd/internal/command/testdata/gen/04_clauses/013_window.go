package clauses

import (
	"github.com/frk/gosql/v2"
)

type SelectWindowQuery struct {
	Posts []struct {
		Id   int `sql:"id"`
		Rank int `sql:"rank() OVER w"`
	} `rel:"posts p"`
	Window struct {
		ByUser struct {
			_ gosql.PartitionBy `sql:"p.user_id"`
			_ gosql.OrderBy     `sql:"p.meta_views DESC"`
		} `sql:"w"`
	}
}
