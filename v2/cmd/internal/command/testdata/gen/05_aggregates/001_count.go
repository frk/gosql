package aggregates

type SelectCountQuery struct {
	Count int `rel:"users"`
}
