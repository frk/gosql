package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectLocksQuery locks the rows of each table in a different way.
type SelectLocksQuery struct {
	Posts []*Post `rel:"posts p"`
	Join  struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	_ gosql.ForNoKeyUpdate `sql:"p;nowait"`
	_ gosql.ForKeyShare    `sql:"u"`
}
