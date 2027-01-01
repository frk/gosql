package with

import (
	"github.com/frk/gosql/v2"
)

// SelectUnionRecordsQuery has records with values in each of the queries.
type SelectUnionRecordsQuery struct {
	Items []struct {
		Kind string `sql:"'user' AS kind"`
		Id   int    `sql:"u.id"`
		Name string `sql:"u.email AS name"`
	} `rel:"users u"`
	Where struct {
		Role string `sql:"u.role::text"`
	}
	UnionAll struct {
		_ []struct {
			Kind string `sql:"'post'"`
			Id   int    `sql:"p.id"`
			Name string `sql:"p.title"`
		} `rel:"posts p"`
		Where struct {
			UserId int `sql:"p.user_id"`
		}
	}
	_     gosql.OrderBy `sql:"kind, id"`
	Limit int           `sql:"20"`
}
