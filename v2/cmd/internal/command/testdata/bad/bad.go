package bad

import (
	"time"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/filter"
)

type SelectNoRel struct{} // not a query

type SelectUnknownField struct {
	Id     int `rel:"users.id"`
	Wheree struct{}
}

type SelectTwoRels struct {
	Id    int    `rel:"users.id"`
	Email string `rel:"users.email"`
}

type SelectBadRel struct {
	User struct {
		Id int `sql:"id"`
	} `rel:"users:u"`
}

type SelectNoColumn struct {
	Id int `rel:"users"`
}

type SelectNotIterator struct {
	Iter func(int) `rel:"users.id"`
}

type SelectNotIteratorInterface struct {
	Iter interface {
		Next(int) error
		Close()
	} `rel:"users.id"`
}

type SelectSliceColumnType struct {
	Ids []bool `rel:"users.id"`
}

type SelectSliceNullable struct {
	Names []string `rel:"users.name"`
}

type SelectEmptyRecord struct {
	User struct{ Id int } `rel:"users"`
}

type SelectV1Options struct {
	User struct {
		Name string `sql:"name,nullempty"`
	} `rel:"users"`
}

type SelectUnknownOption struct {
	Name string `rel:"users.name;coalese"`
}

type SelectCoalesceType struct {
	Name []byte `rel:"users.name;coalesce"`
}

type SelectEmptyWhere struct {
	Id    int `rel:"users.id"`
	Where struct{}
}

type SelectWhereWithoutTag struct {
	Id    int `rel:"users.id"`
	Where struct{ Id int }
}

type SelectPlaceholder struct {
	Id    int `rel:"users.id"`
	Where struct {
		Id int `sql:"id = $1"`
	}
}

type SelectUnknownTable struct {
	Id int `rel:"userz.id"`
}

type SelectUnknownColumn struct {
	Id    int `rel:"users.id"`
	Where struct {
		Name  string `sql:"name = 'ž' AND name ="`
		Email string `sql:"emial"`
	}
}

type SelectParamType struct {
	Id    int `rel:"users.id"`
	Where struct {
		CreatedAt bool `sql:"created_at >"`
	}
}

type SelectColumnType struct {
	CreatedAt int `rel:"users.created_at"`
}

type SelectNullable struct {
	Name string `rel:"users.name"`
}

type SelectBoolTag struct {
	Id    int `rel:"users.id"`
	Where struct {
		Id    int    `sql:"id"`
		Email string `sql:"email" bool:"xor"`
	}
}

type SelectFirstOr struct {
	Id    int `rel:"users.id"`
	Where struct {
		Id int `sql:"id" bool:"or"`
	}
}

type SelectColumnValue struct {
	Id    int `rel:"users.id"`
	Where struct {
		_ gosql.Column `sql:"id = $"`
	}
}

type SelectColumnNoTag struct {
	Id    int `rel:"users.id"`
	Where struct {
		_ gosql.Column
	}
}

type SelectValueCount struct {
	Id    int `rel:"users.id"`
	Where struct {
		Id struct{ From, To int } `sql:"id BETWEEN $ AND 5"`
	}
}

type SelectBetweenType struct {
	Id    int `rel:"users.id"`
	Where struct {
		Id struct {
			From int
			To   bool
		} `sql:"id BETWEEN $ AND $"`
	}
}

type SelectNestedColumn struct {
	Id    int `rel:"users.id"`
	Where struct {
		Id  int `sql:"id"`
		And struct {
			Email string       `sql:"email"`
			_     gosql.Column `sql:"nam IS NULL" bool:"or"`
		}
	}
}

type SelectEmptyGroup struct {
	Id    int `rel:"users.id"`
	Where struct {
		Group struct{}
	}
}

type SelectFirstGroupOr struct {
	Id    int `rel:"users.id"`
	Where struct {
		Or struct {
			Id int `sql:"id"`
		}
	}
}

type SelectGroupMismatch struct {
	Id    int `rel:"users.id"`
	Where struct {
		Id  int `sql:"id"`
		And struct {
			Email string `sql:"email"`
		} `bool:"or"`
	}
}

type SelectJoinType struct {
	Id   int `rel:"users.id"`
	Join struct {
		_ gosql.Column `sql:"posts p ON p.user_id = users.id"`
	}
}

type SelectJoinNoCondition struct {
	Id   int `rel:"users.id"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p"`
	}
	Where struct {
		Id int `sql:"users.id"`
	}
}

type SelectJoinValue struct {
	Id   int `rel:"users.id"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.id = $"`
	}
}

type SelectLeftJoinNull struct {
	User struct {
		Title string `sql:"p.title"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts AS p ON p.user_id = u.id"`
	}
}

type SelectRightJoinNull struct {
	Email string `rel:"public.users.email"`
	Join  struct {
		_ gosql.RightJoin `sql:"posts ON posts.user_id = users.id"`
	}
}

type SelectNestedType struct {
	User struct {
		Id int `sql:"u.*"`
	} `rel:"users u"`
}

type Category struct {
	Id     int       `sql:"id"`
	Parent *Category `sql:"p.*"`
}

type SelectNestedRecursive struct {
	Category Category `rel:"posts"`
}

type SelectNestedOption struct {
	User struct {
		Post struct {
			Id int `sql:"id"`
		} `sql:"p.*;coalesce"`
	} `rel:"users u"`
}

type SelectOrderByTwice struct {
	Id int           `rel:"users.id"`
	_  gosql.OrderBy `sql:"id"`
	_  gosql.OrderBy `sql:"email"`
}

type SelectOrderByColumn struct {
	Id int           `rel:"users.id"`
	_  gosql.OrderBy `sql:"nam"`
}

type SelectLimitTwice struct {
	Id    int         `rel:"users.id"`
	_     gosql.Limit `sql:"1"`
	Limit int
}

