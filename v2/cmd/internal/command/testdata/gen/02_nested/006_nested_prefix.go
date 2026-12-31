package nested

type SelectNestedPrefixQuery struct {
	Posts []struct {
		Id   int  `sql:"id"`
		Meta Meta `sql:"meta_*"`
	} `rel:"posts p"`
}
