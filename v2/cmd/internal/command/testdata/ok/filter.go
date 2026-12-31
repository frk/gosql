package ok

import (
	"time"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/filter"
)

type FilteredPost struct {
	Id     int    `json:"id" sql:"id"`
	UserId int    `json:"userId" sql:"user_id"`
	Title  string `json:"title" sql:"title"`
	Meta   struct {
		Lang  string `json:"lang" sql:"lang"`
		Views int    `json:"views" sql:"views"`
	} `json:"meta" sql:"meta_*"`
	// the name of a method is already taken
	Limit  int    `json:"limit" sql:"p.id + 1 AS limit;-r"`
	Secret string `json:"-" sql:"title;-r"`
	Hidden string `json:"hidden" sql:"title;-rf"`
}

type FilterPosts struct {
	Post  *FilteredPost `rel:"posts p"`
	Extra struct {
		Author struct {
			Name      *string   `json:"name" sql:"name;nullempty"`
			Role      Role      `json:"role" sql:"role"`
			CreatedAt time.Time `json:"createdAt" sql:"created_at"`
		} `json:"author" sql:"u.*"`
		Pair string `json:"pair" sql:"point(p.id, 1)"`
	}
	_ gosql.TextSearch `sql:"to_tsvector('simple', p.title)"`
	filter.Params
}

type SelectFilteredPostsQuery struct {
	Posts []*FilteredPost `rel:"posts p"`
	Join  struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	Where struct {
		MinId int `sql:"p.id >="`
		Or    struct {
			Lang string `sql:"p.meta_lang"`
		}
	}
	Filter FilterPosts
	_      gosql.OrderBy `sql:"p.id DESC"`
	Total  int
}

type FilterUsers struct {
	User struct {
		Id    int    `json:"id" sql:"id"`
		Email string `sql:"email"`
		Name  string `json:"name" sql:"name;coalesce"`
	} `rel:"users"`
	filter.Params
}

// SelectFilteredGroupsQuery has clauses that follow the filter.
type SelectFilteredGroupsQuery struct {
	Next func(*struct {
		Email string `sql:"email"`
		Posts int    `sql:"count(p.id)"`
	}) error `rel:"users"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = users.id"`
	}
	_      gosql.GroupBy `sql:"users.id"`
	Having struct {
		MinPosts int `sql:"count(p.id) >="`
	}
	Filter FilterUsers
	Total  int64
}

type SelectFilteredUsersForUpdateQuery struct {
	Ids    []int `rel:"users.id"`
	Filter FilterUsers
	_      gosql.ForUpdate
}

type SelectFilteredUsersCountQuery struct {
	Count  int `rel:"users"`
	Filter FilterUsers
}

type SelectFilteredUsersExistsQuery struct {
	Exists bool `rel:"users"`
	Where  struct {
		Role Role `sql:"role"`
	}
	Filter FilterUsers
}

type UpdateFilteredUsersQuery struct {
	Role         Role `rel:"users.role"`
	Filter       FilterUsers
	RowsAffected int
}

type DeleteFilteredPostsQuery struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		_ gosql.Relation `sql:"users u"`
	}
	Where struct {
		_ gosql.Column `sql:"u.id = p.user_id"`
	}
	Filter FilterPosts
	_      gosql.All
	Result []int `sql:"id"`
}
