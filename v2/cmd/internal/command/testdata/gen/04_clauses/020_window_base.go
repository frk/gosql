package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectWindowBaseQuery has windows that build on the first one.
type SelectWindowBaseQuery struct {
	Posts []struct {
		Id    int `sql:"id"`
		Total int `sql:"sum(p.meta_views) OVER author"`
		Rank  int `sql:"rank() OVER popular"`
		Sum   int `sql:"sum(p.meta_views) OVER recent"`
	} `rel:"posts p"`
	Window struct {
		Author struct {
			_ gosql.PartitionBy `sql:"p.user_id"`
		} `sql:"author"`
		Popular struct {
			_ gosql.Window  `sql:"author"`
			_ gosql.OrderBy `sql:"p.meta_views DESC"`
		} `sql:"popular"`
		Recent struct {
			_ gosql.Window  `sql:"author"`
			_ gosql.OrderBy `sql:"p.id"`
			_ gosql.Frame   `sql:"ROWS 6 PRECEDING"`
		} `sql:"recent"`
	}
}
