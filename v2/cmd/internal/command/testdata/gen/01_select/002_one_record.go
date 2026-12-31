package selects

type SelectOneRecordQuery struct {
	User  User `rel:"users u"`
	Where struct {
		Id int `sql:"u.id"`
	}
}
