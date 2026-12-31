package selects

type SelectOneColumnQuery struct {
	Email string `rel:"users.email"`
	Where struct {
		Id int `sql:"id"`
	}
}
