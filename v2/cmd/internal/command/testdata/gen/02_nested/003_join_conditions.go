package nested

import (
	"github.com/frk/gosql/v2"
)

type SelectJoinConditionsQuery struct {
	Rows []struct {
		Email string  `sql:"email"`
		Title *string `sql:"p.title"`
	} `rel:"users u"`
	Join struct {
		Posts struct {
			_  gosql.LeftJoin `sql:"posts p"`
			On struct {
				_        gosql.Column `sql:"p.user_id = u.id"`
				Lang     string       `sql:"p.meta_lang"`
				MinViews int          `sql:"p.meta_views >="`
			}
		}
	}
}
