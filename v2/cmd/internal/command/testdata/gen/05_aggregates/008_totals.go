package aggregates

// SelectTotalsQuery has a single row. Without any
// posts all of the functions, except for count, return NULL.
type SelectTotalsQuery struct {
	Totals struct {
		Posts   int      `sql:"count(*)"`
		Writers int      `sql:"count(DISTINCT p.user_id)"`
		Views   int      `sql:"sum(p.meta_views);coalesce"`
		Average *float64 `sql:"avg(p.meta_views)"`
		LastId  *int     `sql:"max(p.id)"`
	} `rel:"posts p"`
}
