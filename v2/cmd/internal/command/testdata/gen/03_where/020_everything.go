package where

import (
	"time"

	"github.com/frk/gosql/v2"
)

// SelectEverythingQuery searches the posts visible to a user: those of
// the user, and the popular ones of the others, but none of the spammers'.
type SelectEverythingQuery struct {
	Posts []*struct {
		Id     int    `sql:"id"`
		Title  string `sql:"title"`
		Author User   `sql:"u.*"`
	} `rel:"posts p"`
	Join struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	Where struct {
		Title   string   `sql:"p.title ILIKE '%' || $ || '%'"`
		Langs   []string `sql:"p.meta_lang = ANY"`
		Visible struct {
			ViewerId int `sql:"p.user_id"`
			Or       struct {
				MinViews int `sql:"p.meta_views >="`
				Created  struct {
					From time.Time
					To   time.Time
				} `sql:"u.created_at BETWEEN $ AND $"`
			}
		}
		NotExists struct {
			_     gosql.Relation `rel:"posts s"`
			Where struct {
				_        gosql.Column `sql:"s.user_id = p.user_id"`
				SpamWord string       `sql:"s.title ~*"`
			}
		}
		Buyers struct {
			_     []*int `rel:"orders.user_id o"`
			Where struct {
				MinTotal float64  `sql:"o.total >="`
				Tags     []string `sql:"o.tags @>"`
			}
		} `sql:"u.id IN"`
	}
	_ gosql.OrderBy `sql:"p.id DESC"`
	_ gosql.Limit   `sql:"20"`
}
