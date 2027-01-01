package with

import (
	"github.com/frk/gosql/v2"
)

// SelectEverythingQuery ranks the writers by the posts that
// follow one another, and adds those that have only orders.
type SelectEverythingQuery struct {
	With struct {
		Popular SelectPopularQuery `sql:"popular;not materialized"`
		Thread  struct {
			_ []struct {
				Id     int `sql:"p.id"`
				UserId int `sql:"p.user_id"`
				Depth  int `sql:"1 AS depth"`
			} `rel:"popular p"`
			UnionAll struct {
				_ []struct {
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
			_ []struct {
				UserId  int  `sql:"t.user_id"`
				Posts   int  `sql:"t.id AS posts;count,distinct"`
				Longest *int `sql:"t.depth AS longest;max"`
			} `rel:"thread t"`
			_ gosql.GroupBy `sql:"t.user_id"`
		} `sql:"stats;materialized"`
	}
	Writers []*struct {
		Id     int    `sql:"u.id"`
		Email  string `sql:"u.email"`
		Posts  int    `sql:"s.posts"`
		Orders int    `sql:"0 AS orders"`
		Rank   int    `sql:"rank() OVER w AS rank"`
	} `rel:"stats s"`
	Join struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = s.user_id"`
	}
	Where struct {
		Roles []string `sql:"u.role::text = ANY"`
	}
	Window struct {
		ByPosts struct {
			_ gosql.OrderBy `sql:"s.posts DESC, s.longest DESC"`
		} `sql:"w"`
	}
	UnionAll struct {
		_ []struct {
			Id     int    `sql:"u.id"`
			Email  string `sql:"u.email"`
			Posts  int    `sql:"0"`
			Orders int    `sql:"o.id;count"`
			Rank   int    `sql:"0"`
		} `rel:"users u"`
		Join struct {
			_ gosql.InnerJoin `sql:"orders o ON o.user_id = u.id"`
		}
		Where struct {
			NotIn struct {
				_ []int `rel:"stats.user_id"`
			} `sql:"u.id NOT IN"`
			MinTotal float64 `sql:"o.total >="`
		}
		_ gosql.GroupBy `sql:"u.id"`
	}
	_     gosql.OrderBy `sql:"rank, id"`
	Limit int           `sql:"50"`
}
