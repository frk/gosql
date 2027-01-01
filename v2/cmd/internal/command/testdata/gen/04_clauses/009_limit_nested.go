package clauses

import (
	"github.com/frk/gosql/v2"
)

// SelectLimitNestedQuery has limits also in its nested queries. The
// variables are numbered in the order of the parameters.
type SelectLimitNestedQuery struct {
	With struct {
		Active struct {
			_     gosql.Relation `rel:"users u"`
			_     gosql.OrderBy  `sql:"u.created_at DESC"`
			Limit int            `sql:"100"`
		} `sql:"active"`
	}
	Rows []struct {
		Email string `sql:"a.email"`
		Title string `sql:"lp.title"`
	} `rel:"active a"`
	Join struct {
		LastPosts struct {
			_     gosql.Relation `rel:"posts p"`
			Where struct {
				_ gosql.Column `sql:"p.user_id = a.id"`
			}
			_     gosql.OrderBy `sql:"p.id DESC"`
			Limit int
		} `join:"inner lp;lateral"`
	}
	Limit int `sql:"20"`
}
