package model

type Account struct {
	Id    int    `sql:"id"`
	Email string `sql:"email"`
}

type AccountIterator interface {
	NextAccount(*Account) error
}
