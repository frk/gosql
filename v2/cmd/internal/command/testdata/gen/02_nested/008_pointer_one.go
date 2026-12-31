package nested

type SelectPointerOneQuery struct {
	Post struct {
		Id   int   `sql:"id"`
		Meta *Meta `sql:"meta_*"`
	} `rel:"posts p"`
	Where struct {
		Id int `sql:"p.id"`
	}
}
