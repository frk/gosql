package where

// SelectPointersQuery has values that can be NULL. The
// second condition is only used if there's a value.
type SelectPointersQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Name *string `sql:"u.name IS NOT DISTINCT FROM"`
		Role *Role   `sql:"$::role IS NULL OR u.role = $"`
	}
}
