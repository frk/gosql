package with

type SelectIntersectQuery struct {
	UserIds   []int `rel:"users.id"`
	Intersect struct {
		_ []int `rel:"posts.user_id"`
	}
}
