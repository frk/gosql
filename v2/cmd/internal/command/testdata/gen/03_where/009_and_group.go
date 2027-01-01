package where

import (
	"github.com/frk/gosql/v2"
)

// SelectAndGroupQuery has groups nested in each other.
type SelectAndGroupQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		MinId int `sql:"u.id >="`
		And   struct {
			Email string `sql:"u.email"`
			Or    struct {
				Name string `sql:"u.name"`
				Role Role   `sql:"u.role"`
			}
		}
		And2 struct {
			_ gosql.Column `sql:"u.name IS NULL"`
			_ gosql.Column `sql:"u.name <> u.email" bool:"or"`
		}
	}
}
