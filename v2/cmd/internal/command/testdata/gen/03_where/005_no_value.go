package where

import (
	"github.com/frk/gosql/v2"
)

type SelectNoValueQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		_ gosql.Column `sql:"u.name IS NOT NULL"`
		_ gosql.Column `sql:"u.created_at > now() - interval '1 day'"`
	}
}
