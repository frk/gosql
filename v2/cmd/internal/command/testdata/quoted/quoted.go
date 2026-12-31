// Package quoted has queries whose names are quoted. Unquoted,
// "order" and "user" would be reserved, and "postCount" lower case.
package quoted

import (
	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/filter"
)

type Author struct {
	Id        int  `json:"id" sql:"id"`
	PostCount int  `json:"postCount" sql:"postCount"`
	LastId    *int `json:"lastId" sql:"lastId"`
	Meta      struct {
		Views int `json:"views" sql:"Views"`
	} `json:"meta" sql:"meta_*"`
}

type FilterAuthors struct {
	Author Author `rel:"order user"`
	filter.Params
}

type SelectAuthorsQuery struct {
	With struct {
		Order struct {
			Rows []struct {
				Id        int  `sql:"u.id"`
				PostCount int  `sql:"count(*) AS postCount"`
				LastId    *int `sql:"max(p.id) AS lastId"`
				Views     int  `sql:"sum(p.meta_views)::int AS meta_Views"`
			} `rel:"users u"`
			Join struct {
				_ gosql.InnerJoin `sql:"posts p ON p.user_id = u.id"`
			}
			_ gosql.GroupBy `sql:"u.id"`
		} `sql:"order"`
	}
	Authors []*Author `rel:"order user"`
	Where   struct {
		MinPosts int `sql:"postCount >="`
	}
	Filter FilterAuthors
	_      gosql.OrderBy `sql:"postCount DESC, user.id"`
	Total  int
}

type User struct {
	Id    int    `sql:"id;-w"`
	Email string `sql:"email"`
	Role  string `sql:"role;default"`
}

type InsertUserQuery struct {
	User       *User `rel:"users user"`
	OnConflict struct {
		_ gosql.Conflict `sql:"email"`
		_ gosql.Update   `sql:"email"`
	}
	_ gosql.Return `sql:"id, role"`
}
