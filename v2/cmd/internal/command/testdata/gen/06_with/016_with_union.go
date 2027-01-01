package with

import (
	"github.com/frk/gosql/v2"
)

// SelectWithUnionQuery joins the result of a UNION.
type SelectWithUnionQuery struct {
	With struct {
		Activity struct {
			_ []struct {
				UserId *int   `sql:"p.user_id"`
				What   string `sql:"p.title AS what"`
			} `rel:"posts p"`
			UnionAll struct {
				_ []struct {
					UserId *int   `sql:"o.user_id"`
					What   string `sql:"o.number"`
				} `rel:"orders o"`
			}
		} `sql:"activity"`
	}
	Activities []struct {
		Email string `sql:"u.email"`
		What  string `sql:"what"`
	} `rel:"activity a"`
	Join struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = a.user_id"`
	}
}
