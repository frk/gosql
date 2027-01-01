package where

// SelectPlaceholderTwiceQuery uses the same value twice, it's a single parameter.
type SelectPlaceholderTwiceQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Name string `sql:"u.email = $ OR u.name = $"`
		Role Role   `sql:"u.role"`
	}
}
