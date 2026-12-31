package selects

type ManyLabel struct {
	Id    int    `sql:"id"`
	Email string `sql:"email"`
	Label string
}

func (l *ManyLabel) AfterScan() {
	l.Label = "<" + l.Email + ">"
}

type SelectAfterScanManyQuery struct {
	Users []*ManyLabel `rel:"users u"`
}
