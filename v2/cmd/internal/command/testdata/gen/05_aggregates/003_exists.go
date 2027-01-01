package aggregates

type SelectExistsQuery struct {
	Exists bool `rel:"users u"`
	Where  struct {
		Email string `sql:"lower(u.email) = lower($)"`
	}
}
