// Package sqldb has queries that use database/sql.
package sqldb

import (
	"errors"
	"time"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/filter"

	"github.com/jackc/pgx/v5/pgtype"
)

type Role string

type Address struct {
	Street string `json:"street"`
	City   string `json:"city"`
}

type User struct {
	Id        int       `json:"id" sql:"id;-w"`
	Email     string    `json:"email" sql:"email"`
	Role      Role      `json:"role" sql:"role;default"`
	CreatedAt time.Time `json:"createdAt" sql:"created_at;-w"`
}

type Order struct {
	Id      int      `json:"id" sql:"id;-w"`
	UserId  *int     `json:"userId" sql:"user_id"`
	Number  string   `json:"number" sql:"number"`
	Address *Address `json:"address" sql:"address"`
	Total   float64  `json:"total" sql:"total"`
}

type OrderErrors struct{}

var (
	ErrNoOrder     = errors.New("no order")
	ErrNumberTaken = errors.New("number taken")
	ErrNoNumber    = errors.New("no number")
)

func (OrderErrors) Errors() gosql.Errors {
	return gosql.Errors{
		NoRows:      ErrNoOrder,
		Constraints: map[string]error{"orders_number_key": ErrNumberTaken},
		NotNull:     map[string]error{"orders.number": ErrNoNumber},
	}
}

type FilterOrders struct {
	Order Order `rel:"orders o"`
	Extra struct {
		Tags []string `json:"tags" sql:"o.tags"`
	}
	filter.Params
}

type SelectOrdersQuery struct {
	Orders []*struct {
		Order `sql:"o.*"`
		Tags  []string `sql:"o.tags"`
		Roles []Role   `sql:"o.roles"`
		User  *User    `sql:"u.*"`
	} `rel:"orders o"`
	Join struct {
		_ gosql.LeftJoin `sql:"users u ON u.id = o.user_id"`
	}
	Where struct {
		Tags  []string `sql:"o.tags &&"`
		Roles []Role   `sql:"o.roles IS NULL OR o.roles <@ $"`
	}
	_      gosql.OrderBy `sql:"o.id"`
	Filter FilterOrders
	Total  int
}

type SelectOrderQuery struct {
	Order struct {
		Order `sql:"o.*"`
		User  *User `sql:"u.*"`
	} `rel:"orders o"`
	Join struct {
		_ gosql.LeftJoin `sql:"users u ON u.id = o.user_id"`
	}
	Where struct {
		Number string `sql:"o.number"`
	}
	OrderErrors
}

// SelectValuesQuery has the types that the drivers return in different ways.
type SelectValuesQuery struct {
	Values struct {
		Uuid     [16]byte      `sql:"uuid"`
		Matrix   [][]int       `sql:"matrix"`
		Interval time.Duration `sql:"span"`
		Time     pgtype.Time   `sql:"time"`
		Text     string        `sql:"timetz"`
		Times    []time.Time   `sql:"times"`
		Bytes    []byte        `sql:"bytes"`
		Day      time.Time     `sql:"day"`
		Count    int           `sql:"count"`
		Any      any           `sql:"any"`
	} `raw:"SELECT $1::uuid uuid, $2::int[] matrix, $3::interval span, $4::time \"time\", '10:20:30+02'::timetz timetz, $5::timestamptz[] times, $6::bytea bytes, $7::date AS day, $8::numeric count, 'x' \"any\""`
	Args struct {
		Uuid     [16]byte      `sql:"$1"`
		Matrix   [][]int       `sql:"$2"`
		Interval time.Duration `sql:"$3"`
		Time     pgtype.Time   `sql:"$4"`
		Times    []time.Time   `sql:"$5"`
		Bytes    []byte        `sql:"$6"`
		Day      time.Time     `sql:"$7"`
		Count    int           `sql:"$8"`
	}
}

type InsertOrderQuery struct {
	Order *struct {
		Order `sql:"*"`
		Tags  []string `sql:"tags"`
	} `rel:"orders"`
	_ gosql.Return `sql:"id, address, tags"`
	OrderErrors
}

type InsertOrdersQuery struct {
	Orders []*Order     `rel:"orders;unnest"`
	_      gosql.Return `sql:"id"`
	OrderErrors
}

type InsertRowsQuery struct {
	Users []*User      `rel:"users"`
	_     gosql.Return `sql:"id, role"`
}

type InsertRolesQuery struct {
	Users []*struct {
		Email string `sql:"email"`
		Role  Role   `sql:"role;nullempty"`
	} `rel:"users;unnest"`
	RowsAffected int
}

type UpdateOrdersQuery struct {
	Orders []*Order     `rel:"orders o"`
	_      gosql.Return `sql:"*"`
}

type DeleteOrdersQuery struct {
	_     gosql.Relation `rel:"orders"`
	Where struct {
		Ids []int `sql:"id = ANY($)"`
	}
	RowsAffected int
}

type CallMovePostsQuery struct {
	Result struct {
		LastId *int `sql:"_last_id"`
		Moved  int  `sql:"_moved"`
	} `rel:"move_posts()"`
	Args struct {
		From   int `sql:"_from"`
		To     int `sql:"_to"`
		LastId int `sql:"_last_id"`
	}
}

type SelectIterQuery struct {
	Iter func([]string) error `rel:"orders.tags"`
}
