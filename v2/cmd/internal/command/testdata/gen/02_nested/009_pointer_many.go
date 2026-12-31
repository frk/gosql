package nested

type PostMeta struct {
	Id   int   `sql:"id"`
	Meta *Meta `sql:"meta_*"`
}

type SelectPointerManyQuery struct {
	Posts []*PostMeta `rel:"posts p"`
}
