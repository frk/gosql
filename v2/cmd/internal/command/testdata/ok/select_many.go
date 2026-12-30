package ok

import (
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/ok/model"
)

type SelectUsersQuery struct {
	Users []*User `rel:"users u"`
}

type SelectUsersByIdQuery struct {
	Users []struct {
		Id   int     `sql:"id"`
		Name *string `sql:"name"`
	} `rel:"users u"`
	Where struct {
		Id int `sql:"u.id >="`
	}
}

type SelectAccountsQuery struct {
	Accounts []model.Account `rel:"users"`
}

type SelectAccountIteratorQuery struct {
	Iter model.AccountIterator `rel:"users"`
}

type SelectAccountFuncQuery struct {
	Func func(model.Account) error `rel:"users"`
}

type SelectUserIdsQuery struct {
	Ids []int `rel:"users.id"`
}

type SelectUserNamesQuery struct {
	Names []*string `rel:"users.name"`
}

type SelectUserEmailFuncQuery struct {
	Func func(string) error `rel:"users.email"`
}
