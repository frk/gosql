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
