package ok

import (
	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/ok/model"
)

type Post struct {
	Id    int    `sql:"id"`
	Title string `sql:"title"`
	Meta  *Meta  `sql:"meta_*"`
}

type Meta struct {
	Lang  string `sql:"lang"`
	Views int    `sql:"views"`
}

type SelectJoinsQuery struct {
	Ids  []int `rel:"users.id u"`
	Join struct {
		_ gosql.InnerJoin `sql:"posts p1 ON p1.user_id = u.id"`
		_ gosql.LeftJoin  `sql:"posts p2 ON p2.id = p1.id"`
		_ gosql.CrossJoin `sql:"generate_series(1, 2)"`
	}
	Where struct {
		Title string `sql:"p2.title"`
	}
}

type SelectOuterJoinQuery struct {
	Rows []struct {
		Email string  `sql:"email"`
		Title *string `sql:"p.title"`
		Lang  string  `sql:"p.meta_lang;coalesce"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"LATERAL (SELECT * FROM posts WHERE user_id = u.id) AS p ON true"`
	}
	_ gosql.OrderBy `sql:"u.id, p.id"`
}

type SelectNestedQuery struct {
	Posts []*struct {
		Post `sql:"*"`
		User *model.Account `sql:"u.*"`
	} `rel:"posts p"`
	Join struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	_ gosql.OrderBy `sql:"p.id"`
}

type SelectNestedOneQuery struct {
	Post  Post `rel:"posts"`
	Where struct {
		Id int `sql:"id"`
	}
}

type SelectOptionalQuery struct {
	Users []*struct {
		Email string `sql:"email"`
		Post  *struct {
			Post    `sql:"p.*"`
			Summary string         `sql:"lower(p.title);coalesce"`
			Author  *model.Account `sql:"a.*"`
		} `sql:"p.*"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id AND p.id = 1"`
		_ gosql.LeftJoin `sql:"users a ON a.id = p.user_id"`
	}
	_ gosql.OrderBy `sql:"u.id DESC"`
}

type SelectOptionalOneQuery struct {
	Row struct {
		Email string `sql:"email"`
		Post  *Post  `sql:"p.*"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id AND p.id = 1"`
	}
	Where struct {
		Id int `sql:"u.id"`
	}
}
