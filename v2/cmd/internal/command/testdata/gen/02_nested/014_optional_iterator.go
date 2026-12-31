package nested

import (
	"github.com/frk/gosql/v2"
)

type SelectOptionalIteratorQuery struct {
	Posts PostIterator `rel:"posts p"`
	Join  struct {
		_ gosql.LeftJoin `sql:"users u ON u.id = p.user_id"`
	}
}
