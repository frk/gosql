package where

type SelectPlaceholderQuery struct {
	Ids   []int `rel:"orders.id o"`
	Where struct {
		Number string `sql:"lower(o.number) = lower($)"`
		Tag    string `sql:"$ = ANY(o.tags)"`
		Prefix string `sql:"o.number LIKE $ || '-%'"`
	}
}
