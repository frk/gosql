package ok

import (
	"time"

	"github.com/frk/gosql/v2"
)

type InsertMembersQuery struct {
	Members []*Member    `rel:"users u"`
	_       gosql.Return `sql:"id, created_at"`
}

type InsertMembersUnnestQuery struct {
	Members []Member     `rel:"users u;unnest"`
	_       gosql.Return `sql:"id"`
}

type InsertEmailsQuery struct {
	Emails []string `rel:"users.email"`
	Result []int    `sql:"id"`
}

type Profile struct {
	Name *string `sql:"name"`
}

type UserImport struct {
	Role      Role      `sql:"role"`
	Email     string    `sql:"email"`
	Profile   *Profile  `sql:"*"`
	CreatedAt time.Time `sql:"created_at"`
}

type InsertUpsertQuery struct {
	Users      []*UserImport `rel:"users u"`
	OnConflict struct {
		_   gosql.Conflict `sql:"email"`
		_   gosql.Update   `sql:"role, created_at"`
		Set struct {
			Suffix string `sql:"name = COALESCE(EXCLUDED.name, u.name) || $"`
		}
		Where struct {
			_      gosql.Column `sql:"u.created_at < EXCLUDED.created_at"`
			Exists struct {
				_     gosql.Relation `rel:"posts p"`
				Where struct {
					_     gosql.Column `sql:"p.user_id = u.id"`
					MinId int          `sql:"p.id >="`
				}
			}
		}
	}
	Result []struct {
		Id   int     `sql:"id"`
		Name *string `sql:"name"`
	}
}

type InsertUpsertUnnestQuery struct {
	Users      []*UserImport `rel:"users u;unnest"`
	OnConflict struct {
		_   gosql.Constraint `sql:"users_email_key"`
		_   gosql.Update     `sql:"*"`
		Set struct {
			Id int `sql:"id = u.id +"`
		}
	}
}

type InsertDoNothingQuery struct {
	Member     Member `rel:"users"`
	OnConflict struct {
		_ gosql.Conflict      `sql:"email"`
		_ gosql.ConflictWhere `sql:"role = 'admin'"`
		_ gosql.DoNothing
	}
	_ gosql.Return `sql:"id"`
}

type InsertSelectQuery struct {
	_      gosql.Relation `rel:"posts"`
	Select struct {
		Posts []struct {
			UserId int    `sql:"u.id AS user_id"`
			Title  string `sql:"p.title"`
			Lang   string `sql:"'sk' AS meta_lang"`
		} `rel:"posts p"`
		Join struct {
			_ gosql.CrossJoin `sql:"users u"`
		}
		Where struct {
			UserId int `sql:"u.id"`
		}
		_     gosql.OrderBy `sql:"p.id"`
		Limit int
	}
	Result []int `sql:"id"`
}
