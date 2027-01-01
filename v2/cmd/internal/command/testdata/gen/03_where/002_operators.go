package where

type SelectOperatorsQuery struct {
	Ids   []int `rel:"posts.id p"`
	Where struct {
		MinViews int    `sql:"p.meta_views >="`
		Title    string `sql:"p.title ILIKE"`
		NotLang  string `sql:"p.meta_lang <>"`
		MaxWords int    `sql:"array_length(string_to_array(p.title, ' '), 1) <="`
	}
}
