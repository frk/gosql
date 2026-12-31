// Package merge has the queries that need Postgres 17.
package merge

import (
	"github.com/frk/gosql/v2"
)

type Post struct {
	Id     int     `json:"id" sql:"id;-w"`
	UserId int     `json:"userId" sql:"user_id"`
	Title  string  `json:"title" sql:"title"`
	Lang   *string `json:"lang" sql:"meta_lang;-u"`
	Views  int     `json:"views" sql:"meta_views"`
}

// MergeUserPostsQuery saves the edited list of
// a user's posts, those that aren't in it are deleted.
type MergeUserPostsQuery struct {
	Posts   []*Post   `rel:"posts p;unnest"`
	_       gosql.Key `sql:"user_id, id"`
	Matched struct {
		Where struct {
			_  gosql.Column `sql:"p.title <> new.title"`
			Or struct {
				_ gosql.Column `sql:"p.meta_views <> new.meta_views"`
			}
		}
		_ gosql.Update `sql:"*"`
	}
	NotMatched         gosql.Insert `sql:"*"`
	NotMatchedBySource struct {
		Where struct {
			UserId int `sql:"p.user_id"`
		}
		_ gosql.Delete
	}
	_ gosql.Return `sql:"id"`
}

type User struct {
	Id    int    `sql:"id;-w"`
	Email string `sql:"email"`
	Name  string `sql:"name;nullempty"`
	Role  string `sql:"role;default"`
}

// MergeUserQuery merges a single record.
type MergeUserQuery struct {
	User       *User        `rel:"users"`
	_          gosql.Key    `sql:"email"`
	Matched    gosql.Update `sql:"name"`
	NotMatched struct {
		_   gosql.Insert `sql:"*"`
		Set struct {
			Role string `sql:"role"`
		}
	}
	_ gosql.Return `sql:"id"`
}

// MergePostTitlesQuery has no option unnest, and its key is an expression.
type MergePostTitlesQuery struct {
	Posts []struct {
		UserId int    `sql:"user_id"`
		Title  string `sql:"title"`
	} `rel:"posts p"`
	On struct {
		_      gosql.Column `sql:"p.user_id = new.user_id"`
		_      gosql.Column `sql:"lower(p.title) = lower(new.title)"`
		MaxId  int          `sql:"p.id <="`
		Exists struct {
			_     gosql.Relation `rel:"users u"`
			Where struct {
				_ gosql.Column `sql:"u.id = p.user_id"`
			}
		}
	}
	Matched struct {
		Where struct {
			MinViews int `sql:"p.meta_views >"`
		}
		_ gosql.DoNothing
	}
	Matched2 struct {
		Set struct {
			Views int          `sql:"meta_views = p.meta_views + $"`
			_     gosql.Column `sql:"title = new.title"`
		}
	}
	NotMatched struct {
		_   gosql.Insert `sql:"user_id, title"`
		Set struct {
			Lang string `sql:"meta_lang"`
		}
	}
	Result []struct {
		Action string `sql:"merge_action()"`
		Id     int    `sql:"id"`
		Title  string `sql:"title"`
	}
}

// MergeCopiedPostsQuery merges the rows of another query.
type MergeCopiedPostsQuery struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		Source struct {
			_     gosql.Relation `sql:"s"`
			Query struct {
				Posts []struct {
					Title string `sql:"title"`
					Views int    `sql:"meta_views"`
				} `rel:"posts x"`
				Where struct {
					UserId int `sql:"x.user_id"`
				}
			}
		}
		Target struct {
			_  gosql.InnerJoin `sql:"users u"`
			Id int             `sql:"u.id"`
		}
	}
	On struct {
		_ gosql.Column `sql:"p.user_id = u.id"`
		_ gosql.Column `sql:"p.title = s.title"`
	}
	Matched struct {
		Where struct {
			_ gosql.Column `sql:"s.meta_views = 0"`
		}
		_ gosql.Delete
	}
	Matched2 struct {
		Set struct {
			_ gosql.Column `sql:"meta_views = s.meta_views"`
		}
	}
	NotMatched struct {
		Set struct {
			_ gosql.Column `sql:"user_id = u.id"`
			_ gosql.Column `sql:"title = s.title"`
			_ gosql.Column `sql:"meta_views = s.meta_views"`
		}
	}
	NotMatchedBySource struct {
		Where struct {
			UserId int `sql:"p.user_id"`
		}
		Set struct {
			_ gosql.Column `sql:"meta_lang = 'xx'"`
		}
	}
	RowsAffected int
}

// MergePostsJSONQuery merges the rows returned by a function.
type MergePostsJSONQuery struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		New struct {
			_    gosql.Relation `sql:"jsonb_to_recordset() AS x (id int, title text)"`
			Args struct {
				Posts []*Post
			}
		}
	}
	On struct {
		_ gosql.Column `sql:"x.id = p.id"`
	}
	Matched struct {
		Set struct {
			_ gosql.Column `sql:"title = x.title"`
		}
	}
	NotMatchedBySource gosql.Delete
	_                  gosql.All
	Result             []struct {
		Id    int     `sql:"id"`
		Title *string `sql:"x.title"`
	}
}

// SelectMergedPostsQuery merges in With.
type SelectMergedPostsQuery struct {
	With struct {
		MergePosts struct {
			Posts      []*Post      `rel:"posts p;unnest"`
			Matched    gosql.Update `sql:"title"`
			NotMatched gosql.Insert `sql:"*"`
			_          gosql.Return `sql:"id, user_id"`
		} `sql:"merged"`
	}
	Posts []struct {
		Id    int    `sql:"id"`
		Email string `sql:"u.email"`
	} `rel:"merged m"`
	Join struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = m.user_id"`
	}
	_ gosql.OrderBy `sql:"m.id"`
}

type Ticket struct {
	Id    int    `sql:"id;-w"`
	Title string `sql:"title"`
	State string `sql:"state;default"`
}

// MergeTicketsQuery writes the state only if it's a new ticket.
type MergeTicketsQuery struct {
	Tickets    []Ticket     `rel:"tickets t;unnest"`
	Matched    gosql.Update `sql:"*"`
	NotMatched gosql.Insert `sql:"*, id, state"`
}
