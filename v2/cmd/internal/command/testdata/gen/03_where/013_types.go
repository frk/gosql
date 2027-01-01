package where

import (
	"time"
)

type Address struct {
	City string `json:"city"`
}

// SelectTypesQuery has values of types that aren't just a number or a string.
type SelectTypesQuery struct {
	Ids   []int `rel:"orders.id o"`
	Where struct {
		Address  *Address      `sql:"o.address @>"`
		Tags     []string      `sql:"o.tags &&"`
		MinTotal float64       `sql:"o.total >="`
		MaxAge   time.Duration `sql:"now() - $::interval < (SELECT max(created_at) FROM users)"`
	}
}
