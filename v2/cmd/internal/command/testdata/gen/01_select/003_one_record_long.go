package selects

type SelectOneRecordLongQuery struct {
	Order Order `rel:"orders o"`
	Where struct {
		Number string `sql:"o.number"`
	}
}
