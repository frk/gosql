package selects

type SelectBackquoteQuery struct {
	Ids   []int `rel:"users.id"`
	Where struct {
		Name string "sql:\"replace(name, '`', '') = $\""
	}
}
