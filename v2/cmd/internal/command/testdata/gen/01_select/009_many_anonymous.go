package selects

type SelectManyAnonymousQuery struct {
	Users []struct {
		Id   int     `sql:"id"`
		Name *string `sql:"name"`
	} `rel:"users u"`
}
