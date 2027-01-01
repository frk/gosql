package where

type User struct {
	Id    int    `sql:"id"`
	Email string `sql:"email"`
}

type Role string