type SelectLimitType struct {
	Id    int `rel:"users.id"`
	Limit bool
}

type SelectLimitDefault struct {
	Id    int `rel:"users.id"`
	Limit int `sql:"ten"`
}

type SelectLimitNoTag struct {
	Id int `rel:"users.id"`
	_  gosql.Limit
}

type SelectOptionalNoKey struct {
	User struct {
		Post *struct {
			Id int `sql:"id;coalesce"`
		} `sql:"p.*"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON true"`
	}
}

type SelectLimitPtrDefault struct {
	Id    int  `rel:"users.id"`
	Limit *int `sql:"10"`
}

type SelectOptionalNullable struct {
	Post struct {
		User *struct {
			Id   int    `sql:"id"`
			Name string `sql:"name"`
		} `sql:"u.*"`
	} `rel:"posts p"`
	Join struct {
		_ gosql.LeftJoin `sql:"users u ON true"`
	}
}

type SelectCountType struct {
	Count []int `rel:"users"`
}

type SelectExistsType struct {
	Exists int `rel:"users"`
}

type SelectCountLimit struct {
	Count int `rel:"users"`
	Limit int
}

type SelectExistsOrderBy struct {
	Exists bool          `rel:"users"`
	_      gosql.OrderBy `sql:"id"`
}

type SelectCountGroupBy struct {
	Count int           `rel:"users"`
	_     gosql.GroupBy `sql:"id"`
}

type SelectNotGrouped struct {
	User struct {
		Email string `sql:"email"`
		Count int    `sql:"count(*)"`
	} `rel:"users"`
}

type SelectWhereDirective struct {
	Id    int `rel:"users.id"`
	Where struct {
		_ gosql.Limit `sql:"1"`
	}
}

type SelectWithName struct {
	With struct {
		T struct {
			Ids []int `rel:"users.id"`
		} `sql:"t AS (SELECT 1)"`
	}
	Id int `rel:"t.id"`
}

type SelectWithRelMissing struct {
	With struct {
		T struct {
			Ids []int
		} `sql:"t"`
	}
	Id int `rel:"t.id"`
}

type SelectWithUnnamed struct {
	With struct {
		T struct {
			Rows []struct {
				Count int `sql:"count(*)"`
			} `rel:"users"`
		} `sql:"t"`
	}
	Id int `rel:"t.count"`
}

type SelectWithSyntax struct {
	With struct {
		T struct {
			Ids []int `rel:"users.id"`
		} `sql:"t"`
		U struct {
			Ids   []int `rel:"t.id"`
			Where struct {
				Id int `sql:"t.idd"`
			}
		} `sql:"u"`
	}
	Id int `rel:"u.id"`
}

type SelectWithType struct {
	With struct {
		T struct {
			Emails []int `rel:"users.email"`
		} `sql:"t"`
	}
	Id string `rel:"t.email"`
}

type SelectWithNull struct {
	With struct {
		T struct {
			Rows []struct {
				Id    int     `sql:"u.id"`
				Title *string `sql:"p.title"`
			} `rel:"users u"`
			Join struct {
				_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
			}
		} `sql:"t"`
	}
	Title string `rel:"t.title"`
}

type SelectWithOptionalNull struct {
	With struct {
		T struct {
			Rows []struct {
				PostId *int `sql:"p.id AS post_id"`
			} `rel:"users u"`
			Join struct {
				_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
			}
		} `sql:"t"`
	}
	User struct {
		Id   int `sql:"id"`
		Post *struct {
			Id *int `sql:"post_id"`
		} `sql:"t.*"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"t ON t.post_id = u.id"`
	}
}

type SelectWithRecursiveError struct {
	With struct {
		T struct {
			Rows []struct {
				Id int `sql:"id"`
				N  int `sql:"0 AS n"`
			} `rel:"posts p"`
			UnionAll struct {
				Rows []struct {
					Id int `sql:"p.id"`
					N  int `sql:"t.m + 1"`
				} `rel:"posts p"`
				Join struct {
					_ gosql.InnerJoin `sql:"t ON p.id = t.id + 1"`
				}
			}
		} `sql:"t"`
	}
	Id int `rel:"t.id"`
}

type SelectUnionTypes struct {
	Id    int `rel:"users.id"`
	Union struct {
		Email string `rel:"users.email"`
	}
}

type SelectUnionCount struct {
	Id    int `rel:"users.id"`
	Union struct {
		User struct {
			Id    int    `sql:"id"`
			Email string `sql:"email"`
		} `rel:"users"`
	}
}

type SelectUnionNull struct {
	Email string `rel:"users.email"`
	Union struct {
		Name *string `rel:"users.name"`
	}
}

type SelectIntersectOrder struct {
	Id    int `rel:"users.id"`
	Union struct {
		Id int `rel:"posts.id"`
	}
	Intersect struct {
		Id int `rel:"posts.user_id"`
	}
}

type SelectForUnion struct {
	Id    int `rel:"users.id"`
	Union struct {
		Id int `rel:"posts.id"`
	}
	_ gosql.ForUpdate
}

type SelectRelation struct {
	_ gosql.Relation `rel:"users"`
}

type SelectSubqueryTag struct {
	Id    int `rel:"users.id"`
	Where struct {
		Writers struct {
			Ids []int `rel:"posts.user_id"`
		}
	}
}

type SelectSubqueryCount struct {
	Id    int `rel:"users.id"`
	Where struct {
		Writers struct {
			Ids []int `rel:"posts.user_id"`
		} `sql:"$ < id AND id < $"`
	}
}

type SelectSubqueryColumns struct {
	Id    int `rel:"users.id"`
	Where struct {
		Writers struct {
			Posts []struct {
				Id     int `sql:"id"`
				UserId int `sql:"user_id"`
			} `rel:"posts"`
		} `sql:"id IN"`
	}
}

