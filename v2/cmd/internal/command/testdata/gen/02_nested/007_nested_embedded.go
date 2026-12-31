package nested

type SelectNestedEmbeddedQuery struct {
	Posts []struct {
		Post   `sql:"*"`
		UserId int `sql:"user_id"`
	} `rel:"posts p"`
}
