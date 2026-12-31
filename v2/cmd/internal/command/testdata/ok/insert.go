package ok

import (
	"time"

	"github.com/frk/gosql/v2"
)

type Member struct {
	Id        int       `sql:"id;-w"`
	Email     string    `sql:"email"`
	Name      string    `sql:"name;nullempty,coalesce"`
	Label     string    `sql:"upper(email) AS label"`
	CreatedAt time.Time `sql:"created_at;-w"`
}

type InsertMemberQuery struct {
	Member *Member `rel:"users u"`
}

type InsertMemberReturnQuery struct {
	Member *Member      `rel:"users u"`
	_      gosql.Return `sql:"id, created_at, label"`
}

type InsertMemberReturnAllQuery struct {
	Member Member       `rel:"public.users"`
	_      gosql.Return `sql:"*"`
}

type InsertMemberResultQuery struct {
	Member *Member `rel:"users u"`
	Result *Member
}

type InsertEmailQuery struct {
	Email  string  `rel:"users.email"`
	Result *string `sql:"name"`
}

type InsertPostQuery struct {
	Post struct {
		UserId int    `sql:"user_id"`
		Title  string `sql:"title"`
		Meta   Meta   `sql:"meta_*"`
	} `rel:"posts"`
	Result int `sql:"id"`
}

// The fields of a nested pointer that is nil are NULL.
type InsertNestedQuery struct {
	User struct {
		Id      int    `sql:"id;-w"`
		Role    string `sql:"role;default"`
		Email   string `sql:"email"`
		Profile *struct {
			Name string `sql:"name;coalesce"`
		} `sql:"*"`
		CreatedAt time.Time `sql:"created_at"`
	} `rel:"users"`
	_ gosql.Return `sql:"id, role, name"`
}
