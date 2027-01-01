package aggregates

type SelectTotalQuery struct {
	Views int `rel:"posts.meta_views p;sum,coalesce"`
	Where struct {
		UserId int `sql:"p.user_id"`
	}
}
