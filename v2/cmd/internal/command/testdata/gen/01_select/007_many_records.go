package selects

type SelectManyRecordsQuery struct {
	Users []User `rel:"users u"`
}
