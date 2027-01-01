package where

import (
	"github.com/frk/gosql/v2"
)

// SelectOrInTagQuery has an OR in a tag, which must not affect the other conditions.
type SelectOrInTagQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Role Role         `sql:"u.role"`
		_    gosql.Column `sql:"u.name IS NULL OR u.name = ''"`
	}
}
