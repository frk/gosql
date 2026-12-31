package selects

import (
	"time"
)

type SelectManyArgumentsQuery struct {
	Users []*User `rel:"users u"`
	Where struct {
		Emails        []string  `sql:"u.email = ANY($)"`
		CreatedAfter  time.Time `sql:"u.created_at >"`
		CreatedBefore time.Time `sql:"u.created_at <"`
		NameOrEmail   string    `sql:"u.name = $ OR u.email = $"`
	}
}
