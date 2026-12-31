package bad

import (
	"github.com/frk/gosql/v2"
)

type SelectNoRel struct{}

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
	_ gosql.For `sql:"UPDATE"`
}
