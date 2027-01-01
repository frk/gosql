package where

type SelectSingleRowQuery struct {
	User  *User `rel:"users u"`
	Where struct {
		Login string `sql:"lower($) IN (lower(u.email), lower(u.name))"`
		Roles []Role `sql:"u.role::text = ANY"`
	}
}
