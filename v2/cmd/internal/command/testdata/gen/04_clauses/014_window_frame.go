package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectWindowsQuery has more windows, one of them with a frame, and the first
// column has its own.
type SelectWindowsQuery struct {
	Posts []struct {
		Number int  `sql:"row_number() OVER (ORDER BY p.id)"`
		Share  int  `sql:"p.meta_views * 100 / greatest(sum(p.meta_views) OVER author, 1)"`
		Weekly int  `sql:"sum(p.meta_views) OVER recent"`
		PrevId *int `sql:"lag(p.id) OVER recent"`
	} `rel:"posts p"`
	Window struct {
		Author struct {
			_ gosql.PartitionBy `sql:"p.user_id"`
		} `sql:"author"`
		Recent struct {
			_ gosql.PartitionBy `sql:"p.user_id, p.meta_lang"`
			_ gosql.OrderBy     `sql:"p.id"`
			_ gosql.Frame       `sql:"ROWS BETWEEN 6 PRECEDING AND CURRENT ROW"`
		} `sql:"recent"`
	}
	_ gosql.OrderBy `sql:"p.id"`
}
