package where

import (
	"time"
)

type SelectManyValuesQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		CreatedAt struct {
			From time.Time
			To   time.Time
		} `sql:"u.created_at BETWEEN $ AND $"`
		After struct {
			CreatedAt time.Time
			Id        int
		} `sql:"(u.created_at, u.id) > ($, $)"`
	}
}
