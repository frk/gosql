// Package app has the types that the queries in the package custom share.
package app

import (
	"context"
	"errors"

	"github.com/frk/gosql/v2/pgxdb"

	"github.com/jackc/pgx/v5"
)

// Querier is the type of the connection.
type Querier interface {
	pgxdb.Conn
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Query is implemented by all of the queries.
type Query interface {
	Exec(ctx context.Context, c Querier) error
	IsWrite() bool
	IsRead() bool
}

type State string

const (
	OPEN   State = "open"
	CLOSED State = "closed"
)

var ErrState = errors.New("unknown state")

func ParseState(s string) (State, error) {
	switch state := State(s); state {
	case OPEN, CLOSED:
		return state, nil
	}
	return "", ErrState
}
