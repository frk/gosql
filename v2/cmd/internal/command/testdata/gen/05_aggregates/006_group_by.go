package aggregates

import (
	"github.com/frk/gosql/v2"
)

type SelectGroupByQuery struct {
	Langs []struct {
		Lang  string `sql:"meta_lang"`
		Posts int    `sql:"count(*)"`
	} `rel:"posts p"`
	_ gosql.GroupBy `sql:"p.meta_lang"`
}
