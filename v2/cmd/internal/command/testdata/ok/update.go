package ok

import (
	"time"

	"github.com/frk/gosql/v2"
)

type UpdateMemberQuery struct {
	Member       *Member `rel:"users u"`
	RowsAffected int
}

type UpdateMemberCheckedQuery struct {
	Member *Member `rel:"users u"`
	Set    struct {
		_ gosql.Column `sql:"created_at = u.created_at + interval '1 day'"`
	}
	Where struct {
		CreatedAt time.Time `sql:"u.created_at"`
		Or        struct {
			Email string `sql:"u.email"`
		}
	}
	_ gosql.Return `sql:"created_at, label"`
}

type UpdateByEmailQuery struct {
	User struct {
		Id      int    `sql:"id"`
		Email   string `sql:"email"`
		Role    string `sql:"role;default"`
		Profile *struct {
			Name string `sql:"name;coalesce"`
		} `sql:"*"`
	} `rel:"users"`
	_ gosql.Key    `sql:"email"`
	_ gosql.Return `sql:"id"`
}

type MemberUpdate struct {
	Id        int       `sql:"id;-w"`
	Name      string    `sql:"name;nullempty"`
	Role      Role      `sql:"role"`
	CreatedAt time.Time `sql:"created_at"`
}

type UpdateMembersQuery struct {
	Members []*MemberUpdate `rel:"users u"`
	Set     struct {
		_ gosql.Column `sql:"created_at = u.created_at + interval '1 day'"`
	}
	Where struct {
		_      gosql.Column `sql:"u.created_at = new.created_at"`
		Domain string       `sql:"u.email LIKE '%' || $"`
	}
	_ gosql.Return `sql:"created_at"`
}

type UpdateMembersUnnestQuery struct {
	Members []MemberUpdate `rel:"users u;unnest"`
	Where   struct {
		Exists struct {
			_     gosql.Relation `rel:"posts p"`
			Where struct {
				_     gosql.Column `sql:"p.user_id = u.id"`
				_     gosql.Column `sql:"p.title <> new.name"`
				MinId int          `sql:"p.id >="`
			}
		}
	}
	RowsAffected int64
}

type UpdateFromQuery struct {
	_   gosql.Relation `rel:"users u"`
	Set struct {
		_      gosql.Column `sql:"name = s.last_title"`
		Suffix string       `sql:"email = u.email ||"`
	}
	From struct {
		_     gosql.Relation `sql:"posts p"`
		Stats struct {
			_     gosql.InnerJoin `sql:"s"`
			Query struct {
				Rows []struct {
					UserId    int    `sql:"p.user_id"`
					LastTitle string `sql:"max(p.title) AS last_title"`
				} `rel:"posts p"`
				Where struct {
					Lang string `sql:"p.meta_lang"`
				}
				_ gosql.GroupBy `sql:"p.user_id"`
			}
			_ gosql.Column `sql:"s.user_id = p.user_id"`
		}
	}
	Where struct {
		_      gosql.Column `sql:"u.id = p.user_id"`
		PostId int          `sql:"p.id"`
	}
	Result []struct {
		Name  *string `sql:"name"`
		Title string  `sql:"p.title"`
	}
}

type UpdateFromSubqueryQuery struct {
	Members []MemberUpdate `rel:"users u"`
	From    struct {
		Posts struct {
			_     gosql.Relation `sql:"p"`
			Query struct {
				UserIds []int `rel:"posts.user_id"`
				_       gosql.Distinct
			}
		}
	}
	Where struct {
		_ gosql.Column `sql:"p.user_id = u.id"`
	}
	Result []int `sql:"id"`
}

type UpdateAllQuery struct {
	Role         string `rel:"users.role"`
	_            gosql.All
	RowsAffected int
}

// The conditions of the update, and of the filter,
// must not be bypassed by an OR in a tag.
type UpdateUserOrQuery struct {
	User struct {
		Id   int    `sql:"id"`
		Name string `sql:"name"`
	} `rel:"users u"`
	Where struct {
		_ gosql.Column `sql:"u.role = 'admin' OR u.role = 'member'"`
	}
}

type SelectFilteredOrQuery struct {
	Ids   []int `rel:"users.id"`
	Where struct {
		_ gosql.Column `sql:"role = 'admin' OR role = 'member'"`
	}
	Filter FilterUsers
}
