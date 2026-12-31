package selects

type SelectOnePointerLongQuery struct {
	Order *Order `rel:"orders o"`
	Where struct {
		Number string `sql:"o.number"`
	}
}
