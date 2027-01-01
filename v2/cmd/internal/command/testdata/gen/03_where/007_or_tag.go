package where

import (
	"github.com/frk/gosql/v2"
)

type SelectOrTagQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Email string       `sql:"u.email"`
		Name  string       `sql:"u.name" bool:"or"`
		_     gosql.Column `sql:"u.role = 'admin'" bool:"or"`
	}
}
