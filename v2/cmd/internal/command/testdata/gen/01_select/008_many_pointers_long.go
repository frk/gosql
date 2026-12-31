package selects

type SelectManyPointersLongQuery struct {
	Orders []*Order `rel:"orders o"`
	Where  struct {
		UserId int `sql:"o.user_id"`
	}
}
