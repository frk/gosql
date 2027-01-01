package with

// SelectWithNamedQuery uses a query that's declared elsewhere.
type SelectWithNamedQuery struct {
	With struct {
		Popular SelectPopularQuery `sql:"popular"`
	}
	Posts []Post `rel:"popular p"`
	Where struct {
		UserId int `sql:"p.user_id"`
	}
}
