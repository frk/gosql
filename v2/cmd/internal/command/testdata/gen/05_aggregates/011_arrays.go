package aggregates

import (
	"github.com/frk/gosql/v2"
)

// SelectArraysQuery collects the posts of each user.
type SelectArraysQuery struct {
	Users []struct {
		UserId int      `sql:"user_id"`
		Titles []string `sql:"array_agg(p.title ORDER BY p.id DESC)"`
		Langs  *string  `sql:"string_agg(DISTINCT p.meta_lang, ', ')"`
		Posts  []Post   `sql:"jsonb_agg(jsonb_build_object('id', p.id, 'title', p.title))"`
	} `rel:"posts p"`
	_ gosql.GroupBy `sql:"p.user_id"`
}
