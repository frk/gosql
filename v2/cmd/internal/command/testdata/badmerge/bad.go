package badmerge

import "github.com/frk/gosql/v2"

type Post struct {
	Id    int    `sql:"id;-w"`
	Title string `sql:"title"`
}

type MergeEmpty struct {
	Post *Post `rel:"posts p"`
}

type MergeNoAction struct {
	Post    *Post `rel:"posts p"`
	Matched struct {
		Where struct {
			_ gosql.Column `sql:"p.id > 5"`
		}
	}
}

type MergeTwoActions struct {
	Post    *Post `rel:"posts p"`
	Matched struct {
		_ gosql.Update `sql:"*"`
		_ gosql.Delete
	}
}

type MergeWrongAction struct {
	Post       *Post        `rel:"posts p"`
	NotMatched gosql.Update `sql:"*"`
}

type MergeWrongActionBySource struct {
	Post               *Post        `rel:"posts p"`
	NotMatchedBySource gosql.Update `sql:"*"`
}

type MergeRecordUsing struct {
	Post  *Post `rel:"posts p"`
	Using struct {
		_ gosql.Relation `sql:"users u"`
	}
	Matched gosql.Delete
}

type MergeNoUsing struct {
	_       gosql.Relation `rel:"posts p"`
	Matched gosql.Delete
}

type MergeNoOn struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		_ gosql.Relation `sql:"users u"`
	}
	Matched gosql.Delete
}

type MergeUsingUpdate struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		_ gosql.Relation `sql:"users u"`
	}
	On struct {
		_ gosql.Column `sql:"u.id = p.user_id"`
	}
	Matched gosql.Update `sql:"title"`
}

type MergeNoScope struct {
	Posts              []*Post `rel:"posts p;unnest"`
	NotMatchedBySource gosql.Delete
}

type MergeAll struct {
	Posts   []*Post `rel:"posts p;unnest"`
	Matched gosql.Delete
	_       gosql.All
}

type MergeNoUnnest struct {
	Posts              []*Post `rel:"posts p"`
	NotMatchedBySource struct {
		Where struct {
			UserId int `sql:"p.user_id"`
		}
		_ gosql.Delete
	}
}

type MergeReturnOne struct {
	Post               *Post `rel:"posts p"`
	NotMatchedBySource gosql.Delete
	_                  gosql.All
	_                  gosql.Return `sql:"id"`
}

type MergeUnknownColumn struct {
	Post    *Post        `rel:"posts p"`
	Matched gosql.Update `sql:"titl"`
}

type MergeNoKey struct {
	Post struct {
		Title string `sql:"title"`
	} `rel:"posts p"`
	Matched gosql.Delete
}

type MergeUpdateEmpty struct {
	Post struct {
		Id int `sql:"id"`
	} `rel:"posts p"`
	Matched gosql.Update `sql:"*"`
}

type MergeUnknownTable struct {
	Post    *Post `rel:"postz p"`
	Matched gosql.Delete
}

type MergeInsertTarget struct {
	Post       *Post `rel:"posts p"`
	NotMatched struct {
		Where struct {
			_ gosql.Column `sql:"p.id > 1"`
		}
		_ gosql.Insert `sql:"*"`
	}
}

type MergeSubquery struct {
	Post    *Post `rel:"posts p"`
	Matched struct {
		Where struct {
			UserId struct {
				Id int `rel:"users.idd u"`
			} `sql:"p.user_id IN"`
		}
		_ gosql.Delete
	}
}

type MergeSourceNull struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		_ gosql.Relation `sql:"users u"`
	}
	On struct {
		_ gosql.Column `sql:"u.id = p.user_id"`
	}
	NotMatchedBySource gosql.Delete
	_                  gosql.All
	Result             []string `sql:"u.email"`
}

type MergeSourceNullRecord struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		_ gosql.Relation `sql:"users u"`
	}
	On struct {
		_ gosql.Column `sql:"u.id = p.user_id"`
	}
	NotMatchedBySource gosql.Delete
	_                  gosql.All
	Result             []struct {
		Email string `sql:"u.email"`
	}
}

type MergeListKey struct {
	Post    *Post        `rel:"posts p"`
	Matched gosql.Update `sql:"*, id"`
}
