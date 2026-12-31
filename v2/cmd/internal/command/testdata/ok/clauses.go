package ok

import (
	"github.com/frk/gosql/v2"
)

type SelectGroupByQuery struct {
	Counts []struct {
		Email string `sql:"u.email"`
		Posts int    `sql:"count(p.id)"`
		Ones  int    `sql:"count(p.id) FILTER (WHERE p.title = 'One')"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
	}
	_      gosql.GroupBy `sql:"u.id"`
	Having struct {
		MinPosts int `sql:"count(p.id) >="`
	}
	_ gosql.OrderBy `sql:"u.id"`
}

type SelectWindowQuery struct {
	Posts []struct {
		Id   int `sql:"id"`
		Rank int `sql:"rank() OVER latest"`
		Sum  int `sql:"sum(p.id) OVER pair"`
	} `rel:"posts p"`
	Window struct {
		Latest struct {
			_ gosql.PartitionBy `sql:"p.user_id"`
			_ gosql.OrderBy     `sql:"p.id DESC"`
		} `sql:"latest"`
		Pair struct {
			_ gosql.OrderBy `sql:"p.id"`
			_ gosql.Frame   `sql:"ROWS 1 PRECEDING"`
		} `sql:"pair"`
	}
	_ gosql.OrderBy `sql:"p.id"`
}

type SelectDistinctQuery struct {
	UserIds []int `rel:"posts.user_id"`
	_       gosql.Distinct
}

type SelectDistinctOnQuery struct {
	Posts []Post           `rel:"posts p"`
	_     gosql.DistinctOn `sql:"p.user_id"`
	_     gosql.OrderBy    `sql:"p.user_id, p.id DESC"`
}

type SelectForQuery struct {
	Id    int             `rel:"posts.id p"`
	_     gosql.Limit     `sql:"1"`
	_     gosql.ForUpdate `sql:"p;skip locked"`
	Where struct {
		Title string `sql:"p.title"`
	}
}

type SelectExistsHavingQuery struct {
	Exists bool          `rel:"posts"`
	_      gosql.GroupBy `sql:"user_id"`
	Having struct {
		MinPosts int `sql:"count(*) >="`
	}
}
