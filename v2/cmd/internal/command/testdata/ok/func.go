package ok

import (
	"time"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/filter"
)

// The parameters of upper have no names.
type CallUpperQuery struct {
	Result string `rel:"upper()"`
	Args   struct {
		Text string
	}
}

type CallNotifyQuery struct {
	_    gosql.Relation `rel:"pg_catalog.pg_notify()"`
	Args struct {
		_       gosql.Column `sql:"'users'"`
		Payload string
	}
}

// The parameters that are left out have defaults.
type CallMakeIntervalQuery struct {
	Result time.Duration `rel:"make_interval()"`
	Args   struct {
		Minutes int `sql:"mins"`
		Hours   int `sql:"hours => $ + 1"`
	}
}

// The function is variadic.
type CallJSONPathQuery struct {
	Value string `rel:"jsonb_extract_path_text();coalesce"`
	Args  struct {
		Path []string       `sql:"path_elems"`
		Data map[string]any `sql:"from_json"`
	}
}

type CallWordsQuery struct {
	Words []string `rel:"regexp_split_to_table() w"`
	Args  struct {
		Text    string
		Pattern string
	}
}

type CallRecordsQuery struct {
	Next func(PostTitle) error `rel:"jsonb_to_recordset() AS x (id int, title text)"`
	Args struct {
		Posts []PostTitle
	}
}

type PostTitle struct {
	Id    int    `json:"id" sql:"id"`
	Title string `json:"title" sql:"title"`
}

type DayReport struct {
	Day   time.Time `json:"day" sql:"d"`
	Users int       `sql:"count(u.id);-f"`
}

type FilterDays struct {
	Day *DayReport `rel:"generate_series() d"`
	filter.Params
}

type SelectDayReportsQuery struct {
	Days []*DayReport `rel:"generate_series() d"`
	Args struct {
		From time.Time    `sql:"$::timestamptz"`
		To   time.Time    `sql:"$::timestamptz"`
		_    gosql.Column `sql:"interval '1 day'"`
	}
	Join struct {
		Users struct {
			_  gosql.LeftJoin `sql:"users u"`
			On struct {
				_    gosql.Column `sql:"u.created_at >= d AND u.created_at < d + interval '1 day'"`
				Role Role         `sql:"u.role"`
			}
		}
	}
	Filter FilterDays
	_      gosql.GroupBy `sql:"d"`
	_      gosql.OrderBy `sql:"d"`
	Total  int
}

// SelectTitleWordsQuery joins a function whose
// arguments are both a column and a value.
type SelectTitleWordsQuery struct {
	Words []*struct {
		Id     int     `sql:"p.id"`
		Word   *string `sql:"w.word"`
		Number int     `sql:"w.number;coalesce"`
	} `rel:"posts p"`
	Join struct {
		Words struct {
			_    gosql.LeftJoin `sql:"regexp_split_to_table() WITH ORDINALITY w (word, number)"`
			Args struct {
				_       gosql.Column `sql:"p.title"`
				Pattern string
			}
			On struct {
				MinLength int `sql:"length(w.word) >="`
			}
		}
		_    gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
		Copy struct {
			_    gosql.CrossJoin `sql:"generate_series() n"`
			Args struct {
				_   gosql.Column `sql:"1"`
				Max int
			}
		}
		Copy2 struct {
			_    gosql.InnerJoin `sql:"generate_series() n2"`
			Args struct {
				_ gosql.Column `sql:"n"`
				_ gosql.Column `sql:"n"`
			}
		}
	}
	_ gosql.OrderBy `sql:"p.id, w.number, n"`
}

// SelectNestedFuncsQuery uses functions in nested queries.
type SelectNestedFuncsQuery struct {
	With struct {
		Numbers struct {
			_    int `rel:"generate_series() number"`
			Args struct {
				From int `sql:"$::int"`
				To   int `sql:"$::int"`
			}
		} `sql:"x"`
	}
	Ids   []int `rel:"posts.id p"`
	Where struct {
		Ids struct {
			_    int `rel:"unnest() i"`
			Args struct {
				Ids []int `sql:"$::int[]"`
			}
		} `sql:"p.id IN"`
		Exists struct {
			_     gosql.Relation `rel:"x"`
			Where struct {
				_ gosql.Column `sql:"x.number = p.id"`
			}
		}
	}
}

type SelectFuncCountQuery struct {
	Count int `rel:"generate_series() n"`
	Args  struct {
		From int `sql:"$::int"`
		To   int `sql:"$::int"`
	}
	Where struct {
		Min int `sql:"n >="`
	}
}

type UpdatePostTitlesQuery struct {
	_   gosql.Relation `rel:"posts p"`
	Set struct {
		_ gosql.Column `sql:"title = new.title"`
	}
	From struct {
		New struct {
			_    gosql.Relation `sql:"jsonb_to_recordset() AS new (id int, title text)"`
			Args struct {
				Posts []PostTitle
			}
		}
	}
	Where struct {
		_ gosql.Column `sql:"new.id = p.id"`
	}
	RowsAffected int
}

type UserStats struct {
	Id       int    `sql:"u.id"`
	Email    string `sql:"u.email"`
	NumPosts int    `sql:"s.num_posts;coalesce"`
	NumViews int    `sql:"s.num_views;coalesce"`
}

// The parameter _lang has a default.
type SelectUserStatsQuery struct {
	Users []*UserStats `rel:"users u"`
	Join  struct {
		Stats struct {
			_    gosql.LeftJoin `sql:"user_stats() s"`
			Args struct {
				_ gosql.Column `sql:"_user_id => u.id"`
			}
		}
	}
	Where struct {
		MinPosts int `sql:"s.num_posts >="`
	}
	_ gosql.OrderBy `sql:"u.id"`
}

type CallUserStatsQuery struct {
	Stats struct {
		NumPosts int  `sql:"num_posts"`
		NumViews *int `sql:"num_views"`
	} `rel:"user_stats()"`
	Args struct {
		Lang   string `sql:"_lang"`
		UserId int    `sql:"_user_id"`
	}
}

type CallMovePostsQuery struct {
	Result struct {
		Moved  int `sql:"_moved"`
		LastId int `sql:"_last_id"`
	} `rel:"move_posts()"`
	Args struct {
		From   int `sql:"_from"`
		To     int `sql:"_to"`
		LastId int `sql:"_last_id"`
	}
}

// Only one of the output parameters is needed.
type CallMovePostsCountQuery struct {
	Result struct {
		Moved int `sql:"_moved"`
	} `rel:"move_posts()"`
	Args struct {
		From int          `sql:"_from"`
		To   int          `sql:"_to"`
		_    gosql.Column `sql:"_last_id => 0"`
	}
}

type CallMovePostsOnlyQuery struct {
	_    gosql.Relation `rel:"public.move_posts()"`
	Args struct {
		From   int `sql:"_from"`
		To     int `sql:"_to"`
		LastId int `sql:"_last_id"`
	}
}

// Callback is not a query.
type Callback struct{}
