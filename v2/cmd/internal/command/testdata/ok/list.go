package ok

import (
	"time"

	"github.com/frk/gosql/v2"
)

type Ticket struct {
	Id    int    `sql:"id;-w"`
	Title string `sql:"title"`
	State string `sql:"state;default"`
}

// InsertTicketsQuery inserts tickets with the given ids and states.
type InsertTicketsQuery struct {
	Tickets []*Ticket    `rel:"tickets t;unnest"`
	_       gosql.Insert `sql:"*, id, state"`
}

type InsertTicketsValuesQuery struct {
	Tickets []Ticket     `rel:"tickets"`
	_       gosql.Insert `sql:"id, title"`
}

type InsertTicketQuery struct {
	Ticket *Ticket      `rel:"tickets t"`
	_      gosql.Insert `sql:"*, id"`
	Set    struct {
		_ gosql.Column `sql:"title = lower('ABC')"`
	}
	OnConflict struct {
		_ gosql.Conflict `sql:"id"`
		_ gosql.Update   `sql:"*, state"`
	}
	_ gosql.Return `sql:"state"`
}

type Account struct {
	Id        int       `sql:"id;-w"`
	Email     string    `sql:"email;-u"`
	Name      string    `sql:"name;nullempty"`
	Role      string    `sql:"role"`
	CreatedAt time.Time `sql:"created_at;-w"`
}

// InsertAccountsQuery inserts the accounts with the default role.
type InsertAccountsQuery struct {
	Accounts []*Account   `rel:"users u;unnest"`
	_        gosql.Insert `sql:"*, created_at"`
	Set      struct {
		_ gosql.Column `sql:"role = DEFAULT"`
	}
	_ gosql.Return `sql:"id, role"`
}

type InsertAccountFromQuery struct {
	Account *Account `rel:"users u"`
	Set     struct {
		_    gosql.Column `sql:"role = default"`
		Name string       `sql:"name = upper($)"`
	}
}

type UpdateAccountNameQuery struct {
	Account *Account     `rel:"users u"`
	_       gosql.Update `sql:"name"`
	Set     struct {
		_ gosql.Column `sql:"role = DEFAULT"`
	}
}

// UpdateAccountsQuery can use also the values of the columns it doesn't write.
type UpdateAccountsQuery struct {
	Accounts []*Account   `rel:"users u;unnest"`
	_        gosql.Update `sql:"name, email"`
	Where    struct {
		_ gosql.Column `sql:"u.role = new.role::role"`
	}
}

// UpdateAccountIdQuery writes the primary key.
type UpdateAccountIdQuery struct {
	Account *Account     `rel:"users u"`
	_       gosql.Key    `sql:"email"`
	_       gosql.Update `sql:"id, name"`
}
