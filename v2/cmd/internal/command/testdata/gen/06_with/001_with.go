package with

import (
	"github.com/frk/gosql/v2"
)

type SelectWithQuery struct {
	With struct {
		Recent struct {
			_     gosql.Relation `rel:"posts x"`
			_     gosql.OrderBy  `sql:"x.id DESC"`
			Limit int
		} `sql:"recent"`
	}
	Posts []Post `rel:"recent p"`
	Where struct {
		Lang string `sql:"p.meta_lang"`
	}
}
