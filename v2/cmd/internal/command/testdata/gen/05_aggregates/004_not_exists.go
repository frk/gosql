package aggregates

type SelectNotExistsQuery struct {
	NotExists bool `rel:"users u"`
	Where     struct {
		Email string `sql:"lower(u.email) = lower($)"`
	}
}
