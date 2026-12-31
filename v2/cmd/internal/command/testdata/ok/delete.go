package ok

import (
	"github.com/frk/gosql/v2"
)

type DeletePostQuery struct {
	Id           int `rel:"posts.id"`
	RowsAffected int
}

type PostKey struct {
	Id     int    `sql:"id"`
	UserId int    `sql:"user_id"`
	Title  string `sql:"title"`
}

type DeletePostReturnQuery struct {
	Post  *PostKey `rel:"posts p"`
	Using struct {
		_    gosql.Relation `sql:"users u"`
		Same struct {
			_     gosql.InnerJoin `sql:"users u2"`
			_     gosql.Column    `sql:"u2.id = u.id"`
			Email string          `sql:"u2.email"`
		}
	}
	Where struct {
		_    gosql.Column `sql:"u.id = p.user_id"`
		Lang string       `sql:"p.meta_lang"`
		Or   struct {
			Views int `sql:"p.meta_views >"`
		}
	}
	_ gosql.Return `sql:"user_id, title"`
}

type DeletePostsQuery struct {
	Posts []*PostKey   `rel:"posts p"`
	_     gosql.Key    `sql:"user_id, title"`
	_     gosql.Return `sql:"id"`
}

type DeletePostIdsQuery struct {
	Ids   []int `rel:"posts.id;unnest"`
	Using struct {
		_ gosql.Relation `sql:"users u"`
	}
	Where struct {
		_     gosql.Column `sql:"u.id = posts.user_id"`
		Email string       `sql:"u.email"`
	}
	Result []*PostKey
}

type DeleteUsersWithoutPostsQuery struct {
	_     gosql.Relation `rel:"users u"`
	Using struct {
		Counts struct {
			_     gosql.Relation `sql:"c"`
			Query struct {
				Rows []struct {
					Id    int `sql:"u.id"`
					Posts int `sql:"count(p.id) AS posts"`
				} `rel:"users u"`
				Join struct {
					_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
				}
				Where struct {
					Role string `sql:"u.role"`
				}
				_ gosql.GroupBy `sql:"u.id"`
			}
		}
	}
	Where struct {
		_         gosql.Column `sql:"c.id = u.id"`
		MaxPosts  int          `sql:"c.posts <="`
		NotExists struct {
			_     gosql.Relation `rel:"posts p"`
			Where struct {
				_     gosql.Column `sql:"p.user_id = u.id"`
				Views int          `sql:"p.meta_views >"`
			}
		}
	}
	Result []string `sql:"u.email"`
}

type DeleteAllPostsQuery struct {
	_            gosql.Relation `rel:"posts"`
	_            gosql.All
	RowsAffected int
}
