package nested

type User struct {
	Id    int    `sql:"id"`
	Email string `sql:"email"`
}

type Meta struct {
	Lang  string `sql:"lang"`
	Views int    `sql:"views"`
}

type Post struct {
	Id    int    `sql:"id"`
	Title string `sql:"title"`
}

// PostView is a post with its author, if there is one.
type PostView struct {
	Id     int    `sql:"id"`
	Title  string `sql:"title"`
	Author *User  `sql:"u.*"`
}

type PostIterator interface {
	NextPost(*PostView) error
}
