package ok

import (
	"time"
)

type Role string

type User struct {
	Id        int       `sql:"id;-w"`
	Email     string    `sql:"email"`
	Name      string    `sql:"name;nullempty,coalesce"`
	Role      Role      `sql:"role"`
	Label     string    `sql:"coalesce(u.name, u.email)"`
	CreatedAt time.Time `sql:"created_at;-w"`
	Secret    string    `sql:"secret;-r"`
	Ignored   string
}

type SelectUserQuery struct {
	User  *User `rel:"users u"`
	Where struct {
		Id int `sql:"u.id"`
	}
}

type SelectUserByConditionsQuery struct {
	User struct {
		Id   int     `sql:"id"`
		Name *string `sql:"name"`
	} `rel:"public.users AS u"`
	Where struct {
		CreatedAfter time.Time     `sql:"u.created_at >"`
		MaxAge       time.Duration `sql:"u.created_at > now() - $::interval"`
		Email        string        `sql:"lower(u.email) = lower($)"`
		NameOrEmail  string        `sql:"u.name = $ OR u.email = $"`
		Ids          []int         `sql:"u.id = ANY($)"`
	}
}

type SelectUserIdQuery struct {
	Id    int `rel:"users.id"`
	Where struct {
		Email string `sql:"email"`
	}
}

type SelectUserNameQuery struct {
	Name  *string `rel:"public.users.name u"`
	Where struct {
		Id int `sql:"u.id"`
	}
}

type SelectUserCreatedAtQuery struct {
	CreatedAt time.Time `rel:"users.created_at"`
	Where     struct {
		Id int `sql:"id"`
	}
}

// gosql:ignore
type SelectNothing struct {
	Foo string
}
