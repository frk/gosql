package clauses

import (
	"github.com/frk/gosql/v2"
)

type SelectDistinctColumnsQuery struct {
	Langs []struct {
		UserId int    `sql:"user_id"`
		Lang   string `sql:"meta_lang"`
	} `rel:"posts p"`
	_ gosql.Distinct
}
