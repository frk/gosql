package where

type SelectEqualQuery struct {
	Ids   []int `rel:"posts.id"`
	Where struct {
		UserId int    `sql:"user_id"`
		Lang   string `sql:"meta_lang"`
	}
}
