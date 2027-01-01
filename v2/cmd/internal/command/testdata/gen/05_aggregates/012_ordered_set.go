package aggregates

import (
	"github.com/frk/gosql/v2"
)

type SelectOrderedSetQuery struct {
	Langs []struct {
		Lang   string   `sql:"meta_lang"`
		Median *float64 `sql:"percentile_cont(0.5) WITHIN GROUP (ORDER BY p.meta_views)"`
		Usual  *int     `sql:"mode() WITHIN GROUP (ORDER BY p.meta_views)"`
	} `rel:"posts p"`
	_ gosql.GroupBy `sql:"p.meta_lang"`
}
