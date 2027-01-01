package aggregates

import (
	"time"

	"github.com/frk/gosql/v2"
)

// SelectEverythingQuery compares the active writers of each language.
type SelectEverythingQuery struct {
	Langs []*struct {
		Lang    string    `sql:"p.meta_lang"`
		Writers int       `sql:"count(DISTINCT p.user_id)"`
		Views   int       `sql:"sum(p.meta_views);coalesce"`
		Popular int       `sql:"count(*) FILTER (WHERE p.meta_views >= 1000)"`
		Share   *float64  `sql:"sum(p.meta_views) * 100.0 / nullif(sum(sum(p.meta_views)) OVER (), 0)"`
		Rank    int       `sql:"rank() OVER w"`
		Latest  []string  `sql:"(array_agg(p.title ORDER BY p.id DESC))[1:3]"`
		Newest  time.Time `sql:"max(u.created_at);coalesce(now())"`
	} `rel:"posts p"`
	Join struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	Where struct {
		Since     time.Time `sql:"u.created_at >="`
		NotExists struct {
			_     gosql.Relation `rel:"orders o"`
			Where struct {
				_ gosql.Column `sql:"o.user_id = u.id"`
				_ gosql.Column `sql:"o.total = 0"`
			}
		}
	}
	_      gosql.GroupBy `sql:"p.meta_lang"`
	Having struct {
		MinPosts int `sql:"count(*) >="`
	}
	Window struct {
		ByViews struct {
			_ gosql.OrderBy `sql:"sum(p.meta_views) DESC"`
		} `sql:"w"`
	}
	_     gosql.OrderBy `sql:"sum(p.meta_views) DESC, p.meta_lang"`
	Limit int           `sql:"10"`
}
