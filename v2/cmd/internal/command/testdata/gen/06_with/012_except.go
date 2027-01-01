package with

type SelectExceptQuery struct {
	UserIds []int `rel:"users.id"`
	Except  struct {
		_     []int `rel:"posts.user_id p"`
		Where struct {
			MinViews int `sql:"p.meta_views >="`
		}
	}
}
