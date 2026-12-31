package selects

type SelectIteratorFuncColumnQuery struct {
	Emails func(string) error `rel:"users.email"`
}
