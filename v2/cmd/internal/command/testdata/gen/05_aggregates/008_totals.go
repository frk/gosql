package aggregates

// SelectTotalsQuery has a single row. Without any
// posts all of the functions, except for count, return NULL.
type SelectTotalsQuery struct {
	Totals struct {
		Posts   int      `sql:"*;count"`
		Writers int      `sql:"user_id;count,distinct"`
		Views   int      `sql:"meta_views;sum,coalesce"`
		Average *float64 `sql:"meta_views;avg"`
		LastId  *int     `sql:"id;max"`
	} `rel:"posts p"`
}
