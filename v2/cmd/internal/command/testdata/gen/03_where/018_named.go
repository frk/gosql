package where

// PostWhere can be used in any query of posts with the alias "p".
type PostWhere struct {
	UserId   int `sql:"p.user_id"`
	MinViews int `sql:"p.meta_views >="`
}

type SelectNamedQuery struct {
	Ids   []int `rel:"posts.id p"`
	Where PostWhere
}
