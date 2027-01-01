package where

type SelectSlicesQuery struct {
	Ids   []int `rel:"users.id u"`
	Where struct {
		Ids       []int    `sql:"u.id = ANY"`
		NotEmails []string `sql:"u.email <> ALL"`
		Roles     []Role   `sql:"u.role = ANY($::text[]::role[])"`
	}
}
