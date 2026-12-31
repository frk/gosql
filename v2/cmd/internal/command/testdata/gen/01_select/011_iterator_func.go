package selects

import (
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/ok/model"
)

type SelectIteratorFuncQuery struct {
	Accounts func(model.Account) error `rel:"users u"`
}
