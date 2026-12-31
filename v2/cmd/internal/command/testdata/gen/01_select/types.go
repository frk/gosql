package selects

type User struct {
	Id    int    `sql:"id"`
	Email string `sql:"email"`
}

type Order struct {
	Id     int      `sql:"id"`
	UserId *int     `sql:"user_id"`
	Number string   `sql:"number"`
	Tags   []string `sql:"tags"`
	Total  float64  `sql:"total"`
}

type OrderIterator interface {
	NextOrder(*Order) error
}