type SelectSubqueryError struct {
	Id    int `rel:"users.id u"`
	Where struct {
		Exists struct {
			_     gosql.Relation `rel:"posts p"`
			Where struct {
				_ gosql.Column `sql:"p.user_id = u.idd"`
			}
		}
	}
}

type SelectSubqueryColumnType struct {
	Id    int `rel:"users.id u"`
	Where struct {
		Titles struct {
			Titles []int `rel:"posts.title p"`
			Where  struct {
				_ gosql.Column `sql:"p.user_id = u.id"`
			}
		} `sql:"u.name IN"`
	}
}

type SelectJoinNoCondition2 struct {
	Id   int `rel:"users.id"`
	Join struct {
		Post struct {
			_ gosql.LeftJoin `sql:"posts p"`
		}
	}
}

type SelectJoinCrossCondition struct {
	Id   int `rel:"users.id"`
	Join struct {
		Post struct {
			_  gosql.CrossJoin `sql:"posts p"`
			On struct {
				Id int `sql:"p.id"`
			}
		}
	}
}

type SelectJoinNoDirective struct {
	Id   int `rel:"users.id"`
	Join struct {
		Post struct {
			Id int `sql:"p.id"`
		}
	}
}

type SelectJoinNotLateral struct {
	Id   int `rel:"users.id u"`
	Join struct {
		Post struct {
			Query struct {
				Ids   []int `rel:"posts.id"`
				Where struct {
					_ gosql.Column `sql:"posts.user_id = u.id"`
				}
			} `join:"inner p"`
			On struct {
				_ gosql.Column `sql:"true"`
			}
		}
	}
}

type SelectJoinQueryNull struct {
	User struct {
		Id   int    `sql:"id"`
		Name string `sql:"o.name"`
	} `rel:"users u"`
	Join struct {
		Other struct {
			Names []*string `rel:"users.name"`
		} `join:"inner o;lateral"`
	}
}

type SelectDistinctTag struct {
	Id int            `rel:"users.id"`
	_  gosql.Distinct `sql:"ON (email)"`
}

type SelectLockRelation struct {
	Id int             `rel:"users.id"`
	_  gosql.ForUpdate `sql:"OF users"`
}

type SelectLockUnknown struct {
	Id int             `rel:"users.id"`
	_  gosql.ForUpdate `sql:"posts"`
}

type SelectWindowOrder struct {
	Rank   int `rel:"users.id"`
	Window struct {
		W struct {
			_ gosql.OrderBy `sql:"idd"`
		} `sql:"w"`
	}
}

type InsertUnknown struct {
	Email  string `rel:"users.email"`
	Having struct {
		Id int `sql:"id"`
	}
}

type InsertType struct {
	User struct {
		Email     string `sql:"email"`
		CreatedAt int    `sql:"created_at"`
	} `rel:"users"`
}

type InsertColumn struct {
	Email string `rel:"users.emial"`
}

type InsertReturnColumn struct {
	Email string       `rel:"users.email"`
	_     gosql.Return `sql:"id"`
}

type InsertReturnNull struct {
	User struct {
		Email string `sql:"email"`
		Name  string `sql:"name"`
	} `rel:"users"`
	_ gosql.Return `sql:"name"`
}

type InsertReturnResult struct {
	Email  string       `rel:"users.email"`
	_      gosql.Return `sql:"email"`
	Result int          `sql:"id"`
}

type InsertResultTag struct {
	Email  string `rel:"users.email"`
	Result int
}

type InsertResultTarget struct {
	Email  string `rel:"users.email"`
	Result []int  `sql:"id"`
}

type InsertNullEmpty struct {
	User struct {
		Email []string `sql:"email;nullempty"`
	} `rel:"users"`
}

type SelectWithInsert struct {
	With struct {
		New InsertColumn `sql:"new"`
	}
	Id int `rel:"new.id"`
}

type InsertIterator struct {
	Emails func(string) error `rel:"users.email"`
}

type InsertRelation struct {
	_ gosql.Relation `rel:"users"`
}

type InsertUnnestOne struct {
	Email string `rel:"users.email;unnest"`
}

type InsertUnnestType struct {
	Emails []int        `rel:"users.id;unnest"`
	_      gosql.Return `sql:"email"`
}

type InsertUnnestEncode struct {
	Emails []bool `rel:"users.created_at;unnest"`
}

type InsertUnnestArray struct {
	Classes []struct {
		Name    string   `sql:"relname"`
		Options []string `sql:"reloptions"`
	} `rel:"pg_class;unnest"`
}

type InsertManyColumn struct {
	Users []struct {
		Email string `sql:"email"`
		Name  string `sql:"nam"`
	} `rel:"users"`
	OnConflict struct {
		_ gosql.DoNothing
	}
}

type InsertManyConflictColumn struct {
	Emails     []string `rel:"users.email"`
	OnConflict struct {
		_     gosql.Conflict `sql:"email"`
		_     gosql.Update   `sql:"email"`
		Where struct {
			Id int `sql:"users.idd <>"`
		}
	}
}

type InsertConflictIndex struct {
	Email      string `rel:"users.email"`
	OnConflict struct {
		_ gosql.Conflict `sql:"name"`
		_ gosql.DoNothing
	}
}

type InsertConflictAction struct {
	Email      string `rel:"users.email"`
	OnConflict struct {
		_ gosql.Conflict `sql:"email"`
	}
}

type InsertConflictTarget struct {
	Email      string `rel:"users.email"`
	OnConflict struct {
		_ gosql.Conflict   `sql:"email"`
		_ gosql.Constraint `sql:"users_email_key"`
		_ gosql.DoNothing
	}
}

