package selects

type OneLabel struct {
	Id    int    `sql:"id"`
	Email string `sql:"email"`
	Label string
}

func (l *OneLabel) AfterScan() {
	l.Label = "<" + l.Email + ">"
}

type SelectAfterScanOneQuery struct {
	User  OneLabel `rel:"users u"`
	Where struct {
		Id int `sql:"u.id"`
	}
}
