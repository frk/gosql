package with

// SelectWithConditionQuery uses the query in With only in a condition.
type SelectWithConditionQuery struct {
	With struct {
		Popular SelectPopularQuery `sql:"popular"`
	}
	Users []User `rel:"users u"`
	Where struct {
		Writers struct {
			_ []int `rel:"popular.user_id"`
		} `sql:"u.id IN"`
	}
}
