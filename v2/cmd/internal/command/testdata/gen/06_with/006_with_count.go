package with

type SelectWithCountQuery struct {
	With struct {
		Popular SelectPopularQuery `sql:"popular"`
	}
	Count int `rel:"popular"`
}
