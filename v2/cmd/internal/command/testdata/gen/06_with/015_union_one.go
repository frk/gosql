package with

import (
	"github.com/frk/gosql/v2"
)

// SelectUnionOneQuery selects the first of the names, from either table.
type SelectUnionOneQuery struct {
	Name  string `rel:"users.email u"`
	Union struct {
		_ string `rel:"posts.title"`
	}
	_ gosql.OrderBy `sql:"email"`
}
