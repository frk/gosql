package ok

import (
	"github.com/frk/gosql/v2"
)

// SelectMembersQuery is used on its own and in the With of other queries.
type SelectMembersQuery struct {
	Members []struct {
		Id    int    `sql:"id"`
		Email string `sql:"email"`
		Name  string `sql:"name;coalesce"`
	} `rel:"users u"`
	Where struct {
		Domain string `sql:"u.email LIKE '%@' || $"`
	}
}

type SelectWithQuery struct {
	With struct {
		Member SelectMembersQuery `sql:"member"`
		Thread struct {
			Posts []struct {
				Id     int `sql:"p.id"`
				UserId int `sql:"p.user_id"`
				Depth  int `sql:"0 AS depth"`
			} `rel:"posts p"`
			Where struct {
				RootId int `sql:"p.id"`
			}
			UnionAll struct {
				Posts []struct {
					Id     int `sql:"p.id"`
					UserId int `sql:"p.user_id"`
					Depth  int `sql:"t.depth + 1"`
				} `rel:"posts p"`
				Join struct {
					_ gosql.InnerJoin `sql:"thread t ON p.id = t.id + 1"`
				}
				Where struct {
					MaxDepth int `sql:"t.depth <"`
				}
			}
		} `sql:"thread"`
		Stats struct {
			Users []struct {
				UserId int `sql:"t.user_id"`
				Posts  int `sql:"count(*) AS posts"`
			} `rel:"thread t"`
			_      gosql.GroupBy `sql:"t.user_id"`
			Having struct {
				MinPosts int `sql:"count(*) >="`
			}
			_     gosql.OrderBy `sql:"posts DESC"`
			Limit int           `sql:"10"`
		} `sql:"stats;materialized"`
	}
	Members []struct {
		Email string `sql:"email"`
		Name  string `sql:"name"`
		Stats *struct {
			UserId int `sql:"user_id"`
			Posts  int `sql:"posts"`
		} `sql:"s.*"`
	} `rel:"member m"`
	Join struct {
		_ gosql.LeftJoin `sql:"stats s ON s.user_id = m.id"`
	}
	_     gosql.OrderBy `sql:"m.id"`
	Limit int           `sql:"20"`
}

// The query in With has its own With, and one that hides the outer one.
type SelectWithNestedQuery struct {
	With struct {
		X struct {
			Ids []int `rel:"users.id"`
		} `sql:"x"`
		Y struct {
			With struct {
				X struct {
					Rows []struct {
						Id   int     `sql:"x.id"`
						Name *string `sql:"u.name"`
					} `rel:"x"`
					Join struct {
						_ gosql.InnerJoin `sql:"users u ON u.id = x.id"`
					}
				} `sql:"x;not materialized"`
			}
			Names []*string `rel:"x.name"`
		} `sql:"y"`
		HasNoPosts struct {
			NotExists bool `rel:"posts"`
		} `sql:"has_no_posts"`
	}
	Rows []struct {
		Name       *string `sql:"y.name"`
		HasNoPosts bool    `sql:"h.not_exists"`
	} `rel:"y"`
	Join struct {
		_ gosql.CrossJoin `sql:"has_no_posts h"`
	}
}

type SelectUnionQuery struct {
	Names []string `rel:"users.email u"`
	Where struct {
		Email string `sql:"u.email"`
	}
	UnionAll struct {
		Titles []string `rel:"posts.title p"`
		Where  struct {
			UserId int `sql:"p.user_id"`
		}
		_     gosql.OrderBy `sql:"p.id DESC"`
		Limit int
	}
	Union2 struct {
		Names []string `rel:"users.email"`
	}
	Except struct {
		Titles []string `rel:"posts.title p"`
		Where  struct {
			Title string `sql:"p.title"`
		}
	}
	_     gosql.OrderBy `sql:"email DESC"`
	Limit int           `sql:"10"`
}

type SelectUnionOptionalQuery struct {
	Rows []UserWithPost `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id AND p.id = 1"`
	}
	UnionAll struct {
		Rows []UserWithPost `rel:"users u"`
		Join struct {
			_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id AND p.id = 2"`
		}
	}
	_ gosql.OrderBy `sql:"email, title"`
}

type UserWithPost struct {
	Email string `sql:"email"`
	Post  *struct {
		Id    int    `sql:"p.id AS post_id"`
		Title string `sql:"title"`
	} `sql:"p.*"`
}
