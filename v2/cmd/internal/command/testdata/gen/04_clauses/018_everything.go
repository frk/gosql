package clauses

import (
	"time"

	"github.com/frk/gosql/v2"
)

// SelectEverythingQuery selects a page of the best posts of each user. The
// page starts after the last post of the previous one.
type SelectEverythingQuery struct {
	With struct {
		Ranked struct {
			_ []struct {
				Id     int    `sql:"p.id"`
				Title  string `sql:"p.title"`
				Author string `sql:"u.email AS author"`
				Views  int    `sql:"p.meta_views AS views"`
				Rank   int    `sql:"rank() OVER w AS rank"`
			} `rel:"posts p"`
			Join struct {
				_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
			}
			Where struct {
				Since time.Time `sql:"u.created_at >="`
			}
			Window struct {
				ByUser struct {
					_ gosql.PartitionBy `sql:"p.user_id"`
					_ gosql.OrderBy     `sql:"p.meta_views DESC, p.id"`
				} `sql:"w"`
			}
		} `sql:"ranked"`
	}
	Posts []*struct {
		Id     int    `sql:"id"`
		Title  string `sql:"title"`
		Author string `sql:"author"`
		Views  int    `sql:"views"`
	} `rel:"ranked r"`
	Where struct {
		MaxRank int `sql:"r.rank <="`
		After   struct {
			Views int
			Id    int
		} `sql:"(r.views, r.id) < ($, $)"`
	}
	_     gosql.OrderBy `sql:"r.views DESC, r.id DESC"`
	Limit int           `sql:"20"`
}
