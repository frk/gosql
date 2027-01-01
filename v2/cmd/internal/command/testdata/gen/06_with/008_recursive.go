package with

import (
	"github.com/frk/gosql/v2"
)

// SelectRecursiveQuery starts with one post and continues with those that
// follow it. It's RECURSIVE because the Union selects from the query itself.
type SelectRecursiveQuery struct {
	With struct {
		Thread struct {
			_ []struct {
				Id    int    `sql:"p.id"`
				Title string `sql:"p.title"`
				Depth int    `sql:"0 AS depth"`
			} `rel:"posts p"`
			Where struct {
				RootId int `sql:"p.id"`
			}
			UnionAll struct {
				_ []struct {
					Id    int    `sql:"p.id"`
					Title string `sql:"p.title"`
					Depth int    `sql:"t.depth + 1"`
				} `rel:"posts p"`
				Join struct {
					_ gosql.InnerJoin `sql:"thread t ON p.id = t.id + 1"`
				}
				Where struct {
					MaxDepth int `sql:"t.depth <"`
				}
			}
		} `sql:"thread"`
	}
	Posts []struct {
		Id    int    `sql:"id"`
		Title string `sql:"title"`
		Depth int    `sql:"depth"`
	} `rel:"thread t"`
	_ gosql.OrderBy `sql:"t.depth"`
}
