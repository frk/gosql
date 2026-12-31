package ok

import (
	"github.com/frk/gosql/v2"
)

type SelectFeedQuery struct {
	Users []struct {
		Email    string `sql:"email"`
		LastPost *struct {
			Id    int    `sql:"id"`
			Title string `sql:"title"`
		} `sql:"lp.*"`
		Stats *struct {
			UserId int `sql:"user_id"`
			Posts  int `sql:"posts"`
		} `sql:"s.*"`
		FirstTitle *string `sql:"f.title"`
	} `rel:"users u"`
	Join struct {
		LastPost struct {
			_     gosql.LeftJoin `sql:"lp;lateral"`
			Query struct {
				Posts []struct {
					Id    int    `sql:"id"`
					Title string `sql:"title"`
				} `rel:"posts p"`
				Where struct {
					_     gosql.Column `sql:"p.user_id = u.id"`
					Langs []string     `sql:"p.meta_lang = ANY"`
				}
				_ gosql.OrderBy `sql:"p.id DESC"`
				_ gosql.Limit   `sql:"1"`
			}
		}
		Stats struct {
			_     gosql.LeftJoin `sql:"s"`
			Query struct {
				Users []struct {
					UserId int `sql:"p.user_id"`
					Posts  int `sql:"count(*) AS posts"`
				} `rel:"posts p"`
				_     gosql.GroupBy `sql:"p.user_id"`
				_     gosql.OrderBy `sql:"posts DESC"`
				Limit int           `sql:"10"`
			}
			_        gosql.Column `sql:"s.user_id = u.id"`
			MinPosts int          `sql:"s.posts >="`
		}
		First struct {
			_         gosql.LeftJoin `sql:"posts f"`
			_         gosql.Column   `sql:"f.user_id = u.id"`
			NotExists struct {
				_     gosql.Relation `rel:"posts p"`
				Where struct {
					_ gosql.Column `sql:"p.user_id = f.user_id"`
					_ gosql.Column `sql:"p.id < f.id"`
				}
			}
		}
	}
	Where struct {
		Domain    string `sql:"u.email LIKE '%@' || $"`
		NotExists struct {
			_     gosql.Relation `rel:"posts p"`
			Where struct {
				_      gosql.Column `sql:"p.user_id = u.id"`
				Titles []string     `sql:"p.title = ANY"`
			}
		}
		Audience struct {
			Writers struct {
				UserIds []int `rel:"posts.user_id p"`
				Where   struct {
					MinId  int `sql:"p.id >="`
					Exists struct {
						_     gosql.Relation `rel:"users w"`
						Where struct {
							_    gosql.Column `sql:"w.id = p.user_id"`
							_    gosql.Column `sql:"w.id = u.id"`
							Name string       `sql:"w.name"`
						}
					}
				}
			} `sql:"u.id IN"`
			Email string `sql:"u.email" bool:"or"`
		}
	}
	_ gosql.OrderBy `sql:"u.id"`
}

type SelectAboveAverageQuery struct {
	Users []struct {
		Id    int `sql:"u.id"`
		Posts int `sql:"count(p.id)"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
	}
	_      gosql.GroupBy `sql:"u.id"`
	Having struct {
		Average struct {
			Average []struct {
				Value *float64 `sql:"avg(p2.id)"`
			} `rel:"posts p2"`
		} `sql:"count(p.id) > coalesce($, 0)"`
	}
}
