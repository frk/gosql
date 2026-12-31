package ok

import (
	"strings"

	"github.com/frk/gosql/v2"
)

// ScanMeta is nested, by value, in ScanPost.
type ScanMeta struct {
	Lang  string `sql:"lang"`
	Views int    `sql:"views"`
	Label string
}

func (m *ScanMeta) AfterScan() { m.Label += strings.ToUpper(m.Lang) }

// ScanAuthor is missing if there's no row for it.
type ScanAuthor struct {
	Id    int    `sql:"id;-w"`
	Email string `sql:"email"`
	Name  string `sql:"name;coalesce"`
	Label string
}

func (a *ScanAuthor) AfterScan() { a.Label += a.Name + " <" + a.Email + ">" }

type ScanPost struct {
	Id     int      `sql:"id;-w"`
	UserId int      `sql:"user_id"`
	Title  string   `sql:"title"`
	Meta   ScanMeta `sql:"meta_*"`
	Label  string
}

func (p *ScanPost) AfterScan() { p.Label += p.Title + " " + p.Meta.Label }

// ScanPostView has the method of the embedded record, and one of its own.
type ScanPostView struct {
	ScanPost `sql:"p.*"`
	Author   *ScanAuthor `sql:"u.*"`
	Label    string
}

func (v *ScanPostView) AfterScan() {
	v.Label += v.ScanPost.Label
	if v.Author != nil {
		v.Label += " by " + v.Author.Label
	}
}

// ScanPromoted has only the method of the embedded record.
type ScanPromoted struct {
	ScanPost `sql:"*"`
}

type SelectScanViewsQuery struct {
	Posts []*ScanPostView `rel:"posts p"`
	Join  struct {
		_ gosql.LeftJoin `sql:"users u ON u.id = p.user_id AND u.id = 1"`
	}
	_ gosql.OrderBy `sql:"p.id"`
}

type SelectScanViewQuery struct {
	Post *ScanPostView `rel:"posts p"`
	Join struct {
		_ gosql.LeftJoin `sql:"users u ON u.id = p.user_id"`
	}
	Where struct {
		Id int `sql:"p.id"`
	}
}

type SelectScanPromotedQuery struct {
	Post  ScanPromoted `rel:"posts"`
	Where struct {
		Id int `sql:"id"`
	}
}

type SelectScanAuthorQuery struct {
	Author ScanAuthor `rel:"users"`
	Where  struct {
		Id int `sql:"id"`
	}
}

type SelectScanIterQuery struct {
	Each func(*ScanPost) error `rel:"posts"`
	_    gosql.OrderBy         `sql:"id"`
}

type InsertScanPostQuery struct {
	Post *ScanPost    `rel:"posts"`
	_    gosql.Return `sql:"id"`
}

type InsertScanPostsQuery struct {
	Posts []ScanPost   `rel:"posts"`
	_     gosql.Return `sql:"id, meta_lang"`
}

type UpdateScanPostsQuery struct {
	Posts []*ScanPost  `rel:"posts p"`
	_     gosql.Return `sql:"*"`
}

type DeleteScanPostsQuery struct {
	_     gosql.Relation `rel:"posts"`
	Where struct {
		UserId int `sql:"user_id"`
	}
	Result []ScanPost
}

// InsertScanUnreadQuery reads nothing into the record.
type InsertScanUnreadQuery struct {
	Post *ScanPost `rel:"posts"`
}

type SelectScanRawQuery struct {
	Metas []*ScanMeta `raw:"SELECT meta_lang AS lang, meta_views AS views FROM posts"`
}
