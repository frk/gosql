package custom

import (
	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/custom/app"
	"github.com/frk/gosql/v2/filter"
)

type Ticket struct {
	Id    int `db:"number" sql:"id"`
	Title struct {
		Text   string `sql:"title"`
		Length *int   `db:"length" sql:"title_length"`
	} `sql:"*"`
	State app.State `db:"state" sql:"state"`
}

type FilterTickets struct {
	Ticket Ticket `rel:"tickets t"`
	filter.Params
}

type SelectTicketsQuery struct {
	Tickets []*Ticket `rel:"tickets t"`
	Filter  FilterTickets
}

// SelectNextTicketQuery has a lock deep inside of it.
type SelectNextTicketQuery struct {
	With struct {
		Next struct {
			Id    int `rel:"tickets.id t"`
			Where struct {
				State app.State `sql:"t.state"`
			}
			Limit int             `sql:"1"`
			_     gosql.ForUpdate `sql:"t;skip locked"`
		} `sql:"next"`
	}
	Id int `rel:"next.id"`
}

type SelectRandomQuery struct {
	Value float64 `rel:"random()"`
}

type SelectUserStatsQuery struct {
	Stats struct {
		Posts *int `sql:"num_posts"`
	} `rel:"user_stats()"`
	Args struct {
		UserId int `sql:"_user_id"`
	}
}

type SelectRawDeletedQuery struct {
	Ids  []int `raw:"WITH d AS (DELETE FROM tickets WHERE id = $1 RETURNING id) SELECT id FROM d"`
	Args struct {
		Id int
	}
}

type SelectRawValuesQuery struct {
	Ids []int `raw:"VALUES (1), (2)"`
}

type SelectRawSettingQuery struct {
	Value string `raw:"SHOW timezone"`
}

// SelectNextIdQuery has a function inside of an
// expression, so the user has to say that it writes.
type SelectNextIdQuery struct {
	Id int `raw:"SELECT nextval('users_id_seq')"`
}

func (*SelectNextIdQuery) IsWrite() bool { return true }
func (*SelectNextIdQuery) IsRead() bool  { return false }

// SelectByHandQuery has its own Exec.
type SelectByHandQuery struct {
	Id int `rel:"nothing.id"`
}

func (*SelectByHandQuery) Exec() {}

// SelectOptions is not a query.
type SelectOptions struct {
	Limit int
}
