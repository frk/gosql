package selects

type SelectManyColumnsQuery struct {
	Emails []string `rel:"users.email"`
}
