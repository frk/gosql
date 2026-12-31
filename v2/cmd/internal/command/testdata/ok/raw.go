package ok

import (
	"time"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/filter"
)

// AuthorStats is the record of a raw query, and also of the query that
// selects from it.
type AuthorStats struct {
	Id    int     `json:"id" sql:"id"`
	Email string  `json:"email" sql:"email"`
	Name  *string `json:"name" sql:"name"`
	Posts struct {
		Total    int `json:"total" sql:"total"`
		Matching int `json:"matching" sql:"matching"`
	} `json:"posts" sql:"posts_*"`
	Last      *LastPost `json:"-" sql:"last_*"`
	CreatedAt time.Time `json:"created_at" sql:"created_at"`
}

type LastPost struct {
	Title *string `sql:"title"`
}

type SelectAuthorStatsQuery struct {
	Args struct {
		MinPosts int       `sql:"$3"`
		Pattern  string    `sql:"$1"`
		Since    time.Time `sql:"$2"`
	}
	Authors []*AuthorStats `raw:"author_stats.sql"`
	UserErrors
}

type FilterAuthorStats struct {
	Author AuthorStats `rel:"authors a"`
	filter.Params
}

// SelectAuthorStatsListQuery has parameters before and
// after those of the raw query.
type SelectAuthorStatsListQuery struct {
	With struct {
		Active struct {
			Id    int `rel:"users.id"`
			Where struct {
				Roles []string `sql:"role::text = ANY"`
			}
		} `sql:"active"`
		Authors struct {
			Authors []*AuthorStats `raw:"author_stats.sql"`
			Args    struct {
				Pattern  string    `sql:"$1"`
				Since    time.Time `sql:"$2"`
				MinPosts int       `sql:"$3"`
			}
		} `sql:"authors"`
	}
	Authors []*AuthorStats `rel:"authors a"`
	Join    struct {
		_ gosql.InnerJoin `sql:"active USING (id)"`
	}
	Where struct {
		MinTotal int `sql:"a.posts_total >="`
	}
	Filter FilterAuthorStats
	Total  int
}

type SelectRawCountQuery struct {
	Count int `raw:"SELECT count(*) FROM posts WHERE user_id = $1"`
	Args  struct {
		UserId int
	}
}

type SelectRawTitlesQuery struct {
	Each func(title string) error `raw:"SELECT title FROM posts ORDER BY id;"`
}

// UpdateRawTitlesQuery writes and returns many records.
type UpdateRawTitlesQuery struct {
	Posts []struct {
		Id    int    `sql:"id"`
		Title string `sql:"title"`
	} `raw:"UPDATE posts SET title = upper(title) WHERE user_id = $1 RETURNING title, id"`
	Args struct {
		UserId int `sql:"$1"`
	}
}

type DeleteRawPostsQuery struct {
	_    gosql.Relation `raw:"DELETE FROM posts WHERE title = ANY($1)"`
	Args struct {
		Titles []string
	}
	RowsAffected int
}

// InsertRawArchiveQuery has a raw query that writes in With.
type InsertRawArchiveQuery struct {
	With struct {
		Delete struct {
			Post struct {
				Id    int    `sql:"id"`
				Title string `sql:"title"`
			} `raw:"DELETE FROM posts WHERE user_id = $1 RETURNING id, title"`
			Args struct {
				UserId int
			}
		} `sql:"deleted"`
	}
	_      gosql.Relation `rel:"tickets"`
	Select struct {
		Rows []struct {
			Title string `sql:"title"`
		} `rel:"deleted d"`
	}
	RowsAffected int
}

type RawAnalyzeQuery struct {
	_ gosql.Relation `raw:"ANALYZE users"`
}

// RawMessage is not a query.
type RawMessage struct {
	Text string
}
