package aggregates

import (
	"github.com/frk/gosql/v2"
)

// SelectOptionsQuery has all of the aggregates that are options. The
// users without posts have a row too, so most of the results can be NULL.
type SelectOptionsQuery struct {
	Users []struct {
		Id      int      `sql:"id"`
		Posts   int      `sql:"p.id;count"`
		Langs   int      `sql:"p.meta_lang;count,distinct" where:"p.meta_views > 0"`
		Views   int      `sql:"p.meta_views;sum,coalesce"`
		Score   int      `sql:"p.meta_views * 2;sum,coalesce(-1)" where:"p.meta_lang <> ''"`
		Average *float64 `sql:"p.meta_views::numeric;avg"`
		First   *int     `sql:"p.id;min"`
		Last    *int     `sql:"p.id;max"`
		AllRead bool     `sql:"p.meta_views > 0;bool_and,coalesce"`
		AnyRead *bool    `sql:"p.meta_views > 0;bool_or"`
		Titles  []string `sql:"p.title;array_agg,distinct,coalesce('{}')" where:"p.id IS NOT NULL"`
		Objects []Post   `sql:"p.*;jsonb_agg" where:"p.id IS NOT NULL"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
	}
	_ gosql.GroupBy `sql:"u.id"`
}