type InsertConflictUpdate struct {
	Email      string `rel:"users.email"`
	OnConflict struct {
		_ gosql.Conflict `sql:"email"`
		_ gosql.Update   `sql:"name = 'x'"`
	}
}

type InsertConflictReturn struct {
	Users []struct {
		Id    int    `sql:"id;-w"`
		Email string `sql:"email"`
	} `rel:"users"`
	OnConflict struct {
		_ gosql.DoNothing
	}
	_ gosql.Return `sql:"id"`
}

type InsertSelectType struct {
	_      gosql.Relation `rel:"users"`
	Select struct {
		Ids []struct {
			Id int `sql:"p.id AS email"`
			At int `sql:"p.id AS created_at"`
		} `rel:"posts p"`
	}
}

type InsertConflictIndex2 struct {
	Email      string `rel:"users.email"`
	OnConflict struct {
		_ gosql.Conflict `sql:"role"`
		_ gosql.DoNothing
	}
}

type UpdateNoCondition struct {
	Name *string `rel:"users.name"`
}

type UpdateAllCondition struct {
	Name  *string `rel:"users.name"`
	_     gosql.All
	Where struct {
		Id int `sql:"id"`
	}
}

type UpdateManyNoKey struct {
	Names []string `rel:"users.name"`
}

type UpdatePartialKey struct {
	Attribute struct {
		Number int    `sql:"attnum"`
		Name   string `sql:"attname"`
	} `rel:"pg_attribute"`
}

type UpdateKeyColumn struct {
	User struct {
		Name string `sql:"name"`
	} `rel:"users"`
	_ gosql.Key `sql:"email"`
}

type UpdateEmpty struct {
	User struct {
		Id int `sql:"id"`
	} `rel:"users"`
}

type UpdateNoTable struct {
	Users []struct {
		Id   int    `sql:"id"`
		Name string `sql:"name"`
	} `rel:"userz"`
}

type UpdateNoColumn struct {
	Users []struct {
		Id   int    `sql:"id"`
		Name string `sql:"nam"`
	} `rel:"users"`
}

type UpdateManyType struct {
	Users []struct {
		Id        int  `sql:"id"`
		CreatedAt bool `sql:"created_at"`
	} `rel:"users"`
}

type UpdateReturnNoKey struct {
	User struct {
		Name string `sql:"name;coalesce"`
	} `rel:"users"`
	Where struct {
		Email string `sql:"email"`
	}
	_ gosql.Return `sql:"name"`
}

type UpdateSetColumn struct {
	_   gosql.Relation `rel:"users"`
	Set struct {
		Name string `sql:"nam"`
	}
	Where struct {
		Id int `sql:"id"`
	}
}

type UpdateFromFirst struct {
	_   gosql.Relation `rel:"users u"`
	Set struct {
		Name string `sql:"name"`
	}
	From struct {
		_ gosql.LeftJoin `sql:"posts p ON true"`
	}
	_ gosql.All
}

type UpdateFromOn struct {
	_   gosql.Relation `rel:"users u"`
	Set struct {
		Name string `sql:"name"`
	}
	From struct {
		_ gosql.Relation  `sql:"posts p"`
		_ gosql.InnerJoin `sql:"posts p2 ON p2.user_id = u.id"`
	}
	_ gosql.All
}

type UpdateFromNull struct {
	_   gosql.Relation `rel:"users u"`
	Set struct {
		Name string `sql:"name"`
	}
	From struct {
		_ gosql.Relation `sql:"posts p"`
		_ gosql.LeftJoin `sql:"posts p2 ON p2.id = p.id + 1"`
	}
	_      gosql.All
	Result []struct {
		Title string `sql:"p2.title"`
	}
}

type UpdateAffected struct {
	Name         string `rel:"users.name"`
	_            gosql.All
	RowsAffected int
	Result       []int `sql:"id"`
}

type DeleteNoCondition struct {
	_ gosql.Relation `rel:"posts"`
}

type DeleteSet struct {
	_   gosql.Relation `rel:"posts"`
	Set struct {
		Title string `sql:"title"`
	}
	_ gosql.All
}

type DeleteManyNoKey struct {
	Titles []string `rel:"posts.title"`
}

type DeleteNoTable struct {
	Ids []int `rel:"postz.id"`
}

type DeleteKeyType struct {
	Ids []bool `rel:"posts.id"`
}

type DeleteUsingFirst struct {
	Id    int `rel:"posts.id"`
	Using struct {
		UserId int `sql:"user_id"`
	}
}

type DeleteUsingOn struct {
	Id    int `rel:"posts.id"`
	Using struct {
		_ gosql.Relation  `sql:"users u"`
		_ gosql.InnerJoin `sql:"users u2 ON u2.id = posts.user_id"`
	}
}

type SelectNestedWrite struct {
	With struct {
		Outer struct {
			With struct {
				DeletePosts struct {
					Id int `rel:"posts.id"`
				} `sql:"d"`
			}
			Ids []int `rel:"posts.id"`
		} `sql:"o"`
	}
	Ids []int `rel:"o.id"`
}

type SelectWithMany struct {
	With struct {
		DeletePosts struct {
			Ids []int `rel:"posts.id"`
		} `sql:"d"`
	}
	Ids []int `rel:"posts.id"`
}

type DeleteWithMany struct {
	With struct {
		DeleteUser struct {
			Id int `rel:"users.id"`
		} `sql:"d"`
	}
	Ids []int `rel:"posts.id"`
}

type SelectWithAffected struct {
	With struct {
		DeletePosts struct {
			Id           int `rel:"posts.id"`
			RowsAffected int
		} `sql:"d"`
	}
	Ids []int `rel:"posts.id"`
}

type SelectWithNoReturn struct {
	With struct {
		DeletePosts struct {
			Id int `rel:"posts.id"`
		} `sql:"d"`
	}
	Ids []int `rel:"d.id"`
}

