package ok

import (
	"time"

	"github.com/frk/gosql/v2"
)

type NewPost struct {
	Title string `sql:"title"`
	Lang  string `sql:"meta_lang"`
	Views int    `sql:"meta_views"`
}

// SelectNewUserQuery creates a user together with their posts.
type SelectNewUserQuery struct {
	With struct {
		InsertUser struct {
			User *UserImport  `rel:"users"`
			_    gosql.Return `sql:"id, email"`
		} `sql:"new_user"`
		InsertPosts struct {
			Posts []*NewPost `rel:"posts p;unnest"`
			Set   struct {
				_      gosql.Column `sql:"user_id = u.id"`
				Prefix string       `sql:"title = $ || new.title"`
			}
			From struct {
				_ gosql.Relation `sql:"new_user u"`
			}
			Where struct {
				MinViews int `sql:"new.meta_views >="`
			}
			_ gosql.Return `sql:"id, user_id"`
		} `sql:"new_posts"`
		UpdateOthers struct {
			_   gosql.Relation `rel:"users u"`
			Set struct {
				_ gosql.Column `sql:"name = 'has ' || s.count"`
			}
			From struct {
				Stats struct {
					_     gosql.Relation `sql:"s"`
					Query struct {
						Rows []struct {
							Count int `sql:"count(*) AS count"`
						} `rel:"new_posts p"`
					}
				}
			}
			Where struct {
				Name string `sql:"u.name"`
			}
		} `sql:"others"`
	}
	User *struct {
		Id    int    `sql:"u.id"`
		Email string `sql:"u.email"`
		Posts int    `sql:"count(p.id)"`
	} `rel:"new_user u"`
	Join struct {
		_ gosql.LeftJoin `sql:"new_posts p ON p.user_id = u.id"`
	}
	_ gosql.GroupBy `sql:"u.id, u.email"`
}

// gosql:ignore
type DeleteOldPostsQuery struct {
	_     gosql.Relation `rel:"posts p"`
	Where struct {
		MaxId int `sql:"p.id <="`
	}
	_ gosql.Return `sql:"user_id, title"`
}

// InsertMovedPostsQuery moves the posts to another user.
type InsertMovedPostsQuery struct {
	With struct {
		Old DeleteOldPostsQuery `sql:"moved"`
	}
	_      gosql.Relation `rel:"posts"`
	Select struct {
		Rows []struct {
			UserId int    `sql:"u.id AS user_id"`
			Title  string `sql:"m.title"`
		} `rel:"moved m"`
		Join struct {
			_ gosql.InnerJoin `sql:"users u ON u.id <> m.user_id"`
		}
	}
	RowsAffected int
}

// UpdateManyWithQuery has slices in more than one of its queries.
type UpdateManyWithQuery struct {
	With struct {
		DeletePosts struct {
			Ids []int        `rel:"posts.id;unnest"`
			_   gosql.Return `sql:"user_id"`
		} `sql:"deleted"`
	}
	Members []MemberUpdate `rel:"users u;unnest"`
	Where   struct {
		_     gosql.Column `sql:"u.id IN (SELECT user_id FROM deleted)"`
		Email string       `sql:"u.email <>"`
	}
	Result []int `sql:"id"`
}

type InsertPostsFromQuery struct {
	Posts []*NewPost `rel:"posts"`
	Set   struct {
		_ gosql.Column `sql:"user_id = u.id"`
	}
	From struct {
		_ gosql.Relation `sql:"users u"`
	}
	Where struct {
		Email string `sql:"u.email"`
	}
	Result []int `sql:"id"`
}

type InsertUserIfNewQuery struct {
	Email string `rel:"users.email"`
	Set   struct {
		CreatedAt time.Time `sql:"created_at"`
	}
	Where struct {
		NotExists struct {
			_     gosql.Relation `rel:"users u"`
			Where struct {
				Name string `sql:"u.name"`
			}
		}
	}
	RowsAffected int
}

// InsertPostsWithQuery has a query in With that only reads.
type InsertPostsWithQuery struct {
	With struct {
		Author struct {
			Rows []struct {
				Id int `sql:"u.id"`
			} `rel:"users u"`
			Where struct {
				Email string `sql:"u.email"`
			}
		} `sql:"author"`
	}
	Posts []*NewPost `rel:"posts;unnest"`
	Set   struct {
		_ gosql.Column `sql:"user_id = a.id"`
	}
	From struct {
		_ gosql.Relation `sql:"author a"`
	}
	RowsAffected int
}
