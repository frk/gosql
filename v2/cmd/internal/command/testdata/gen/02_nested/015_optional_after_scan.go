package nested

import (
	"github.com/frk/gosql/v2"
)

type LabeledUser struct {
	Id    int    `sql:"id"`
	Email string `sql:"email"`
	Label string
}

func (u *LabeledUser) AfterScan() {
	u.Label = "<" + u.Email + ">"
}

type LabeledPost struct {
	Title  string       `sql:"title"`
	Author *LabeledUser `sql:"u.*"`
	Label  string
}

func (p *LabeledPost) AfterScan() {
	p.Label = p.Title
	if p.Author != nil {
		p.Label += " by " + p.Author.Label
	}
}

type SelectOptionalAfterScanQuery struct {
	Posts []*LabeledPost `rel:"posts p"`
	Join  struct {
		_ gosql.LeftJoin `sql:"users u ON u.id = p.user_id"`
	}
}