type SelectWithReturnAll struct {
	With struct {
		DeletePosts struct {
			_ gosql.Relation `rel:"posts"`
			_ gosql.All
			_ gosql.Return `sql:"*"`
		} `sql:"d"`
	}
	Ids []int `rel:"d.id"`
}

type SelectWithReturnColumn struct {
	With struct {
		DeletePosts struct {
			Id int          `rel:"posts.id"`
			_  gosql.Return `sql:"id, titl"`
		} `sql:"d"`
	}
	Ids []int `rel:"d.id"`
}

type SelectWithReturnNull struct {
	With struct {
		DeleteUser struct {
			Id int          `rel:"users.id"`
			_  gosql.Return `sql:"name"`
		} `sql:"d"`
	}
	Names []string `rel:"d.name"`
}

type InsertSetSelect struct {
	_   gosql.Relation `rel:"posts"`
	Set struct {
		Title string `sql:"title"`
	}
	Select struct {
		Rows []struct {
			UserId int `sql:"u.id AS user_id"`
		} `rel:"users u"`
	}
}

type InsertSetColumn struct {
	_   gosql.Relation `rel:"posts"`
	Set struct {
		_ gosql.Column `sql:"(title, user_id) = (SELECT 'x', 1)"`
	}
}

type InsertSetType struct {
	Title string `rel:"posts.title"`
	Set   struct {
		_ gosql.Column `sql:"user_id = u.email"`
	}
	From struct {
		_ gosql.Relation `sql:"users u"`
	}
}

type InsertFromReturn struct {
	Titles []string `rel:"posts.title"`
	From   struct {
		_ gosql.Relation `sql:"users u"`
	}
	_ gosql.Return `sql:"title"`
}

type BadPost struct {
	Id    int    `json:"id" sql:"id"`
	Title string `json:"title" sql:"title"`
}

type FilterBadPosts struct {
	Post *BadPost `rel:"posts p"`
	filter.Params
}

type FilterSlice struct {
	Posts []*BadPost `rel:"posts p"`
	filter.Params
}

type FilterKey struct {
	Post struct {
		Title string `json:"the-title" sql:"title"`
	} `rel:"posts p"`
	filter.Params
}

type FilterKeyDuplicate struct {
	Post  *BadPost `rel:"posts p"`
	Extra struct {
		Id int `json:"id" sql:"user_id"`
	}
	filter.Params
}

type FilterColumn struct {
	Post struct {
		Title string `json:"title" sql:"titl"`
	} `rel:"posts p"`
	filter.Params
}

type FilterSearch struct {
	Post *BadPost         `rel:"posts p"`
	_    gosql.TextSearch `sql:"p.id"`
	filter.Params
}

type FilterUnused struct {
	Post  *BadPost `rel:"posts p"`
	Extra struct {
		Name string `json:"name" sql:"u.name"`
	}
	filter.Params
}

type FilterJoined struct {
	Post  *BadPost `rel:"posts p"`
	Extra struct {
		Email string `json:"email" sql:"u.email"`
	}
	filter.Params
}

type SelectFilterJoined struct {
	Posts []*BadPost `rel:"posts p"`
	Join  struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	Filter FilterJoined
}

type SelectFilterNoJoin struct {
	Count  int `rel:"posts p"`
	Filter FilterJoined
}

type SelectFilterAlias struct {
	Posts  []*BadPost `rel:"posts"`
	Filter FilterBadPosts
}

type SelectFilterLimit struct {
	Posts  []*BadPost `rel:"posts p"`
	Filter FilterBadPosts
	Limit  int
}

type SelectFilterDistinct struct {
	Titles []string `rel:"posts.title p"`
	_      gosql.Distinct
	Filter FilterBadPosts
}

type SelectFilterNested struct {
	With struct {
		Posts struct {
			Posts  []*BadPost `rel:"posts p"`
			Filter FilterBadPosts
		} `sql:"x"`
	}
	Ids []int `rel:"x.id"`
}

type SelectTotal struct {
	Posts []*BadPost `rel:"posts p"`
	Total int
}

type SelectArgsTable struct {
	Id   int `rel:"users.id"`
	Args struct {
		Id int
	}
}

type SelectArgsJoin struct {
	Id   int `rel:"users.id"`
	Join struct {
		Posts struct {
			_    gosql.LeftJoin `sql:"posts p"`
			Args struct {
				Id int
			}
		}
	}
}

type SelectArgsEmpty struct {
	Id   int `rel:"abs()"`
	Args struct{}
}

type CallNoFunc struct {
	Result string `rel:"upper"`
	Args   struct {
		Text string
	}
}

type CallWhere struct {
	Result string `rel:"upper()"`
	Args   struct {
		Text string
	}
	Where struct {
		Id int `sql:"id"`
	}
}

type SelectWithCall struct {
	With struct {
		Upper CallNoFunc `sql:"x"`
	}
	Result string `rel:"x.upper"`
}

type CallArgValue struct {
	Result string `rel:"upper()"`
	Args   struct {
		Text string `sql:"'a' || 'b'"`
	}
}

type CallArgNoValue struct {
	Result string `rel:"upper()"`
	Args   struct {
		_ gosql.Column `sql:"lower($)"`
	}
}

type CallArgName struct {
	Result time.Duration `rel:"make_interval()"`
	Args   struct {
		Days  int `sql:"days"`
		Hours int
	}
}

type CallArgUnknown struct {
	Result time.Duration `rel:"make_interval()"`
	Args   struct {
		Days int `sql:"day"`
	}
}

type CallArgMissing struct {
	Result bool `rel:"jsonb_path_exists()"`
	Args   struct {
		Data map[string]any `sql:"target"`
	}
}

type CallVariadicMissing struct {
	Result string `rel:"jsonb_extract_path_text()"`
	Args   struct {
		Path []string `sql:"path_elems"`
	}
}

