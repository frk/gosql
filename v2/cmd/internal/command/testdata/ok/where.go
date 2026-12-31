package ok

import (
	"time"

	"github.com/frk/gosql/v2"
)

type SelectWhereColumnQuery struct {
	Ids   []int `rel:"users.id"`
	Where struct {
		_ gosql.Column `sql:"name IS NULL"`
		_ gosql.Column `sql:"id = 1 OR id = 2"`
	}
}

type SelectWhereNestedQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		MinId int `sql:"u.id >="`
		And   struct {
			Email string `sql:"u.email"`
			Or    struct {
				Name string       `sql:"u.name"`
				_    gosql.Column `sql:"u.role = 'member'"`
			}
			Admin struct {
				_ gosql.Column `sql:"u.role = 'admin'"`
			} `bool:"or"`
		}
	}
}

type SelectWhereOrQuery struct {
	Ids   []int `rel:"users.id"`
	Where struct {
		Email string `sql:"email"`
		Name  string `sql:"name" bool:"or"`
	}
}

type SelectWhereBetweenQuery struct {
	Ids   []int `rel:"users.id"`
	Where struct {
		CreatedAt struct {
			From time.Time
			To   time.Time
		} `sql:"created_at BETWEEN $ AND $"`
		MaxId int `sql:"id <="`
	}
}
