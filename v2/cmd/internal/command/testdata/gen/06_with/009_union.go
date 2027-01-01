package with

type SelectUnionQuery struct {
	Names []string `rel:"users.email u"`
	Union struct {
		_ []string `rel:"posts.title p"`
	}
}
