package with

type User struct {
	Id    int     `sql:"id"`
	Email string  `sql:"email"`
	Name  *string `sql:"name"`
}

type Post struct {
	Id    int    `sql:"id"`
	Title string `sql:"title"`
}

// SelectPopularQuery can be executed, and used in the With of other queries.
type SelectPopularQuery struct {
	Posts []struct {
		Id     int    `sql:"id"`
		UserId int    `sql:"user_id"`
		Title  string `sql:"title"`
	} `rel:"posts p"`
	Where struct {
		MinViews int `sql:"p.meta_views >="`
	}
}
