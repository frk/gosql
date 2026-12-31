package selects

import (
	"time"
)

type UserInfo struct {
	Id         int       `sql:"id"`
	Email      string    `sql:"email"`
	Name       string    `sql:"name;coalesce"`
	Role       string    `sql:"role::text"`
	Label      string    `sql:"coalesce(u.name, split_part(u.email, '@', 1))"`
	IsNew      bool      `sql:"u.created_at > now() - interval '7 days'"`
	CreatedAt  time.Time `sql:"created_at"`
	CreatedDay string    `sql:"to_char(u.created_at, 'YYYY-MM-DD')"`
}

type SelectExpressionsQuery struct {
	Users []*UserInfo `rel:"users u"`
}
