package ok

import (
	"errors"

	"github.com/frk/gosql/v2"
)

var (
	ErrNoUser      = errors.New("there's no such user")
	ErrEmailTaken  = errors.New("the email is already used")
	ErrNoEmail     = errors.New("the email is missing")
	ErrUnknownRole = errors.New("there's no such role")
)

const usersEmailKey = "users_email_key"

// UserErrors maps the errors of the queries for users.
type UserErrors struct{}

func (UserErrors) Errors() gosql.Errors {
	return gosql.Errors{
		NoRows: ErrNoUser,
		Constraints: map[string]error{
			usersEmailKey: ErrEmailTaken,
		},
		NotNull: map[string]error{
			"users.email": ErrNoEmail,
		},
		Other: func(info *gosql.ErrorInfo) error {
			if info.Code == "22P02" {
				return ErrUnknownRole
			}
			return nil
		},
	}
}

type InsertUserMappedQuery struct {
	User struct {
		Id    int    `sql:"id;-w"`
		Email string `sql:"email;nullempty"`
		Role  string `sql:"role"`
	} `rel:"users u"`
	_ gosql.Return `sql:"id"`
	UserErrors
}

type SelectUserMappedQuery struct {
	Email string `rel:"users.email u"`
	Where struct {
		Id int `sql:"u.id"`
	}
	Errs UserErrors
}

// SelectEmailsMappedQuery has an iterator, its errors are not those of the query.
type SelectEmailsMappedQuery struct {
	Each func(string) error `rel:"users.email"`
	UserErrors
}

type CallMovePostsMappedQuery struct {
	Result struct {
		LastId int `sql:"_last_id"`
		Moved  int `sql:"_moved"`
	} `rel:"move_posts()"`
	Args struct {
		From   int `sql:"_from"`
		To     int `sql:"_to"`
		LastId int `sql:"_last_id"`
	}
	UserErrors
}
