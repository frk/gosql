package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/frk/compare"
)

func Test_Load(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, fileName)
	load := func(text string) (Config, error) {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return Load(dir, "")
	}
	equal := func(got, want Config) {
		t.Helper()
		if err := compare.Compare(got, want); err != nil {
			t.Error(err)
		}
	}

	// the file belongs to the root of the git project
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if c, err := Load(dir, ""); err != nil {
		t.Error(err)
	} else {
		equal(c, Default())
	}
	if c, err := load(""); err != nil {
		t.Error(err)
	} else {
		equal(c, Default())
	}

	c, err := load(`
database: postgres:///shop
driver: database/sql
packages:
  - ./app/...sql
output_file_name: "%_gosql.go"
quote_names: true
conn_type: example.com/app.Querier
methods:
  is_write: IsWrite
  is_read: IsRead
filter:
  key_tag: ""
  key_separator: "_"
  key_base_only: true
  parsers:
    - example.com/app/order.ParseStatus
error_handling:
  constructor: example.com/app/apperr.New
`)
	if err != nil {
		t.Fatal(err)
	}
	equal(c, Config{
		Database:       "postgres:///shop",
		Driver:         SQL,
		Packages:       []string{"./app/...sql"},
		Dir:            root,
		OutputFileName: "%_gosql.go",
		QuoteNames:     true,
		ConnType:       Ident{"example.com/app", "Querier"},
		Methods:        Methods{IsWrite: "IsWrite", IsRead: "IsRead"},
		Filter: Filter{
			KeySeparator: "_",
			KeyBaseOnly:  true,
			Parsers:      []Ident{{"example.com/app/order", "ParseStatus"}},
		},
		ErrorHandling: ErrorHandling{Constructor: Ident{"example.com/app/apperr", "New"}},
	})

	for text, want := range map[string]string{
		"error_handling:\n  constructor: New\n":           "line 2",
		"driver: pq\n":                                    "driver",
		"errors: x\n":                                     "errors",
		"output_file_name: x.txt\n":                       "output_file_name",
		"output_file_name: \"%.go\"\n":                    "output_file_name",
		"output_file_name: \"%%.go\"\n":                   "output_file_name",
		"output_file_name: gen/%.go\n":                    "output_file_name",
		"filter:\n  key_tag: a-b\n":                       "key_tag",
		"filter:\n  key_separator: \"/\"\n":               "key_separator",
		"methods:\n  is_write: is-write\n":                "is_write",
		"methods:\n  is_read: Exec\n":                     "is_read",
		"methods:\n  is_write: IsX\n  is_read: IsX\n":     "same name",
		"filter:\n  parsers:\n    - \"*example.com.X\"\n": "line 3",
	} {
		if _, err := load(text); err == nil || !strings.Contains(err.Error(), want) ||
			!strings.Contains(err.Error(), fileName) {
			t.Errorf("%q: unexpected error: %v", text, err)
		}
	}
	if _, err := Load(dir, filepath.Join(root, "none.yaml")); err == nil {
		t.Error("expected an error")
	}
}

func Test_OutputPath(t *testing.T) {
	for _, tt := range [][2]string{
		{"%.sql.go", "/a/user.sql.go"},
		{"_gosql.go", "/a/user_gosql.go"},
		{"zz_%.go", "/a/zz_user.go"},
	} {
		c := Config{OutputFileName: tt[0]}
		if got := c.OutputPath("/a/user.go"); got != tt[1] {
			t.Errorf("%s: got %q", tt[0], got)
		}
	}
}
