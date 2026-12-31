// Package custom has queries whose errors are
// constructed by the function apperr.New.
package custom

import (
	"errors"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/filter"
)

var ErrNoAuthor = errors.New("there's no such author")

type PostErrors struct{}

func (PostErrors) Errors() gosql.Errors {
	return gosql.Errors{
		Constraints: map[string]error{
			"posts_user_id_fkey": ErrNoAuthor,
		},
	}
}

type Post struct {
	Id     int    `json:"id" sql:"id;-w"`
	UserId int    `json:"userId" sql:"user_id"`
	Title  string `json:"title" sql:"title"`
}

type InsertPostsQuery struct {
	Posts []*Post      `rel:"posts p"`
	_     gosql.Return `sql:"id"`
	PostErrors
}

// DeletePostQuery has no errors of its own, and the constructor returns nil.
type DeletePostQuery struct {
	Post *Post        `rel:"posts"`
	_    gosql.Return `sql:"title"`
}

type FilterPosts struct {
	Post *Post `rel:"posts p"`
	filter.Params
}

type SelectPostsQuery struct {
	Posts  []*Post `rel:"posts p"`
	Filter FilterPosts
	Total  int
}