type CallArgType struct {
	Result int `rel:"length()"`
	Args   struct {
		Id int
	}
}

type CallUnknownFunc struct {
	Result int `rel:"lenght()"`
	Args   struct {
		Text string
	}
}

type CallColumns struct {
	Result string `rel:"jsonb_each()"`
	Args   struct {
		Data map[string]any
	}
}

type CallResultType struct {
	Result bool `rel:"upper()"`
	Args   struct {
		Text string
	}
}

type FilterFunc struct {
	Number struct {
		N int `json:"n" sql:"n"`
	} `rel:"generate_series() n"`
	filter.Params
}

type CallProcOutput struct {
	Result struct {
		Moved int `sql:"moved"`
	} `rel:"move_posts()"`
	Args struct {
		From   int `sql:"_from"`
		To     int `sql:"_to"`
		LastId int `sql:"_last_id"`
	}
}

type CallProcCoalesce struct {
	Result struct {
		LastId int `sql:"_last_id;coalesce"`
	} `rel:"move_posts()"`
	Args struct {
		From   int `sql:"_from"`
		To     int `sql:"_to"`
		LastId int `sql:"_last_id"`
	}
}

type CallProcValue struct {
	Moved int `rel:"move_posts()"`
	Args  struct {
		From   int `sql:"_from"`
		To     int `sql:"_to"`
		LastId int `sql:"_last_id"`
	}
}

type CallProcMissing struct {
	_    gosql.Relation `rel:"move_posts()"`
	Args struct {
		From int `sql:"_from"`
	}
}

type SelectProc struct {
	Count int `rel:"move_posts()"`
	Args  struct {
		From   int `sql:"_from"`
		To     int `sql:"_to"`
		LastId int `sql:"_last_id"`
	}
}

type ListedTicket struct {
	Id    int    `sql:"id;-w"`
	Title string `sql:"title"`
}

type InsertListUnknown struct {
	Ticket *ListedTicket `rel:"tickets"`
	_      gosql.Insert  `sql:"*, state"`
}

type InsertListExpression struct {
	Ticket *ListedTicket `rel:"tickets"`
	_      gosql.Insert  `sql:"title = 'x'"`
}

type InsertListNoTag struct {
	Ticket *ListedTicket `rel:"tickets"`
	_      gosql.Insert
}

type InsertListTwice struct {
	Ticket *ListedTicket `rel:"tickets"`
	_      gosql.Insert  `sql:"title"`
	_      gosql.Insert  `sql:"id"`
}

type InsertListUpdate struct {
	Ticket *ListedTicket `rel:"tickets"`
	_      gosql.Update  `sql:"title"`
}

type InsertListNoRecord struct {
	_   gosql.Relation `rel:"tickets"`
	_   gosql.Insert   `sql:"title"`
	Set struct {
		Title string `sql:"title"`
	}
}

type UpdateListNoRecord struct {
	_   gosql.Relation `rel:"tickets"`
	_   gosql.Update   `sql:"title"`
	Set struct {
		Title string `sql:"title"`
	}
	_ gosql.All
}

type UpdateListKey struct {
	Ticket *ListedTicket `rel:"tickets"`
	_      gosql.Update  `sql:"id, title"`
}

type UpdateListIdentity struct {
	Ticket *ListedTicket `rel:"tickets"`
	_      gosql.Key     `sql:"title"`
	_      gosql.Update  `sql:"id"`
}

type InsertDefaultUnknown struct {
	Ticket *ListedTicket `rel:"tickets"`
	Set    struct {
		_ gosql.Column `sql:"stat = DEFAULT"`
	}
}

type InsertDefaultOnly struct {
	_   gosql.Relation `rel:"tickets"`
	Set struct {
		_ gosql.Column `sql:"state = DEFAULT"`
	}
}

type InsertConflictIdentity struct {
	Ticket     *ListedTicket `rel:"tickets"`
	OnConflict struct {
		_ gosql.Conflict `sql:"id"`
		_ gosql.Update   `sql:"*, id"`
	}
}

type ComputedTicket struct {
	Id     int    `sql:"id;-w"`
	Title  string `sql:"title"`
	Length int    `sql:"title_length;-w"`
}

type InsertListComputed struct {
	Ticket *ComputedTicket `rel:"tickets"`
	_      gosql.Insert    `sql:"*, title_length"`
}

type UpdateListComputed struct {
	Ticket *ComputedTicket `rel:"tickets"`
	_      gosql.Update    `sql:"title_length"`
}

type NoErrors struct{}

func (NoErrors) Errors() gosql.Errors { return gosql.Errors{} }

type UnknownErrors struct{}

func (UnknownErrors) Errors() gosql.Errors {
	return gosql.Errors{
		Constraints: map[string]error{
			"users_email_key": nil,
			"users_mail_key":  nil,
			"users":           nil,
		},
		NotNull: map[string]error{
			"users.email":        nil,
			"public.users.email": nil,
			"users.name":         nil,
			"email":              nil,
		},
	}
}

type SelectErrorsUnknown struct {
	Id int `rel:"users.id"`
	UnknownErrors
}

var constraintErrors = map[string]error{"users_mail_key": nil}

type VariableErrors struct{}

func (VariableErrors) Errors() gosql.Errors {
	return gosql.Errors{Constraints: constraintErrors}
}

type SelectErrorsVariable struct {
	Id int `rel:"users.id"`
	VariableErrors
}

type NameErrors struct{}

func (NameErrors) Errors() gosql.Errors {
	return gosql.Errors{Constraints: map[string]error{UnknownErrors{}.name(): nil}}
}

func (UnknownErrors) name() string { return "" }

type SelectErrorsName struct {
	Id int `rel:"users.id"`
	NameErrors
}

type LongErrors struct{}

