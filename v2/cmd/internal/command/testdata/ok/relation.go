package ok

import (
	"github.com/frk/gosql/v2"
)

// SelectRelationQuery has queries that select all of the columns of their relation.
type SelectRelationQuery struct {
	With struct {
		Active struct {
			_     gosql.Relation `rel:"users u"`
			Where struct {
				MinId int `sql:"u.id >="`
			}
		} `sql:"active"`
		Copy struct {
			_ gosql.Relation `rel:"active"`
		} `sql:"copy"`
	}
	Users []*struct {
		Id       int     `sql:"id"`
		Name     *string `sql:"name"`
		LastPost *struct {
			Id    int    `sql:"id"`
			Title string `sql:"title"`
		} `sql:"lp.*"`
		Number int `sql:"n.n"`
	} `rel:"copy c"`
	Join struct {
		LastPost struct {
			_    gosql.Relation `rel:"posts p"`
			Join struct {
				_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
			}
			Where struct {
				_ gosql.Column `sql:"p.user_id = c.id"`
			}
			_ gosql.OrderBy `sql:"p.id DESC"`
			_ gosql.Limit   `sql:"1"`
		} `join:"left lp;lateral"`
		Numbers struct {
			_    gosql.Relation `rel:"generate_series() n"`
			Args struct {
				Start int `sql:"$::int"`
				Stop  int `sql:"$::int"`
			}
		} `join:"cross n"`
	}
	_ gosql.OrderBy `sql:"c.id, n.n"`
}

type UpdateRelationQuery struct {
	_   gosql.Relation `rel:"users u"`
	Set struct {
		_ gosql.Column `sql:"name = x.title"`
	}
	From struct {
		Posts struct {
			_     gosql.Relation `rel:"posts p"`
			Where struct {
				PostId int `sql:"p.id"`
			}
		} `sql:"x"`
	}
	Where struct {
		_ gosql.Column `sql:"u.id = x.user_id"`
	}
	RowsAffected int
}
