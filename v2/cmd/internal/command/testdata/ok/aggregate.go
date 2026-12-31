package ok

import (
	"github.com/frk/gosql/v2"
)

type SelectCountQuery struct {
	Count int `rel:"public.users"`
}

type SelectCountJoinQuery struct {
	Count int64 `rel:"users u"`
	Join  struct {
		_ gosql.InnerJoin `sql:"posts p ON p.user_id = u.id"`
	}
	Where struct {
		Id int `sql:"u.id"`
	}
}

type SelectExistsQuery struct {
	Exists bool `rel:"users u"`
	Where  struct {
		Email string `sql:"lower(u.email) = lower($)"`
	}
}

type SelectNotExistsQuery struct {
	NotExists bool `rel:"users"`
	Where     struct {
		Email string `sql:"email"`
	}
}
