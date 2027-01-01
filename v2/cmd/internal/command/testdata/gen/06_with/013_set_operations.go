package with

// SelectSetOperationsQuery has several of them, in
// the order of the fields. The number is for those of the same kind.
type SelectSetOperationsQuery struct {
	Names        []string `rel:"users.email"`
	IntersectAll struct {
		_ []string `rel:"users.email"`
	}
	UnionAll struct {
		_ []string `rel:"posts.title"`
	}
	UnionAll2 struct {
		_ []string `rel:"tickets.title"`
	}
	ExceptAll struct {
		_ []string `rel:"orders.number"`
	}
}
