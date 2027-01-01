package aggregates

// SelectTotalQuery has a single value, which still needs a struct.
type SelectTotalQuery struct {
	Total struct {
		Views int `sql:"sum(p.meta_views);coalesce"`
	} `rel:"posts p"`
	Where struct {
		UserId int `sql:"p.user_id"`
	}
}