func (LongErrors) Errors() (errs gosql.Errors) {
	errs.NoRows = nil
	return errs
}

type SelectErrorsLong struct {
	Id int `rel:"users.id"`
	LongErrors
}

type SelectErrorsTwice struct {
	Id int `rel:"users.id"`
	NoErrors
	Errs UnknownErrors
}

type SelectErrorsPointer struct {
	Id int `rel:"users.id"`
	*NoErrors
}

type SelectErrorsNested struct {
	With struct {
		U struct {
			Id int `rel:"users.id"`
			NoErrors
		} `sql:"u"`
	}
	Id int `rel:"u.id"`
}

type SelectRawFile struct {
	Id int `raw:"none.sql"`
}

type SelectRawEmpty struct {
	Id int `raw:"raw_empty.sql"`
}

type SelectRawSQL struct {
	With struct {
		Users struct {
			Id int           `rel:"users.id"`
			_  gosql.OrderBy `sql:"id"`
		} `sql:"us"`
		Posts struct {
			Ids  []int `raw:"raw_posts.sql"`
			Args struct {
				Id int
			}
		} `sql:"ps"`
	}
	Id int `rel:"ps.id"`
}

type SelectRawUnclosed struct {
	With struct {
		Posts struct {
			Id int `raw:"raw_unclosed.sql"`
		} `sql:"ps"`
	}
	Id int `rel:"ps.id"`
}

type SelectRawStatements struct {
	Id int `raw:"SELECT 1; SELECT 2"`
}

type SelectRawTag struct {
	Id int `raw:"SELECT idd FROM users"`
}

type SelectRawClause struct {
	Id    int `raw:"SELECT id FROM users"`
	Where struct {
		Id int `sql:"id"`
	}
}

type SelectRawRel struct {
	Id  int `raw:"SELECT id FROM users"`
	Id2 int `rel:"users.id"`
}

type SelectRawTwice struct {
	Id  int `raw:"SELECT id FROM users"`
	Id2 int `raw:"SELECT id FROM users"`
}

type SelectRawNested struct {
	Id    int `rel:"users.id"`
	Where struct {
		Id struct {
			Ids []int `raw:"SELECT user_id FROM posts"`
		} `sql:"id = ANY"`
	}
}

type SelectRawExists struct {
	Id    int `rel:"users.id"`
	Where struct {
		Exists struct {
			_ gosql.Relation `raw:"SELECT 1 FROM posts"`
		}
	}
}

type SelectRawWrite struct {
	With struct {
		Gone struct {
			Id int `raw:"DELETE FROM posts RETURNING id"`
		} `sql:"gone"`
	}
	Id int `rel:"gone.id"`
}

type SelectRawNothing struct {
	_ gosql.Relation `raw:"SELECT 1"`
}

type CallRaw struct {
	Id int `raw:"SELECT 1"`
}

type DeleteRawAffected struct {
	Id           int `raw:"DELETE FROM posts RETURNING id"`
	RowsAffected int
}

type SelectRawCoalesce struct {
	User struct {
		Name string `sql:"name;coalesce"`
	} `raw:"SELECT name FROM users"`
}

type SelectRawQualified struct {
	Post struct {
		User struct {
			Id int `sql:"id"`
		} `sql:"u.*"`
	} `raw:"SELECT u.id FROM users u"`
}

type SelectRawUnnamed struct {
	User struct {
		Count int `sql:"count(*)"`
	} `raw:"SELECT count(*) FROM users"`
}

type SelectRawArgTags struct {
	Id   int `raw:"SELECT id FROM users WHERE id > $1 AND id < $2"`
	Args struct {
		Min int
		Max int
	}
}

type SelectRawArgUnused struct {
	Id   int `raw:"SELECT id FROM users WHERE id = $1 -- or $2"`
	Args struct {
		Id   int `sql:"$1"`
		Name int `sql:"$2"`
	}
}

type SelectRawArgDuplicate struct {
	Id   int `raw:"SELECT id FROM users WHERE id = $1"`
	Args struct {
		Id   int `sql:"$1"`
		Name int `sql:"$1"`
	}
}

type SelectRawArgMissing struct {
	Id int `raw:"SELECT id FROM users WHERE id = $1"`
}

type SelectRawArgType struct {
	Id   int `raw:"SELECT id FROM users WHERE id = $1"`
	Args struct {
		Id time.Time
	}
}

type SelectRawNull struct {
	Name string `raw:"SELECT name FROM users"`
}

type SelectRawType struct {
	User struct {
		Id    int       `sql:"id"`
		Email time.Time `sql:"email"`
	} `raw:"SELECT email, id FROM users"`
}

type SelectRawColumns struct {
	Id int `raw:"SELECT id, name FROM users"`
}

type RawNoColumns struct {
	Id int `raw:"DELETE FROM posts"`
}

type SelectRawDuplicate struct {
	User struct {
		Id int `sql:"id"`
	} `raw:"SELECT u.id, p.id FROM users u, posts p"`
}

type SelectRawColumn struct {
	User struct {
		Id int `sql:"id"`
	} `raw:"SELECT id, email FROM users"`
}

type SelectRawField struct {
	User struct {
		Id    int    `sql:"id"`
		Email string `sql:"email"`
	} `raw:"SELECT id FROM users"`
}

type AfterScanParam struct {
	Id int `sql:"id"`
}

func (a *AfterScanParam) AfterScan(n int) {}

type SelectAfterScanParam struct {
	User *AfterScanParam `rel:"users"`
}

type AfterScanResult struct {
	Id int `sql:"id"`
}

func (a *AfterScanResult) AfterScan() error { return nil }

type SelectAfterScanResult struct {
	Post struct {
		Id   int             `sql:"p.id"`
		User AfterScanResult `sql:"u.*"`
	} `rel:"posts p"`
	Join struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
}

type AfterScanValue struct {
	Id int `sql:"id"`
}

func (a AfterScanValue) AfterScan() {}

type SelectAfterScanValue struct {
	Users []AfterScanValue `rel:"users"`
}

type SelectRelationUnion struct {
	With struct {
		Ids struct {
			_     gosql.Relation `rel:"users u"`
			Union struct {
				_ []int `rel:"posts.id"`
			}
		} `sql:"ids"`
	}
	Ids []int `rel:"ids.id"`
}

type SelectRelationIn struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Posts struct {
			_ gosql.Relation `rel:"posts p"`
		} `sql:"u.id IN"`
	}
}

type SelectRelationNull struct {
	Names []string `rel:"n.name"`
	With  struct {
		N struct {
			_ gosql.Relation `rel:"users u"`
		} `sql:"n"`
	}
}

type SelectRelationOuter struct {
	Ids  []int `rel:"n.id"`
	With struct {
		N struct {
			_    gosql.Relation `rel:"users u"`
			Join struct {
				_ gosql.RightJoin `sql:"posts p ON p.user_id = u.id AND p.id > 1"`
			}
		} `sql:"n"`
	}
}

type SelectJoinTagKind struct {
	Ids  []int `rel:"users.id u"`
	Join struct {
		Posts struct {
			_ gosql.Relation `rel:"posts p"`
		} `join:"outer p;lateral"`
	}
}

type SelectJoinTagName struct {
	Ids  []int `rel:"users.id u"`
	Join struct {
		Posts struct {
			_ gosql.Relation `rel:"posts p"`
		} `join:"left"`
	}
}

type SelectJoinTagOption struct {
	Ids  []int `rel:"users.id u"`
	Join struct {
		Posts struct {
			_ gosql.Relation `rel:"posts p"`
		} `join:"left p;materialized"`
	}
}

type SelectJoinQueryCondition struct {
	Ids  []int `rel:"users.id u"`
	Join struct {
		Posts struct {
			_ gosql.Relation `rel:"posts p"`
		} `join:"left p"`
	}
}

type SelectJoinFieldCondition struct {
	Ids  []int `rel:"users.id u"`
	Join struct {
		Posts struct {
			_    gosql.LeftJoin `sql:"posts p"`
			Lang string         `sql:"p.meta_lang"`
		}
	}
}

type SelectJoinFieldQuery struct {
	Ids  []int `rel:"users.id u"`
	Join struct {
		Posts struct {
			_     gosql.LeftJoin `sql:"p;lateral"`
			Query struct {
				_ gosql.Relation `rel:"posts"`
			}
		}
	}
}

type SelectJoinNestedStruct struct {
	Ids  []int `rel:"users.id u"`
	Join struct {
		Posts struct {
			Inner struct {
				_ gosql.CrossJoin `sql:"posts p"`
			}
		}
	}
}

type DeleteUsingQueryTag struct {
	_     gosql.Relation `rel:"users u"`
	Using struct {
		Posts struct {
			_ gosql.Relation `rel:"posts p"`
		}
	}
	_ gosql.All
}

type DeleteUsingQueryOption struct {
	_     gosql.Relation `rel:"users u"`
	Using struct {
		Posts struct {
			_ gosql.Relation `rel:"posts p"`
		} `sql:"p;lateral"`
	}
	_ gosql.All
}

type SelectWindowBaseText struct {
	Ids    []int `rel:"posts.id p"`
	Window struct {
		Author struct {
			_ gosql.PartitionBy `sql:"p.user_id"`
		} `sql:"author"`
		Recent struct {
			_ gosql.Window `sql:"author ORDER BY p.id"`
		} `sql:"recent"`
	}
}

type SelectWindowBaseUnknown struct {
	Ids    []int `rel:"posts.id p"`
	Window struct {
		Recent struct {
			_ gosql.Window  `sql:"author"`
			_ gosql.OrderBy `sql:"p.id"`
		} `sql:"recent"`
	}
}

type SelectWindowBasePartition struct {
	Ids    []int `rel:"posts.id p"`
	Window struct {
		Author struct {
			_ gosql.PartitionBy `sql:"p.user_id"`
		} `sql:"author"`
		Recent struct {
			_ gosql.Window      `sql:"author"`
			_ gosql.PartitionBy `sql:"p.id"`
		} `sql:"recent"`
	}
}

type SelectSumNull struct {
	Views int `rel:"posts.meta_views;sum"`
}

type SelectSumOuter struct {
	Users []struct {
		Id    int `sql:"u.id"`
		Posts int `sql:"p.id;count"`
		Last  int `sql:"p.id;max"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
	}
	_ gosql.GroupBy `sql:"u.id"`
}

type SelectMaxNullable struct {
	Roles []struct {
		Role string `sql:"role::text"`
		Name string `sql:"name;max"`
	} `rel:"users u"`
	_ gosql.GroupBy `sql:"u.role"`
}

type SelectSumWhere struct {
	Users []struct {
		Id    int `sql:"user_id"`
		Views int `sql:"meta_views;sum" where:"p.id > 1"`
	} `rel:"posts p"`
	_ gosql.GroupBy `sql:"p.user_id"`
}

type SelectWhereNoAggregate struct {
	Id int `rel:"posts.id p" where:"p.id > 1"`
}

type SelectWhereRecord struct {
	Posts []struct {
		Id int `sql:"id"`
	} `rel:"posts p" where:"p.id > 1"`
}

type SelectDistinctNoAggregate struct {
	Ids []int `rel:"posts.user_id;distinct"`
}

type SelectTwoAggregates struct {
	Views int `rel:"posts.meta_views;sum,max"`
}

type SelectWhereColumn struct {
	Views *int `rel:"posts.meta_views p;sum" where:"p.nope > 1"`
}
