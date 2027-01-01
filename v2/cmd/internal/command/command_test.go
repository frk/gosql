package command

import (
	"context"
	stderrors "errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/frk/gosql/v2"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/custom"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/custom/app"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/custom/apperr"
	_ "github.com/frk/gosql/v2/cmd/internal/command/testdata/gen/01_select"
	_ "github.com/frk/gosql/v2/cmd/internal/command/testdata/gen/02_nested"
	_ "github.com/frk/gosql/v2/cmd/internal/command/testdata/gen/03_where"
	_ "github.com/frk/gosql/v2/cmd/internal/command/testdata/gen/04_clauses"
	_ "github.com/frk/gosql/v2/cmd/internal/command/testdata/gen/05_aggregates"
	_ "github.com/frk/gosql/v2/cmd/internal/command/testdata/gen/06_with"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/merge"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/ok"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/ok/model"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/quoted"
	"github.com/frk/gosql/v2/cmd/internal/config"
	"github.com/frk/gosql/v2/cmd/internal/errors"
	"github.com/frk/gosql/v2/cmd/internal/search"
	"github.com/frk/gosql/v2/cmd/internal/testdb"
	"github.com/frk/gosql/v2/filter"
	"github.com/frk/gosql/v2/pgxdb"

	"github.com/frk/compare"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var update = flag.Bool("update", false, "write the expected output")

var conn *pgx.Conn

func TestMain(m *testing.M) {
	flag.Parse()
	errors.NoColor = true

	c, stop, err := testdb.Start()
	if err != nil {
		log.Fatal(err)
	}
	conn = c
	code := m.Run()
	stop()
	os.Exit(code)
}

// serverVersion returns the major version of the server.
func serverVersion() int {
	version := conn.PgConn().ParameterStatus("server_version")
	major, _, _ := strings.Cut(version, ".")
	n, _ := strconv.Atoi(major)
	return n
}

// expect compares got with the content of the file.
func expect(t *testing.T, file string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := compare.Compare(string(got), string(want)); err != nil {
		t.Error(err)
	}
}

// testConfig returns the default config for the packages.
func testConfig(packages ...string) *config.Config {
	cfg := config.Default()
	cfg.Packages = packages
	return &cfg
}

func Test_generate(t *testing.T) {
	out, err := generate(context.Background(), conn, testConfig("testdata/ok"))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 21 {
		t.Fatalf("unexpected number of output files: %d", len(out))
	}
	for _, f := range out {
		expect(t, "testdata/ok/"+filepath.Base(f.path), f.code)
	}
}

// Test_generate_fixtures compares the output for the queries in testdata/gen,
// where each file has one query. Their packages are imported by
// this file, so that the tests don't compile if the output doesn't.
func Test_generate_fixtures(t *testing.T) {
	out, err := generate(context.Background(), conn, testConfig("./testdata/gen/..."))
	if err != nil {
		t.Fatal(err)
	}
	code := make(map[string][]byte)
	for _, f := range out {
		dir, name := filepath.Split(f.path)
		code[filepath.Join("testdata/gen", filepath.Base(dir), name)] = f.code
	}

	files, err := filepath.Glob("testdata/gen/*/[0-9]*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, ".sql.go") {
			continue
		}
		t.Run(filepath.Base(file), func(t *testing.T) {
			file := strings.TrimSuffix(file, ".go") + ".sql.go"
			if code[file] == nil {
				t.Fatal("no code was generated")
			}
			expect(t, file, code[file])
		})
	}
}

func Test_generate_errors(t *testing.T) {
	if serverVersion() != 17 {
		t.Skip("the messages of other versions are different")
	}
	for _, dir := range []string{"testdata/bad", "testdata/badmerge"} {
		_, err := generate(context.Background(), conn, testConfig(dir))
		if err == nil {
			t.Fatal("expected an error")
		}
		expect(t, dir+"/errors.txt", []byte(err.Error()+"\n"))
	}
}

const (
	appPath    = "github.com/frk/gosql/v2/cmd/internal/command/testdata/custom/app"
	apperrPath = "github.com/frk/gosql/v2/cmd/internal/command/testdata/custom/apperr"
)

func Test_generate_config(t *testing.T) {
	cfg := testConfig("testdata/custom")
	cfg.ConnType = config.Ident{PkgPath: appPath, Name: "Querier"}
	cfg.Methods = config.Methods{IsWrite: "IsWrite", IsRead: "IsRead"}
	cfg.Filter.KeyTag, cfg.Filter.KeySeparator = "db", "_"
	cfg.Filter.Parsers = []config.Ident{{PkgPath: appPath, Name: "ParseState"}}
	cfg.ErrorHandling.Constructor = config.Ident{PkgPath: apperrPath, Name: "New"}
	out, err := generate(context.Background(), conn, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range out {
		expect(t, "testdata/custom/"+filepath.Base(f.path), f.code)
	}

	for _, tt := range []struct {
		setting             string
		pkgPath, name, want string
	}{
		{"constructor", apperrPath, "Old", "there's no such function"},
		{"constructor", apperrPath, "Error", "there's no such function"},
		{"constructor", "errors", "New", "its type is func(text string) error"},
		{"constructor", "strconv", "quoteWith", "it's not exported"},
		{"constructor", "example.com/none", "New", "example.com/none"},
		{"conn", apperrPath, "Error", "doesn't have the methods"},
		{"conn", apperrPath, "New", "there's no such type"},
		{"parser", "strconv", "Itoa", "its type is func(i int) string"},
		{"parser", "slices", "Max", "generic"},
		{"parser", appPath, "ParseState", "there's already one"},
	} {
		cfg := *cfg
		id := config.Ident{PkgPath: tt.pkgPath, Name: tt.name}
		switch tt.setting {
		case "constructor":
			cfg.ErrorHandling.Constructor = id
		case "conn":
			cfg.ConnType = id
		case "parser":
			cfg.Filter.Parsers = append(slices.Clone(cfg.Filter.Parsers), id)
		}
		_, err := search.FindExternals(&cfg)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %s.%s: unexpected error: %v", tt.setting, tt.pkgPath, tt.name, err)
		}
	}
}

func Test_generate_quoted(t *testing.T) {
	cfg := testConfig("testdata/quoted")
	cfg.QuoteNames = true
	out, err := generate(context.Background(), conn, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range out {
		expect(t, "testdata/quoted/"+filepath.Base(f.path), f.code)
	}

	// none of the other queries needs its names unquoted
	cfg.Packages = []string{"testdata/ok"}
	if _, err := generate(context.Background(), conn, cfg); err != nil {
		t.Error(err)
	}
}

// Test_generate_packages checks which of the files are generated.
func Test_generate_packages(t *testing.T) {
	for _, tt := range []struct {
		packages []string
		want     []string
	}{
		{[]string{"testdata/ok/filter.go"}, []string{"filter.sql.go"}},
		{[]string{"testdata/ok/raw.go", "./testdata/ok/join.go"}, []string{"join.sql.go", "raw.sql.go"}},
		{[]string{"testdata/ok/model"}, nil},
		{[]string{"../quer..."}, nil},
		{[]string{"testdata/custom", "testdata/custom/custom.go"}, []string{"custom.sql.go", "method.sql.go"}},
	} {
		out, err := generate(context.Background(), conn, testConfig(tt.packages...))
		if err != nil {
			t.Errorf("%q: %v", tt.packages, err)
			continue
		}
		var got []string
		for _, f := range out {
			got = append(got, filepath.Base(f.path))
			if filepath.Base(filepath.Dir(f.path)) == "ok" {
				expect(t, "testdata/ok/"+filepath.Base(f.path), f.code)
			}
		}
		if err := compare.Compare(got, tt.want); err != nil {
			t.Errorf("%q: %v", tt.packages, err)
		}
	}
	for _, p := range []string{"testdata/ok/none.go", "./testdata/none/..."} {
		if _, err := generate(context.Background(), conn, testConfig(p)); err == nil {
			t.Errorf("%q: expected an error", p)
		}
	}
}

func Test_generate_merge(t *testing.T) {
	out, err := generate(context.Background(), conn, testConfig("testdata/merge"))
	if serverVersion() < 17 {
		if err == nil || !strings.Contains(err.Error(), "needs Postgres 17") {
			t.Errorf("unexpected error: %v", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range out {
		expect(t, "testdata/merge/"+filepath.Base(f.path), f.code)
	}
}

// Test_exec executes the code generated for queries with one row.
func Test_exec(t *testing.T) {
	ctx := context.Background()

	q1 := new(ok.SelectUserQuery)
	q1.Where.Id = 2
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if u := q1.User; u.Id != 2 || u.Email != "d@e.f" || u.Name != "" ||
		u.Role != "member" || u.Label != "d@e.f" || u.CreatedAt.IsZero() {
		t.Errorf("unexpected user: %+v", u)
	}

	q2 := new(ok.SelectUserQuery)
	if err := q2.Exec(ctx, conn); !stderrors.Is(err, pgx.ErrNoRows) || q2.User != nil {
		t.Errorf("unexpected result: %v, %v", err, q2.User)
	}

	q3 := new(ok.SelectUserByConditionsQuery)
	q3.Where.CreatedAfter = time.Now().Add(-time.Hour)
	q3.Where.MaxAge = time.Hour
	q3.Where.Email = strings.ToUpper("a@b.c")
	q3.Where.NameOrEmail = "Ann"
	q3.Where.Ids = []int{1, 2}
	if err := q3.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if u := q3.User; u.Id != 1 || *u.Name != "Ann" {
		t.Errorf("unexpected user: %+v", u)
	}

	q4 := new(ok.SelectUserIdQuery)
	q4.Where.Email = "d@e.f"
	if err := q4.Exec(ctx, conn); err != nil || q4.Id != 2 {
		t.Errorf("unexpected result: %v, %v", err, q4.Id)
	}

	q5 := new(ok.SelectUserNameQuery)
	q5.Where.Id = 2
	if err := q5.Exec(ctx, conn); err != nil || q5.Name != nil {
		t.Errorf("unexpected result: %v, %v", err, q5.Name)
	}
}

type accountIterator struct {
	emails []string
	err    error
}

func (it *accountIterator) NextAccount(a *model.Account) error {
	it.emails = append(it.emails, a.Email)
	return it.err
}

// Test_exec_many executes the code generated for queries with many rows.
func Test_exec_many(t *testing.T) {
	ctx := context.Background()

	q1 := new(ok.SelectUsersQuery)
	for range 2 { // the rows of the first run must not be kept
		if err := q1.Exec(ctx, conn); err != nil {
			t.Fatal(err)
		}
	}
	if len(q1.Users) != 2 || q1.Users[0].Email != "a@b.c" || q1.Users[1].Email != "d@e.f" {
		t.Errorf("unexpected users: %+v", q1.Users)
	}

	q2 := new(ok.SelectUsersByIdQuery)
	q2.Where.Id = 2
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if len(q2.Users) != 1 || q2.Users[0].Id != 2 || q2.Users[0].Name != nil {
		t.Errorf("unexpected users: %+v", q2.Users)
	}

	it := new(accountIterator)
	q3 := &ok.SelectAccountIteratorQuery{Iter: it}
	if err := q3.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if err := compare.Compare(it.emails, []string{"a@b.c", "d@e.f"}); err != nil {
		t.Error(err)
	}

	// an error of the iterator stops the iteration, and is returned
	it = &accountIterator{err: io.EOF}
	q3.Iter = it
	if err := q3.Exec(ctx, conn); err != io.EOF || len(it.emails) != 1 {
		t.Errorf("unexpected result: %v, %v", err, it.emails)
	}

	q4 := new(ok.SelectUserIdsQuery)
	if err := q4.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if err := compare.Compare(q4.Ids, []int{1, 2}); err != nil {
		t.Error(err)
	}

	var emails []string
	q5 := new(ok.SelectUserEmailFuncQuery)
	q5.Func = func(email string) error {
		emails = append(emails, email)
		return nil
	}
	if err := q5.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if err := compare.Compare(emails, []string{"a@b.c", "d@e.f"}); err != nil {
		t.Error(err)
	}
}

// Test_exec_where executes the code generated for the different conditions.
func Test_exec_where(t *testing.T) {
	ctx := context.Background()
	expectIds := func(ids []int, want ...int) {
		t.Helper()
		if err := compare.Compare(ids, want); err != nil {
			t.Error(err)
		}
	}

	q1 := new(ok.SelectWhereColumnQuery)
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q1.Ids, 2)

	q2 := new(ok.SelectWhereNestedQuery)
	q2.Where.MinId = 1
	q2.Where.And.Email = "d@e.f"
	q2.Where.And.Or.Name = "Ann"
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q2.Ids, 1, 2)

	q2.Where.MinId = 2 // applies to both sides of the OR
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q2.Ids, 2)

	q3 := new(ok.SelectWhereOrQuery)
	q3.Where.Email = "d@e.f"
	q3.Where.Name = "Ann"
	if err := q3.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q3.Ids, 1, 2)

	q4 := new(ok.SelectWhereBetweenQuery)
	q4.Where.CreatedAt.From = time.Now().Add(-time.Hour)
	q4.Where.CreatedAt.To = time.Now().Add(time.Hour)
	q4.Where.MaxId = 1
	if err := q4.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q4.Ids, 1)
}

// Test_exec_join executes the code generated for joins and nested records.
func Test_exec_join(t *testing.T) {
	ctx := context.Background()

	q1 := new(ok.SelectJoinsQuery)
	q1.Where.Title = "Two"
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if err := compare.Compare(q1.Ids, []int{1, 1}); err != nil {
		t.Error(err)
	}

	q2 := new(ok.SelectOuterJoinQuery)
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if r := q2.Rows; len(r) != 3 || *r[1].Title != "Two" || r[1].Lang != "en" ||
		r[2].Email != "d@e.f" || r[2].Title != nil || r[2].Lang != "" {
		t.Errorf("unexpected rows: %+v", r)
	}

	q3 := new(ok.SelectNestedQuery)
	if err := q3.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if p := q3.Posts; len(p) != 2 || p[1].Title != "Two" ||
		p[1].Meta.Lang != "en" || p[1].User.Email != "a@b.c" {
		t.Errorf("unexpected posts: %+v", p)
	}

	q4 := new(ok.SelectNestedOneQuery)
	if err := q4.Exec(ctx, conn); !stderrors.Is(err, pgx.ErrNoRows) || q4.Post.Meta != nil {
		t.Errorf("unexpected result: %v, %+v", err, q4.Post)
	}
	q4.Where.Id = 1
	if err := q4.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if p := q4.Post; p.Title != "One" || p.Meta.Lang != "en" {
		t.Errorf("unexpected post: %+v", p)
	}
}

// Test_exec_optional executes the code generated
// for nested records whose rows can be missing.
func Test_exec_optional(t *testing.T) {
	ctx := context.Background()

	q := new(ok.SelectOptionalQuery)
	if err := q.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if len(q.Users) != 2 {
		t.Fatalf("unexpected number of users: %d", len(q.Users))
	}
	if p := q.Users[1].Post; p == nil || p.Title != "One" || p.Summary != "one" ||
		p.Meta.Lang != "en" || p.Author == nil || p.Author.Email != "a@b.c" {
		t.Errorf("unexpected post: %+v", p)
	}
	if p := q.Users[0].Post; p != nil {
		t.Errorf("unexpected post: %+v", p)
	}

	q2 := new(ok.SelectOptionalOneQuery)
	if err := q2.Exec(ctx, conn); !stderrors.Is(err, pgx.ErrNoRows) {
		t.Errorf("unexpected error: %v", err)
	}
	q2.Where.Id = 1
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if p := q2.Row.Post; p == nil || p.Title != "One" || p.Meta.Lang != "en" {
		t.Errorf("unexpected post: %+v", p)
	}
	q2.Where.Id = 2
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if q2.Row.Email != "d@e.f" || q2.Row.Post != nil {
		t.Errorf("unexpected row: %+v", q2.Row)
	}

	// an error can follow the first row
	row := conn.QueryRow(ctx, lateErrorSQL)
	err := row.Scan(pgxdb.ScanFunc(func(rows pgx.Rows) error { return nil }))
	if err == nil || !strings.Contains(err.Error(), "division by zero") {
		t.Errorf("unexpected error: %v", err)
	}
}

// lateErrorSQL is a query whose first row is returned before it fails.
const lateErrorSQL = `SELECT 1 / (2 - i) FROM generate_series(1, 2) i`

// Test_exec_limit executes the code generated for ORDER BY, LIMIT and OFFSET.
func Test_exec_limit(t *testing.T) {
	ctx := context.Background()
	expectIds := func(ids []int, want ...int) {
		t.Helper()
		if err := compare.Compare(ids, want); err != nil {
			t.Error(err)
		}
	}

	q1 := new(ok.SelectLimitDirectiveQuery)
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q1.Ids, 2)

	q2 := new(ok.SelectLimitFieldQuery)
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q2.Ids, 1, 2) // no limit

	q2.Limit = 1
	q2.Offset = new(int64(1))
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q2.Ids, 2)

	q3 := new(ok.SelectLimitDefaultQuery)
	if err := q3.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	expectIds(q3.Ids, 2) // the defaults
}

// Test_exec_aggregate executes the code generated for Count and Exists.
func Test_exec_aggregate(t *testing.T) {
	ctx := context.Background()

	q1 := new(ok.SelectCountQuery)
	if err := q1.Exec(ctx, conn); err != nil || q1.Count != 2 {
		t.Errorf("unexpected result: %v, %d", err, q1.Count)
	}

	q2 := new(ok.SelectCountJoinQuery)
	for id, want := range map[int]int64{1: 2, 2: 0} {
		q2.Where.Id = id
		if err := q2.Exec(ctx, conn); err != nil || q2.Count != want {
			t.Errorf("unexpected result: %v, %d", err, q2.Count)
		}
	}

	q3 := new(ok.SelectExistsQuery)
	q4 := new(ok.SelectNotExistsQuery)
	for email, want := range map[string]bool{"a@b.c": true, "x@y.z": false} {
		q3.Where.Email = email
		if err := q3.Exec(ctx, conn); err != nil || q3.Exists != want {
			t.Errorf("unexpected result: %v, %t", err, q3.Exists)
		}
		q4.Where.Email = email
		if err := q4.Exec(ctx, conn); err != nil || q4.NotExists == want {
			t.Errorf("unexpected result: %v, %t", err, q4.NotExists)
		}
	}
}

// Test_exec_clauses executes the code generated for the other clauses.
func Test_exec_clauses(t *testing.T) {
	ctx := context.Background()
	expect := func(err error, got, want any) {
		t.Helper()
		if err != nil {
			t.Error(err)
		} else if err := compare.Compare(got, want); err != nil {
			t.Error(err)
		}
	}

	q1 := new(ok.SelectGroupByQuery)
	err := q1.Exec(ctx, conn)
	expect(err, len(q1.Counts), 2)
	q1.Having.MinPosts = 1
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if c := q1.Counts; len(c) != 1 || c[0].Email != "a@b.c" || c[0].Posts != 2 || c[0].Ones != 1 {
		t.Errorf("unexpected counts: %+v", c)
	}

	q2 := new(ok.SelectWindowQuery)
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if p := q2.Posts; len(p) != 2 || p[0].Rank != 2 || p[1].Rank != 1 || p[0].Sum != 1 || p[1].Sum != 3 {
		t.Errorf("unexpected posts: %+v", p)
	}

	q3 := new(ok.SelectDistinctQuery)
	err = q3.Exec(ctx, conn)
	expect(err, q3.UserIds, []int{1})

	q4 := new(ok.SelectDistinctOnQuery)
	if err := q4.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if p := q4.Posts; len(p) != 1 || p[0].Title != "Two" {
		t.Errorf("unexpected posts: %+v", p)
	}

	q5 := new(ok.SelectForQuery)
	q5.Where.Title = "Two"
	err = q5.Exec(ctx, conn)
	expect(err, q5.Id, 2)

	q6 := new(ok.SelectExistsHavingQuery)
	q6.Having.MinPosts = 3
	err = q6.Exec(ctx, conn)
	expect(err, q6.Exists, false)
}

// Test_exec_with executes the code
// generated for With and for the set operations.
func Test_exec_with(t *testing.T) {
	ctx := context.Background()

	q1 := new(ok.SelectWithQuery)
	q1.With.Member.Where.Domain = "b.c"
	q1.With.Thread.Where.RootId = 1
	q1.With.Thread.UnionAll.Where.MaxDepth = 5
	q1.With.Stats.Having.MinPosts = 2
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if m := q1.Members; len(m) != 1 || m[0].Name != "Ann" || m[0].Stats == nil || m[0].Stats.Posts != 2 {
		t.Errorf("unexpected members: %+v", m)
	}
	q1.With.Thread.UnionAll.Where.MaxDepth = 0
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if m := q1.Members; len(m) != 1 || m[0].Stats != nil {
		t.Errorf("unexpected members: %+v", m)
	}

	q2 := new(ok.SelectWithNestedQuery)
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if r := q2.Rows; len(r) != 2 || r[0].HasNoPosts {
		t.Errorf("unexpected rows: %+v", r)
	}

	q3 := new(ok.SelectUnionQuery)
	q3.Where.Email = "a@b.c"
	q3.UnionAll.Where.UserId = 1
	q3.Except.Where.Title = "Three"
	for limit, want := range map[int][]string{
		0: {"One", "Two", "d@e.f", "a@b.c"},
		1: {"Two", "d@e.f", "a@b.c"},
	} {
		q3.UnionAll.Limit = limit
		if err := q3.Exec(ctx, conn); err != nil {
			t.Fatal(err)
		}
		slices.Sort(q3.Names)
		slices.Sort(want)
		if err := compare.Compare(q3.Names, want); err != nil {
			t.Error(err)
		}
	}

	q4 := new(ok.SelectUnionOptionalQuery)
	if err := q4.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if r := q4.Rows; len(r) != 4 || r[0].Post == nil || r[1].Post == nil ||
		r[1].Post.Title != "Two" || r[2].Post != nil || r[3].Post != nil {
		t.Errorf("unexpected rows: %+v", r)
	}
}

// Test_exec_subquery executes the code generated
// for joins with conditions and for subqueries.
func Test_exec_subquery(t *testing.T) {
	ctx := context.Background()

	q1 := new(ok.SelectFeedQuery)
	q1.Join.LastPost.Where.Langs = []string{"en"}
	q1.Join.Stats.On.MinPosts = 2
	q1.Where.Domain = "b.c"
	q1.Where.Audience.Writers.Where.MinId = 2
	q1.Where.Audience.Writers.Where.Exists.Where.Name = "Ann"
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if u := q1.Users; len(u) != 1 || u[0].LastPost == nil || u[0].LastPost.Title != "Two" ||
		u[0].Stats == nil || u[0].Stats.Posts != 2 || *u[0].FirstTitle != "One" {
		t.Errorf("unexpected users: %+v", u)
	}

	// the other user has no posts, the email is needed to get it
	q1.Where.Domain = "e.f"
	if err := q1.Exec(ctx, conn); err != nil || len(q1.Users) != 0 {
		t.Errorf("unexpected result: %v, %+v", err, q1.Users)
	}
	q1.Where.Audience.Email = "d@e.f"
	if err := q1.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if u := q1.Users; len(u) != 1 || u[0].LastPost != nil || u[0].Stats != nil || u[0].FirstTitle != nil {
		t.Errorf("unexpected users: %+v", u)
	}

	q1.Where.Domain = "b.c"
	q1.Where.NotExists.Where.Titles = []string{"One"}
	if err := q1.Exec(ctx, conn); err != nil || len(q1.Users) != 0 {
		t.Errorf("unexpected result: %v, %+v", err, q1.Users)
	}

	q2 := new(ok.SelectAboveAverageQuery)
	if err := q2.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if u := q2.Users; len(u) != 1 || u[0].Id != 1 {
		t.Errorf("unexpected users: %+v", u)
	}
}

// Test_exec_insert executes the code generated for INSERT. The
// rows are rolled back, other tests depend on the original ones.
func Test_exec_relation(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	q1 := new(ok.SelectRelationQuery)
	q1.With.Active.Where.MinId = 1
	q1.Join.Numbers.Args.Start = 7
	q1.Join.Numbers.Args.Stop = 7
	if err := q1.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if u := q1.Users; len(u) != 2 || *u[0].Name != "Ann" || u[0].LastPost == nil ||
		u[0].LastPost.Title != "Two" || u[0].Number != 7 || u[1].LastPost != nil {
		t.Errorf("unexpected users: %+v", u)
	}

	q2 := new(ok.UpdateRelationQuery)
	q2.From.Posts.Where.PostId = 2
	if err := q2.Exec(ctx, tx); err != nil || q2.RowsAffected != 1 {
		t.Fatalf("unexpected result: %v, %d", err, q2.RowsAffected)
	}
	if err := q1.Exec(ctx, tx); err != nil || *q1.Users[0].Name != "Two" {
		t.Errorf("unexpected result: %v, %+v", err, q1.Users)
	}
}

func Test_exec_insert(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	q1 := new(ok.InsertMemberQuery)
	q1.Member = &ok.Member{Email: "1"}
	if err := q1.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	var isNull bool
	row := tx.QueryRow(ctx, `SELECT name IS NULL FROM users WHERE email = '1'`)
	if err := row.Scan(&isNull); err != nil || !isNull {
		t.Errorf("unexpected name: %v, %t", err, isNull)
	}

	q2 := new(ok.InsertMemberReturnQuery)
	q2.Member = &ok.Member{Email: "b", Name: "Bob"}
	if err := q2.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if m := q2.Member; m.Id == 0 || m.Name != "Bob" || m.Label != "B" || m.CreatedAt.IsZero() {
		t.Errorf("unexpected member: %+v", m)
	}

	q3 := new(ok.InsertMemberReturnAllQuery)
	q3.Member = ok.Member{Email: "3"}
	if err := q3.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if m := q3.Member; m.Id == 0 || m.Email != "3" || m.Label != "3" || m.CreatedAt.IsZero() {
		t.Errorf("unexpected member: %+v", m)
	}

	q4 := new(ok.InsertMemberResultQuery)
	q4.Member = &ok.Member{Email: "4", Name: "Dan"}
	if err := q4.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if m := q4.Result; q4.Member.Id != 0 || m.Id == 0 || m.Name != "Dan" {
		t.Errorf("unexpected members: %+v, %+v", q4.Member, m)
	}

	q5 := new(ok.InsertEmailQuery)
	q5.Email = "5"
	if err := q5.Exec(ctx, tx); err != nil || q5.Result != nil {
		t.Errorf("unexpected result: %v, %v", err, q5.Result)
	}

	q6 := new(ok.InsertPostQuery)
	q6.Post.UserId = 2
	q6.Post.Meta.Lang = "sk"
	if err := q6.Exec(ctx, tx); err != nil || q6.Result == 0 {
		t.Errorf("unexpected result: %v, %d", err, q6.Result)
	}

	q7 := new(ok.InsertNestedQuery)
	q7.User.Email = "7"
	if err := q7.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if u := q7.User; u.Id == 0 || u.Role != "member" || u.Profile == nil {
		t.Errorf("unexpected user: %+v", u)
	}
	q7.User.Email = "8"
	q7.User.Profile.Name = "Eve"
	if err := q7.Exec(ctx, tx); err != nil || q7.User.Profile.Name != "Eve" {
		t.Errorf("unexpected result: %v, %+v", err, q7.User)
	}
}

// Test_exec_insert_many executes the code generated
// for INSERT of many rows, of a query, and with ON CONFLICT.
func Test_exec_insert_many(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	q1 := new(ok.InsertMembersQuery)
	if err := q1.Exec(ctx, tx); err != nil { // no rows
		t.Error(err)
	}
	q1.Members = []*ok.Member{{Email: "1a", Name: "A"}, {Email: "1b"}, {Email: "1c"}}
	if err := q1.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	for _, m := range q1.Members {
		var email string
		row := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, m.Id)
		if err := row.Scan(&email); err != nil || email != m.Email || m.CreatedAt.IsZero() {
			t.Errorf("unexpected member: %v, %q, %+v", err, email, m)
		}
	}

	// 2 columns, so this is 1 row too many
	members := make([]ok.Member, 65535/2+1)
	q1.Members = nil
	for i := range members {
		members[i].Email = "many" + strconv.Itoa(i)
		q1.Members = append(q1.Members, &members[i])
	}
	if err := q1.Exec(ctx, tx); !stderrors.Is(err, gosql.ErrTooManyParams) {
		t.Errorf("unexpected error: %v", err)
	}
	q2 := new(ok.InsertMembersUnnestQuery)
	q2.Members = members
	if err := q2.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	last := q2.Members[len(members)-1]
	var email string
	row := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, last.Id)
	if err := row.Scan(&email); err != nil || email != last.Email {
		t.Errorf("unexpected member: %v, %q, %+v", err, email, last)
	}

	q3 := new(ok.InsertEmailsQuery)
	q3.Emails = []string{"3a", "3b"}
	if err := q3.Exec(ctx, tx); err != nil || len(q3.Result) != 2 {
		t.Errorf("unexpected result: %v, %v", err, q3.Result)
	}
	q3.Emails = nil
	if err := q3.Exec(ctx, tx); err != nil || len(q3.Result) != 0 {
		t.Errorf("unexpected result: %v, %v", err, q3.Result)
	}

	// a@b.c has posts and is updated, d@e.f has none and is skipped
	name, later := "Zed", time.Now().Add(time.Hour)
	users := []*ok.UserImport{
		{Role: "admin", Email: "a@b.c", CreatedAt: later},
		{Role: "admin", Email: "d@e.f", CreatedAt: later},
		{Role: "admin", Email: "4", CreatedAt: later, Profile: &ok.Profile{Name: &name}},
	}
	q4 := new(ok.InsertUpsertQuery)
	q4.Users = users
	q4.OnConflict.Set.Suffix = "!"
	q4.OnConflict.Where.Exists.Where.MinId = 1
	if err := q4.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if r := q4.Result; len(r) != 2 || r[0].Id != 1 || *r[0].Name != "Ann!" || *r[1].Name != "Zed" {
		t.Errorf("unexpected result: %+v", r)
	}

	q5 := new(ok.InsertUpsertUnnestQuery)
	q5.Users = users[1:]
	q5.OnConflict.Set.Id = 1000000
	if err := q5.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	var role string
	row = tx.QueryRow(ctx, `SELECT role FROM users WHERE id = 1000002 AND email = 'd@e.f'`)
	if err := row.Scan(&role); err != nil || role != "admin" {
		t.Errorf("unexpected user: %v, %q", err, role)
	}

	q6 := new(ok.InsertDoNothingQuery)
	q6.Member.Email = "a@b.c"
	if err := q6.Exec(ctx, tx); !stderrors.Is(err, pgx.ErrNoRows) {
		t.Errorf("unexpected error: %v", err)
	}
	q6.Member.Email = "6"
	if err := q6.Exec(ctx, tx); err != nil || q6.Member.Id == 0 {
		t.Errorf("unexpected result: %v, %+v", err, q6.Member)
	}

	q7 := new(ok.InsertSelectQuery)
	q7.Select.Where.UserId = 1
	if err := q7.Exec(ctx, tx); err != nil || len(q7.Result) != 2 {
		t.Errorf("unexpected result: %v, %v", err, q7.Result)
	}
}

// Test_exec_update executes the code generated for UPDATE.
func Test_exec_update(t *testing.T) {
	ctx := context.Background()

	// begin starts a transaction in which the two users were created at the
	// same time. It also returns a function that reads a column of a user.
	created := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
	begin := func(t *testing.T) (pgx.Tx, func(column string, id int) string) {
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { tx.Rollback(ctx) })
		if _, err := tx.Exec(ctx, `UPDATE users SET created_at = $1`, created); err != nil {
			t.Fatal(err)
		}
		return tx, func(column string, id int) (value string) {
			row := tx.QueryRow(ctx, `SELECT COALESCE(`+column+`::text, 'NULL') FROM users WHERE id = $1`, id)
			if err := row.Scan(&value); err != nil {
				t.Error(err)
			}
			return value
		}
	}

	t.Run("key", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.UpdateMemberQuery)
		q.Member = &ok.Member{Id: 1, Email: "new"}
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 1 {
			t.Fatalf("unexpected result: %v, %d", err, q.RowsAffected)
		}
		if read("email", 1) != "new" || read("name", 1) != "NULL" || read("email", 2) != "d@e.f" {
			t.Error("unexpected users")
		}
		q.Member.Id = 99
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 0 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
	})

	t.Run("condition", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.UpdateMemberCheckedQuery)
		q.Member = &ok.Member{Id: 1, Email: "new"}
		q.Where.CreatedAt = created.Add(time.Second)
		if err := q.Exec(ctx, tx); !stderrors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("unexpected error: %v", err)
		}
		// the OR must not make it update the other user
		q.Where.CreatedAt = created
		q.Where.Or.Email = "d@e.f"
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if !q.Member.CreatedAt.Equal(created.AddDate(0, 0, 1)) || q.Member.Label != "NEW" || read("email", 2) != "d@e.f" {
			t.Errorf("unexpected member: %+v", q.Member)
		}
	})

	t.Run("other key", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.UpdateByEmailQuery)
		q.User.Email = "a@b.c"
		if err := q.Exec(ctx, tx); err != nil || q.User.Id != 1 || read("name", 1) != "NULL" {
			t.Errorf("unexpected result: %v, %+v", err, q.User)
		}
	})

	t.Run("many", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.UpdateMembersQuery)
		q.Where.Domain = "f"
		q.Members = []*ok.MemberUpdate{
			{Id: 1, Name: "x", Role: "admin", CreatedAt: created}, // not in the domain
			{Id: 99, Role: "admin", CreatedAt: created},
			{Id: 2, Name: "Dan", Role: "admin", CreatedAt: created},
		}
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if !q.Members[0].CreatedAt.Equal(created) || !q.Members[2].CreatedAt.Equal(created.AddDate(0, 0, 1)) {
			t.Errorf("unexpected members: %+v, %+v", q.Members[0], q.Members[2])
		}
		if read("name", 1) != "Ann" || read("name", 2) != "Dan" || read("role", 2) != "admin" {
			t.Error("unexpected users")
		}
		q.Members = make([]*ok.MemberUpdate, 65535/4+1)
		if err := q.Exec(ctx, tx); !stderrors.Is(err, gosql.ErrTooManyParams) {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("unnest", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.UpdateMembersUnnestQuery)
		q.Members = []ok.MemberUpdate{{Id: 2, Name: "x", Role: "admin"}, {Id: 1, Name: "y", Role: "admin"}}
		q.Where.Exists.Where.MinId = 2
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 1 || read("name", 1) != "y" {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
		q.Members = nil
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 0 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
	})

	t.Run("from", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.UpdateFromQuery)
		q.Set.Suffix = "!"
		q.From.Stats.Query.Where.Lang = "en"
		q.Where.PostId = 1
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if r := q.Result; len(r) != 1 || *r[0].Name != "Two" || r[0].Title != "One" || read("email", 1) != "a@b.c!" {
			t.Errorf("unexpected result: %+v", r)
		}

		q2 := new(ok.UpdateFromSubqueryQuery)
		q2.Members = []ok.MemberUpdate{{Id: 1, Role: "admin"}, {Id: 2, Role: "admin"}}
		if err := q2.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if err := compare.Compare(q2.Result, []int{1}); err != nil {
			t.Error(err)
		}
	})

	t.Run("all", func(t *testing.T) {
		tx, _ := begin(t)
		q := new(ok.UpdateAllQuery)
		q.Role = "admin"
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 2 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
	})
}

// Test_exec_delete executes the code generated for DELETE.
func Test_exec_delete(t *testing.T) {
	ctx := context.Background()

	// begin starts a transaction, and also
	// returns a function that counts the posts.
	begin := func(t *testing.T) (pgx.Tx, func() int) {
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { tx.Rollback(ctx) })
		return tx, func() (count int) {
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM posts`).Scan(&count); err != nil {
				t.Error(err)
			}
			return count
		}
	}

	t.Run("key", func(t *testing.T) {
		tx, count := begin(t)
		q := new(ok.DeletePostQuery)
		q.Id = 1
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 1 || count() != 1 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 0 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
	})

	t.Run("return", func(t *testing.T) {
		tx, count := begin(t)
		q := new(ok.DeletePostReturnQuery)
		q.Post = &ok.PostKey{Id: 2}
		q.Using.Same.On.Email = "d@e.f"
		q.Where.Lang = "en"
		q.Where.Or.Views = -1 // true for all of the posts
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if *q.Post != (ok.PostKey{Id: 2, UserId: 1, Title: "Two"}) || count() != 1 {
			t.Errorf("unexpected post: %+v", q.Post)
		}
		if err := q.Exec(ctx, tx); !stderrors.Is(err, pgx.ErrNoRows) {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("many", func(t *testing.T) {
		tx, count := begin(t)
		q := new(ok.DeletePostsQuery)
		q.Posts = []*ok.PostKey{
			{UserId: 2, Title: "One"},
			{UserId: 1, Title: "Two"},
			{UserId: 1, Title: "One"},
		}
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if q.Posts[0].Id != 0 || q.Posts[1].Id != 2 || q.Posts[2].Id != 1 || count() != 0 {
			t.Errorf("unexpected posts: %+v, %+v, %+v", q.Posts[0], q.Posts[1], q.Posts[2])
		}
		q.Posts = nil
		if err := q.Exec(ctx, tx); err != nil {
			t.Error(err)
		}
	})

	t.Run("unnest", func(t *testing.T) {
		tx, count := begin(t)
		q := new(ok.DeletePostIdsQuery)
		q.Ids = []int{2, 99}
		q.Where.Email = "a@b.c"
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if len(q.Result) != 1 || q.Result[0].Title != "Two" || count() != 1 {
			t.Errorf("unexpected result: %+v", q.Result)
		}
		// nothing to delete must not delete everything
		q.Ids = nil
		if err := q.Exec(ctx, tx); err != nil || q.Result != nil || count() != 1 {
			t.Errorf("unexpected result: %v, %+v", err, q.Result)
		}
	})

	t.Run("using", func(t *testing.T) {
		tx, _ := begin(t)
		q := new(ok.DeleteUsersWithoutPostsQuery)
		q.Using.Counts.Where.Role = "member"
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if err := compare.Compare(q.Result, []string{"d@e.f"}); err != nil {
			t.Error(err)
		}
	})

	t.Run("all", func(t *testing.T) {
		tx, count := begin(t)
		q := new(ok.DeleteAllPostsQuery)
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 2 || count() != 0 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
	})
}

// Test_exec_with_write executes the code generated for queries that write
// in With, and for those of INSERT that have Set, From or Where.
func Test_exec_with_write(t *testing.T) {
	ctx := context.Background()

	// begin starts a transaction, and also returns
	// a function that reads the result of a query as text.
	begin := func(t *testing.T) (pgx.Tx, func(sql string) string) {
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { tx.Rollback(ctx) })
		return tx, func(sql string) (value string) {
			if err := tx.QueryRow(ctx, `SELECT COALESCE((`+sql+`)::text, 'NULL')`).Scan(&value); err != nil {
				t.Error(err)
			}
			return value
		}
	}
	const titles = `SELECT string_agg(user_id || ' ' || title, ', ' ORDER BY user_id, title) FROM posts`

	t.Run("parent and children", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.SelectNewUserQuery)
		q.With.InsertUser.User = &ok.UserImport{Role: "admin", Email: "new"}
		q.With.InsertPosts.Posts = []*ok.NewPost{
			{Title: "a", Lang: "en", Views: 5},
			{Title: "b", Lang: "en", Views: 1}, // not enough views
			{Title: "c", Lang: "de", Views: 7},
		}
		q.With.InsertPosts.Set.Prefix = "x-"
		q.With.InsertPosts.Where.MinViews = 5
		q.With.UpdateOthers.Where.Name = "Ann"
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if q.User.Email != "new" || q.User.Posts != 2 {
			t.Errorf("unexpected user: %+v", q.User)
		}
		got := read(`SELECT string_agg(p.title || p.meta_lang || p.meta_views, ' ' ORDER BY p.title)
			FROM posts p JOIN users u ON u.id = p.user_id WHERE u.email = 'new'`)
		if got != "x-aen5 x-cde7" || read(`SELECT name FROM users WHERE id = 1`) != "has 2" {
			t.Errorf("unexpected rows: %s", got)
		}

		// without children the rest is still written
		q.With.InsertUser.User = &ok.UserImport{Role: "admin", Email: "new2", Profile: new(ok.Profile)}
		q.With.InsertPosts.Posts = nil
		if err := q.Exec(ctx, tx); err != nil || q.User.Email != "new2" || q.User.Posts != 0 {
			t.Errorf("unexpected result: %v, %+v", err, q.User)
		}
	})

	t.Run("move", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.InsertMovedPostsQuery)
		q.With.Old.Where.MaxId = 1
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 1 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
		if got := read(titles); got != "1 Two, 2 One" {
			t.Errorf("unexpected posts: %s", got)
		}
	})

	t.Run("two slices", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.UpdateManyWithQuery)
		q.With.DeletePosts.Ids = []int{2, 99}
		q.Members = []ok.MemberUpdate{{Id: 2, Name: "x", Role: "admin"}, {Id: 1, Name: "y", Role: "admin"}}
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if err := compare.Compare(q.Result, []int{1}); err != nil {
			t.Error(err)
		}
		if got := read(titles); got != "1 One" || read(`SELECT name FROM users WHERE id = 1`) != "y" {
			t.Errorf("unexpected posts: %s", got)
		}

		// the query in With is executed even if there's nothing to update
		q.With.DeletePosts.Ids = []int{1}
		q.Members = nil
		if err := q.Exec(ctx, tx); err != nil || q.Result != nil || read(titles) != "NULL" {
			t.Errorf("unexpected result: %v, %v", err, q.Result)
		}
	})

	t.Run("insert from", func(t *testing.T) {
		tx, read := begin(t)
		q := new(ok.InsertPostsFromQuery)
		q.Posts = []*ok.NewPost{{Title: "a", Lang: "en"}, {Title: "b", Lang: "en"}}
		q.Where.Email = "d@e.f"
		if err := q.Exec(ctx, tx); err != nil || len(q.Result) != 2 {
			t.Fatalf("unexpected result: %v, %v", err, q.Result)
		}
		if got := read(titles); got != "1 One, 1 Two, 2 a, 2 b" {
			t.Errorf("unexpected posts: %s", got)
		}

		q2 := new(ok.InsertPostsWithQuery)
		q2.Posts = []*ok.NewPost{{Title: "c", Lang: "en"}}
		q2.With.Author.Where.Email = "a@b.c"
		if err := q2.Exec(ctx, tx); err != nil || q2.RowsAffected != 1 {
			t.Errorf("unexpected result: %v, %d", err, q2.RowsAffected)
		}
	})

	t.Run("insert if new", func(t *testing.T) {
		tx, _ := begin(t)
		q := new(ok.InsertUserIfNewQuery)
		q.Email = "x"
		q.Where.NotExists.Where.Name = "Ann"
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 0 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
		q.Where.NotExists.Where.Name = "Bob"
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 1 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
	})
}

// Test_exec_filter executes the code generated for queries with a filter.
func Test_exec_filter(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	// posts: 1 One and 2 Two of user 1, and these of user 2
	if _, err := tx.Exec(ctx, `INSERT INTO posts (id, user_id, title, meta_lang, meta_views) VALUES
		(11, 2, 'Red Cross', 'de', 5), (12, 2, 'Redwood', 'en', 5), (13, 2, 'Blue', 'en', 9)`); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		filter, sort string
		prepare      func(f *ok.FilterPosts)
		want         []int
		total        int
	}{
		{want: []int{13, 12, 11, 2, 1}, total: 5},
		{filter: "id:1,id:12", want: []int{12, 1}, total: 2},
		{filter: "(meta.views:5;meta.lang:\"en\"),title:\"One\"", want: []int{12, 1}, total: 2},
		{filter: "author.name:null", want: []int{13, 12, 11}, total: 3},
		{filter: "author.role:\"member\";limit:>12", want: []int{13, 12}, total: 2},
		{filter: "author.createdAt:<d0", total: 0},
		{sort: "-author.name,id", want: []int{1, 2, 11, 12, 13}, total: 5}, // NULLs are last
		{sort: "meta.views,-title", want: []int{2, 1, 12, 11, 13}, total: 5},
		{ // the user can't get around the condition, whatever the order
			filter:  "id:1,id:12",
			prepare: func(f *ok.FilterPosts) { f.UserId(filter.EQ, 2) },
			want:    []int{12}, total: 1,
		},
		{prepare: func(f *ok.FilterPosts) { f.TextSearch("re blue") }, total: 0},
		{prepare: func(f *ok.FilterPosts) { f.TextSearch("cro RE") }, want: []int{11}, total: 1},
		{prepare: func(f *ok.FilterPosts) { f.TextSearch(`x' & | \ :* ( !`) }, total: 0},
		{prepare: func(f *ok.FilterPosts) { f.AuthorName(filter.NE, nil) }, want: []int{2, 1}, total: 2},
		{prepare: func(f *ok.FilterPosts) { f.LimitColumn(filter.EQ, 3) }, want: []int{2}, total: 1},
		{prepare: func(f *ok.FilterPosts) { f.Limit(2) }, want: []int{13, 12}, total: 5},
		{prepare: func(f *ok.FilterPosts) { f.Limit(2); f.Page(3) }, want: []int{1}, total: 5},
		{prepare: func(f *ok.FilterPosts) { f.Limit(2); f.Page(9) }, total: 5},
		{filter: "userId:2", prepare: func(f *ok.FilterPosts) { f.Limit(2); f.Offset(1) }, want: []int{12, 11}, total: 3},
	}
	for i, tt := range tests {
		q := new(ok.SelectFilteredPostsQuery)
		q.Where.Or.Lang = "de"
		if err := q.Filter.ParseFilter(tt.filter); err != nil {
			t.Fatal(i, err)
		}
		if err := q.Filter.ParseSort(tt.sort); err != nil {
			t.Fatal(i, err)
		}
		if tt.prepare != nil {
			tt.prepare(&q.Filter)
		}
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(i, err)
		}
		var ids []int
		for _, p := range q.Posts {
			ids = append(ids, p.Id)
		}
		if err := compare.Compare(ids, tt.want); err != nil || q.Total != tt.total {
			t.Errorf("#%d: total=%d; %v", i, q.Total, err)
		}
	}

	var f ok.FilterPosts
	for _, s := range []string{"hidden:\"x\"", "Secret:\"x\"", "pair:\"x\"", "id:\"x\""} {
		var e *filter.Error
		if err := f.ParseFilter(s); !stderrors.As(err, &e) {
			t.Errorf("%s: unexpected error: %v", s, err)
		}
	}

	t.Run("groups", func(t *testing.T) {
		q := new(ok.SelectFilteredGroupsQuery)
		var emails []string
		q.Next = func(v *struct {
			Email string `sql:"email"`
			Posts int    `sql:"count(p.id)"`
		}) error {
			emails = append(emails, v.Email)
			return nil
		}
		q.Having.MinPosts = 1
		q.Filter.ParseFilter("id:>0")
		q.Filter.ParseSort("-Email")
		q.Filter.Limit(1)
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if err := compare.Compare(emails, []string{"d@e.f"}); err != nil || q.Total != 2 {
			t.Errorf("total=%d; %v", q.Total, err)
		}
	})

	t.Run("others", func(t *testing.T) {
		count := new(ok.SelectFilteredUsersCountQuery)
		count.Filter.Id(filter.LE, 1)
		count.Filter.Limit(5) // it doesn't matter
		if err := count.Exec(ctx, tx); err != nil || count.Count != 1 {
			t.Errorf("unexpected result: %v, %d", err, count.Count)
		}
		exists := new(ok.SelectFilteredUsersExistsQuery)
		exists.Where.Role = "member"
		exists.Filter.Email(filter.EQ, "a@b.c")
		if err := exists.Exec(ctx, tx); err != nil || !exists.Exists {
			t.Errorf("unexpected result: %v", err)
		}
		lock := new(ok.SelectFilteredUsersForUpdateQuery)
		lock.Filter.ParseSort("-id")
		if err := lock.Exec(ctx, tx); err != nil || len(lock.Ids) != 2 || lock.Ids[0] != 2 {
			t.Errorf("unexpected result: %v, %v", err, lock.Ids)
		}
	})

	t.Run("write", func(t *testing.T) {
		q := new(ok.UpdateFilteredUsersQuery)
		q.Role = "admin"
		if err := q.Exec(ctx, tx); !stderrors.Is(err, filter.ErrEmpty) {
			t.Errorf("unexpected error: %v", err)
		}
		q.Filter.Id(filter.EQ, 2)
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 1 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}

		d := new(ok.DeleteFilteredPostsQuery)
		d.Filter.ParseFilter("author.role:\"admin\",id:1")
		if err := d.Exec(ctx, tx); err != nil || len(d.Result) != 4 {
			t.Errorf("unexpected result: %v, %v", err, d.Result)
		}
		d = new(ok.DeleteFilteredPostsQuery) // it has gosql.All
		if err := d.Exec(ctx, tx); err != nil || len(d.Result) != 1 {
			t.Errorf("unexpected result: %v, %v", err, d.Result)
		}
	})
}

// Test_exec_func executes the code generated for queries with functions.
func Test_exec_func(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	t.Run("call", func(t *testing.T) {
		upper := new(ok.CallUpperQuery)
		upper.Args.Text = "abc"
		if err := upper.Exec(ctx, tx); err != nil || upper.Result != "ABC" {
			t.Errorf("unexpected result: %v, %q", err, upper.Result)
		}
		notify := new(ok.CallNotifyQuery)
		if err := notify.Exec(ctx, tx); err != nil {
			t.Error(err)
		}
		interval := new(ok.CallMakeIntervalQuery)
		interval.Args.Minutes = 5
		interval.Args.Hours = 2
		if err := interval.Exec(ctx, tx); err != nil || interval.Result != 3*time.Hour+5*time.Minute {
			t.Errorf("unexpected result: %v, %v", err, interval.Result)
		}
		path := new(ok.CallJSONPathQuery)
		path.Args.Data = map[string]any{"a": map[string]any{"b": "c"}}
		path.Args.Path = []string{"a", "b"}
		if err := path.Exec(ctx, tx); err != nil || path.Value != "c" {
			t.Errorf("unexpected result: %v, %q", err, path.Value)
		}
		path.Args.Path = []string{"x"}
		if err := path.Exec(ctx, tx); err != nil || path.Value != "" {
			t.Errorf("unexpected result: %v, %q", err, path.Value)
		}
		words := new(ok.CallWordsQuery)
		words.Args.Text, words.Args.Pattern = "a-b-c", "-"
		if err := words.Exec(ctx, tx); err != nil {
			t.Error(err)
		}
		if err := compare.Compare(words.Words, []string{"a", "b", "c"}); err != nil {
			t.Error(err)
		}
		records := new(ok.CallRecordsQuery)
		records.Args.Posts = []ok.PostTitle{{Id: 1, Title: "a"}, {Id: 2, Title: "b"}}
		var got []ok.PostTitle
		records.Next = func(p ok.PostTitle) error {
			got = append(got, p)
			return nil
		}
		if err := records.Exec(ctx, tx); err != nil {
			t.Error(err)
		}
		if err := compare.Compare(got, records.Args.Posts); err != nil {
			t.Error(err)
		}
	})

	t.Run("select", func(t *testing.T) {
		days := new(ok.SelectDayReportsQuery)
		days.Args.From = time.Now().AddDate(0, 0, -5).Add(-time.Hour)
		days.Args.To = time.Now().Add(time.Minute)
		days.Join.Users.On.Role = "member"
		days.Filter.Limit(2)
		days.Filter.ParseSort("-day")
		if err := days.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if len(days.Days) != 2 || days.Total != 6 || days.Days[0].Users != 2 || days.Days[1].Users != 0 {
			t.Errorf("unexpected result: %d, %+v", days.Total, days.Days)
		}

		words := new(ok.SelectTitleWordsQuery)
		words.Join.Words.Args.Pattern = "w"
		words.Join.Words.On.MinLength = 2
		words.Join.Copy.Args.Max = 2
		if err := words.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		// "One" has one word, those of "Two", i.e. "T" and "o", are too short
		if w := words.Words; len(w) != 4 || *w[0].Word != "One" || w[1].Number != 1 || w[2].Word != nil {
			t.Errorf("unexpected result: %+v", w)
		}

		nested := new(ok.SelectNestedFuncsQuery)
		nested.With.Numbers.Args.From, nested.With.Numbers.Args.To = 2, 5
		nested.Where.Ids.Args.Ids = []int{1, 2, 3}
		if err := nested.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if err := compare.Compare(nested.Ids, []int{2}); err != nil {
			t.Error(err)
		}

		count := new(ok.SelectFuncCountQuery)
		count.Args.From, count.Args.To, count.Where.Min = 1, 10, 8
		if err := count.Exec(ctx, tx); err != nil || count.Count != 3 {
			t.Errorf("unexpected result: %v, %d", err, count.Count)
		}
	})

	t.Run("update", func(t *testing.T) {
		q := new(ok.UpdatePostTitlesQuery)
		q.From.New.Args.Posts = []ok.PostTitle{{Id: 1, Title: "a"}, {Id: 99, Title: "b"}}
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 1 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
	})
}

// Test_exec_procedure executes the code generated for calls of a procedure. The
// procedure commits, so the posts are moved there and back.
func Test_exec_procedure(t *testing.T) {
	ctx := context.Background()

	stats := new(ok.SelectUserStatsQuery)
	stats.Where.MinPosts = 1
	if err := stats.Exec(ctx, conn); err != nil || len(stats.Users) != 1 || stats.Users[0].NumPosts != 2 {
		t.Errorf("unexpected result: %v, %+v", err, stats.Users)
	}
	one := new(ok.CallUserStatsQuery)
	one.Args.UserId, one.Args.Lang = 1, "xx"
	if err := one.Exec(ctx, conn); err != nil || one.Stats.NumPosts != 0 || one.Stats.NumViews != nil {
		t.Errorf("unexpected result: %v, %+v", err, one.Stats)
	}

	move := new(ok.CallMovePostsQuery)
	move.Args.From, move.Args.To, move.Args.LastId = 1, 2, 1
	if err := move.Exec(ctx, conn); err != nil || move.Result.Moved != 1 || move.Result.LastId != 2 {
		t.Errorf("unexpected result: %v, %+v", err, move.Result)
	}
	count := new(ok.CallMovePostsCountQuery)
	count.Args.From, count.Args.To = 1, 2
	if err := count.Exec(ctx, conn); err != nil || count.Result.Moved != 1 {
		t.Errorf("unexpected result: %v, %+v", err, count.Result)
	}
	back := new(ok.CallMovePostsOnlyQuery)
	back.Args.From, back.Args.To = 2, 1
	if err := back.Exec(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if err := stats.Exec(ctx, conn); err != nil || len(stats.Users) != 1 || stats.Users[0].Id != 1 {
		t.Errorf("unexpected result: %v, %+v", err, stats.Users)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	var pgErr *pgconn.PgError
	if err := back.Exec(ctx, tx); !stderrors.As(err, &pgErr) || pgErr.Code != "2D000" {
		t.Errorf("expected an error because of COMMIT, got: %v", err)
	}
}

// Test_exec_or checks that an OR in a tag doesn't bypass the other conditions.
func Test_exec_or(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	update := new(ok.UpdateUserOrQuery)
	update.User.Id, update.User.Name = 1, "x"
	if err := update.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE name = 'x'").Scan(&n); err != nil || n != 1 {
		t.Errorf("unexpected number of updated users: %d, %v", n, err)
	}
	filtered := new(ok.SelectFilteredOrQuery)
	filtered.Filter.Id(filter.EQ, 1)
	if err := filtered.Exec(ctx, tx); err != nil || len(filtered.Ids) != 1 {
		t.Errorf("unexpected result: %v, %v", err, filtered.Ids)
	}
}

// Test_exec_merge executes the code generated for queries that merge.
func Test_exec_merge(t *testing.T) {
	if serverVersion() < 17 {
		t.Skip("needs a later version")
	}
	ctx := context.Background()

	// each test starts with the posts 1 One and 2 Two of user 1, and 9 Nine of user 2
	run := func(name string, fn func(t *testing.T, tx pgx.Tx)) {
		t.Run(name, func(t *testing.T) {
			tx, err := conn.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			if _, err := tx.Exec(ctx, "INSERT INTO posts (id, user_id, title, meta_views) VALUES (9, 2, 'Nine', 9)"); err != nil {
				t.Fatal(err)
			}
			// the other tests may have left the sequence right before 9
			if _, err := tx.Exec(ctx, "SELECT setval('posts_id_seq', 1000)"); err != nil {
				t.Fatal(err)
			}
			fn(t, tx)
		})
	}
	expectPosts := func(t *testing.T, tx pgx.Tx, want ...string) {
		t.Helper()
		var got []string
		row := tx.QueryRow(ctx, `SELECT array_agg(concat_ws(' ', user_id, title, meta_lang, meta_views)
			ORDER BY user_id, title) FROM posts`)
		if err := row.Scan(&got); err != nil {
			t.Fatal(err)
		}
		if err := compare.Compare(got, want); err != nil {
			t.Error(err)
		}
	}
	en := "en"

	run("list", func(t *testing.T, tx pgx.Tx) {
		q := new(merge.MergeUserPostsQuery)
		q.NotMatchedBySource.Where.UserId = 1
		q.Posts = []*merge.Post{
			{UserId: 1, Title: "New", Lang: &en},
			{Id: 1, UserId: 1, Title: "One", Views: 3},
			{Id: 9, UserId: 1, Title: "Not mine", Lang: &en}, // it belongs to user 2
		}
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		expectPosts(t, tx, "1 New en 0", "1 Not mine en 0", "1 One en 3", "2 Nine en 9")
		for _, p := range q.Posts {
			var title string
			row := tx.QueryRow(ctx, "SELECT title FROM posts WHERE id = $1", p.Id)
			if err := row.Scan(&title); err != nil || title != p.Title {
				t.Errorf("unexpected id of %q: %v, %q", p.Title, err, title)
			}
		}

		q.Posts = nil // all of the user's posts are deleted
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		expectPosts(t, tx, "2 Nine en 9")
	})

	run("one", func(t *testing.T, tx pgx.Tx) {
		q := new(merge.MergeUserQuery)
		q.User = &merge.User{Email: "a@b.c", Name: "Ann 2"}
		q.NotMatched.Set.Role = "admin" // it has to be valid even if it isn't used
		if err := q.Exec(ctx, tx); err != nil || q.User.Id != 1 {
			t.Errorf("unexpected result: %v, %+v", err, q.User)
		}
		q.User = &merge.User{Email: "new@b.c"}
		if err := q.Exec(ctx, tx); err != nil || q.User.Id < 3 {
			t.Errorf("unexpected result: %v, %+v", err, q.User)
		}
		var ok bool
		row := tx.QueryRow(ctx, `SELECT name IS NULL AND role = 'admin' FROM users WHERE id = $1`, q.User.Id)
		if err := row.Scan(&ok); err != nil || !ok {
			t.Errorf("unexpected user: %v", err)
		}
	})

	run("values", func(t *testing.T, tx pgx.Tx) {
		q := new(merge.MergePostTitlesQuery)
		if err := q.Exec(ctx, tx); err != nil { // there's nothing to do
			t.Fatal(err)
		}
		for _, title := range []string{"ONE", "Three"} {
			q.Posts = append(q.Posts, struct {
				UserId int    `sql:"user_id"`
				Title  string `sql:"title"`
			}{1, title})
		}
		q.On.MaxId = 100
		q.Matched2.Set.Views = 5
		q.NotMatched.Set.Lang = "de"
		if err := q.Exec(ctx, tx); err != nil || len(q.Result) != 2 {
			t.Fatalf("unexpected result: %v, %+v", err, q.Result)
		}
		for _, r := range q.Result {
			if want := map[string]string{"ONE": "UPDATE", "Three": "INSERT"}[r.Title]; r.Action != want {
				t.Errorf("unexpected result: %+v", r)
			}
		}
		expectPosts(t, tx, "1 ONE en 5", "1 Three de 0", "1 Two en 0", "2 Nine en 9")
	})

	run("query", func(t *testing.T, tx pgx.Tx) {
		q := new(merge.MergeCopiedPostsQuery)
		q.Using.Source.Where.UserId = 2
		q.Using.Target.On.Id = 1
		q.NotMatchedBySource.Where.UserId = 1
		if err := q.Exec(ctx, tx); err != nil || q.RowsAffected != 3 {
			t.Errorf("unexpected result: %v, %d", err, q.RowsAffected)
		}
		expectPosts(t, tx, "1 Nine en 9", "1 One xx 0", "1 Two xx 0", "2 Nine en 9")
	})

	run("function", func(t *testing.T, tx pgx.Tx) {
		q := new(merge.MergePostsJSONQuery)
		q.Using.New.Args.Posts = []*merge.Post{{Id: 2, Title: "2"}}
		if err := q.Exec(ctx, tx); err != nil || len(q.Result) != 3 {
			t.Errorf("unexpected result: %v, %+v", err, q.Result)
		}
		expectPosts(t, tx, "1 2 en 0")
	})

	run("identity", func(t *testing.T, tx pgx.Tx) {
		if _, err := tx.Exec(ctx, "INSERT INTO tickets (title, state) VALUES ('a', 'x')"); err != nil {
			t.Fatal(err)
		}
		var id int
		if err := tx.QueryRow(ctx, "SELECT id FROM tickets").Scan(&id); err != nil {
			t.Fatal(err)
		}
		q := new(merge.MergeTicketsQuery)
		q.Tickets = []merge.Ticket{{Id: id, Title: "b", State: "y"}, {Id: 70, Title: "c", State: "z"}}
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
		expectTickets(t, tx, fmt.Sprint(id, " b open"), "70 c z")
	})

	run("with", func(t *testing.T, tx pgx.Tx) {
		q := new(merge.SelectMergedPostsQuery)
		q.With.MergePosts.Posts = []*merge.Post{
			{Id: 1, UserId: 2, Title: "1"}, {UserId: 2, Title: "New", Lang: &en},
		}
		if err := q.Exec(ctx, tx); err != nil || len(q.Posts) != 2 || q.Posts[0].Email != "a@b.c" || q.Posts[1].Email != "d@e.f" {
			t.Errorf("unexpected result: %v, %+v", err, q.Posts)
		}
	})
}

func expectTickets(t *testing.T, tx pgx.Tx, want ...string) {
	t.Helper()
	var got []string
	row := tx.QueryRow(context.Background(), "SELECT array_agg(concat_ws(' ', id, title, state) ORDER BY id) FROM tickets")
	if err := row.Scan(&got); err != nil {
		t.Fatal(err)
	}
	if err := compare.Compare(got, want); err != nil {
		t.Error(err)
	}
}

// Test_exec_list executes the code generated
// for queries that list the columns they write.
func Test_exec_list(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	q1 := new(ok.InsertTicketsQuery)
	q1.Tickets = []*ok.Ticket{{Id: 50, Title: "a", State: "x"}, {Id: 51, Title: "b", State: "y"}}
	if err := q1.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	q2 := new(ok.InsertTicketsValuesQuery)
	q2.Tickets = []ok.Ticket{{Id: 52, Title: "c", State: "x"}, {Id: 53, Title: "d", State: "y"}}
	if err := q2.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	q3 := new(ok.InsertTicketQuery)
	q3.Ticket = &ok.Ticket{Id: 51, Title: "e", State: "z"}
	if err := q3.Exec(ctx, tx); err != nil || q3.Ticket.State != "open" {
		t.Errorf("unexpected result: %v, %+v", err, q3.Ticket)
	}
	expectTickets(t, tx, "50 a x", "51 abc open", "52 c open", "53 d open")

	created := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	q4 := new(ok.InsertAccountsQuery)
	q4.Accounts = []*ok.Account{{Email: "1", Name: "One", Role: "admin", CreatedAt: created}, {Email: "2", CreatedAt: created}}
	if err := q4.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	a, b := q4.Accounts[0], q4.Accounts[1]
	if a.Id == 0 || a.Role != "member" || b.Id == a.Id || b.Role != "member" {
		t.Errorf("unexpected accounts: %+v, %+v", a, b)
	}

	expectUser := func(id int, want string) {
		t.Helper()
		var got string
		row := tx.QueryRow(ctx, `SELECT concat_ws(' ', email, name, role, extract(year FROM created_at)) FROM users WHERE id = $1`, id)
		if err := row.Scan(&got); err != nil || got != want {
			t.Errorf("unexpected user: %v, %q, want %q", err, got, want)
		}
	}
	expectUser(a.Id, "1 One member 2020")
	expectUser(b.Id, "2 member 2020")

	q5 := new(ok.UpdateAccountNameQuery)
	q5.Account = &ok.Account{Id: a.Id, Email: "x", Name: "Two", Role: "admin"}
	if err := q5.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	expectUser(a.Id, "1 Two member 2020")

	q6 := new(ok.UpdateAccountsQuery)
	q6.Accounts = []*ok.Account{{Id: a.Id, Email: "3", Name: "Three", Role: "member"}, {Id: b.Id, Email: "4", Role: "admin"}}
	if err := q6.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	expectUser(a.Id, "3 Three member 2020")
	expectUser(b.Id, "2 member 2020")

	q7 := new(ok.UpdateAccountIdQuery)
	q7.Account = &ok.Account{Id: 700, Email: "3", Name: "Four"}
	if err := q7.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	expectUser(700, "3 Four member 2020")

	q8 := new(ok.InsertAccountFromQuery)
	q8.Account = &ok.Account{Email: "8", Role: "admin"}
	q8.Set.Name = "eight"
	if err := q8.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	var role string
	if err := tx.QueryRow(ctx, "SELECT name || role FROM users WHERE email = '8'").Scan(&role); err != nil || role != "EIGHTmember" {
		t.Errorf("unexpected user: %v, %q", err, role)
	}
}

// Test_exec_errors checks the errors returned by the generated code.
func Test_exec_errors(t *testing.T) {
	ctx := context.Background()

	// each of the queries fails, so they need their own transactions
	exec := func(q interface {
		Exec(context.Context, pgxdb.Conn) error
	}) error {
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		return q.Exec(ctx, tx)
	}
	insert := func(email, role string) error {
		q := new(ok.InsertUserMappedQuery)
		q.User.Email, q.User.Role = email, role
		return exec(q)
	}

	errStop := stderrors.New("stop")
	each := new(ok.SelectEmailsMappedQuery)
	each.Each = func(string) error { return errStop }
	inner := new(ok.SelectEmailsMappedQuery)
	inner.Each = func(string) error { return pgx.ErrNoRows }

	// these are exactly the same errors, so they can be compared
	for i, tt := range []struct{ got, want error }{
		{insert("x@y.z", "member"), nil},
		{insert("a@b.c", "member"), ok.ErrEmailTaken},
		{insert("", "member"), ok.ErrNoEmail},
		{insert("x@y.z", "boss"), ok.ErrUnknownRole},
		{exec(new(ok.SelectUserMappedQuery)), ok.ErrNoUser},
		{exec(each), errStop},
		{exec(inner), pgx.ErrNoRows},
	} {
		if tt.got != tt.want {
			t.Errorf("%d: got=%v, want=%v", i, tt.got, tt.want)
		}
	}

	// the other errors have the name of the query
	var gosqlErr *gosql.Error
	var pgErr *pgconn.PgError
	err := exec(new(ok.CallMovePostsMappedQuery)) // it commits
	if !stderrors.As(err, &gosqlErr) || !stderrors.As(err, &pgErr) ||
		!strings.HasPrefix(err.Error(), "CallMovePostsMappedQuery: ERROR: invalid transaction termination") {
		t.Errorf("unexpected error: %v", err)
	}
	err = exec(&ok.InsertMemberQuery{Member: &ok.Member{Email: "a@b.c"}})
	if !stderrors.As(err, &gosqlErr) || gosqlErr.Query != "InsertMemberQuery" || !stderrors.As(err, &pgErr) {
		t.Errorf("unexpected error: %v", err)
	}

	// the constructor gets everything
	execCustom := func(q app.Query) error {
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		return q.Exec(ctx, tx)
	}
	q := &custom.InsertPostsQuery{Posts: []*custom.Post{{UserId: 1, Title: "a"}, {UserId: 99, Title: "b"}}}
	err = execCustom(q)
	var e *apperr.Error
	if !stderrors.As(err, &e) || !stderrors.Is(err, custom.ErrNoAuthor) || !stderrors.As(err, &pgErr) {
		t.Fatalf("unexpected error: %v", err)
	}
	want := &gosql.ErrorInfo{
		Err:        pgErr,
		Mapped:     custom.ErrNoAuthor,
		Query:      q,
		Name:       "InsertPostsQuery",
		Kind:       "INSERT",
		Table:      "posts",
		SQL:        "INSERT INTO posts AS p (\n\t\tuser_id\n\t\t, title\n\t)\n\tVALUES ($1, $2), ($3, $4)\n\tRETURNING p.id",
		Args:       []any{1, "a", 99, "b"},
		Code:       "23503",
		Constraint: "posts_user_id_fkey",
	}
	if err := compare.Compare(e.Info, want); err != nil {
		t.Error(err)
	}

	// a constructor that returns nil doesn't hide the error
	err = execCustom(&custom.DeletePostQuery{Post: &custom.Post{Id: 99}})
	if !stderrors.As(err, &gosqlErr) || !stderrors.Is(err, pgx.ErrNoRows) {
		t.Errorf("unexpected error: %v", err)
	}
}

// Test_exec_raw executes the code generated for raw queries.
func Test_exec_raw(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO posts (user_id, title) VALUES (2, 'Three')`); err != nil {
		t.Fatal(err)
	}
	exec := func(q interface {
		Exec(context.Context, pgxdb.Conn) error
	}) {
		t.Helper()
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}

	q1 := new(ok.SelectAuthorStatsQuery)
	q1.Args.Pattern = "T%"
	q1.Args.MinPosts = 1
	exec(q1)
	if a := q1.Authors; len(a) != 2 || a[0].Email != "a@b.c" || *a[0].Name != "Ann" ||
		a[0].Posts.Total != 2 || a[0].Posts.Matching != 1 || *a[0].Last.Title != "Two" ||
		a[1].Name != nil || a[1].Posts.Total != 1 {
		t.Errorf("unexpected authors: %+v", a)
	}
	q1.Args.Since = time.Now().Add(time.Hour)
	exec(q1)
	if len(q1.Authors) != 0 {
		t.Errorf("unexpected authors: %+v", q1.Authors)
	}

	q2 := new(ok.SelectAuthorStatsListQuery)
	q2.With.Active.Where.Roles = []string{"member", "admin"}
	q2.With.Authors.Args.Pattern = "%o%"
	q2.With.Authors.Args.MinPosts = 1
	q2.Where.MinTotal = 1
	if err := q2.Filter.ParseSort("-id"); err != nil {
		t.Fatal(err)
	}
	q2.Filter.Limit(1)
	exec(q2)
	if a := q2.Authors; q2.Total != 2 || len(a) != 1 || a[0].Id != 2 || a[0].Last.Title != nil {
		t.Errorf("unexpected authors: %d, %+v", q2.Total, a)
	}
	if err := q2.Filter.ParseFilter("posts.total:>1"); err != nil {
		t.Fatal(err)
	}
	exec(q2)
	if a := q2.Authors; q2.Total != 1 || len(a) != 1 || a[0].Id != 1 || a[0].Posts.Total != 2 {
		t.Errorf("unexpected authors: %d, %+v", q2.Total, a)
	}

	q3 := new(ok.SelectRawCountQuery)
	q3.Args.UserId = 1
	exec(q3)
	if q3.Count != 2 {
		t.Errorf("unexpected count: %d", q3.Count)
	}

	q4 := new(ok.UpdateRawTitlesQuery)
	q4.Args.UserId = 2
	exec(q4)
	if len(q4.Posts) != 1 || q4.Posts[0].Title != "THREE" || q4.Posts[0].Id == 0 {
		t.Errorf("unexpected posts: %+v", q4.Posts)
	}

	var titles []string
	q5 := new(ok.SelectRawTitlesQuery)
	q5.Each = func(title string) error {
		titles = append(titles, title)
		return nil
	}
	exec(q5)
	if err := compare.Compare(titles, []string{"One", "Two", "THREE"}); err != nil {
		t.Error(err)
	}

	q6 := new(ok.DeleteRawPostsQuery)
	q6.Args.Titles = []string{"THREE", "Four"}
	exec(q6)
	if q6.RowsAffected != 1 {
		t.Errorf("unexpected number of rows: %d", q6.RowsAffected)
	}

	q7 := new(ok.InsertRawArchiveQuery)
	q7.With.Delete.Args.UserId = 1
	exec(q7)
	exec(q3)
	if q7.RowsAffected != 2 || q3.Count != 0 {
		t.Errorf("unexpected numbers of rows: %d, %d", q7.RowsAffected, q3.Count)
	}

	exec(new(ok.RawAnalyzeQuery))
}

// Test_exec_config uses the code that was generated with a config.
func Test_exec_config(t *testing.T) {
	for _, tt := range []struct {
		q       app.Query
		isWrite bool
	}{
		{new(custom.InsertPostsQuery), true},
		{new(custom.SelectPostsQuery), false},
		{new(custom.SelectNextTicketQuery), true},
		{new(custom.SelectRandomQuery), true},
		{new(custom.SelectUserStatsQuery), false},
		{new(custom.SelectRawDeletedQuery), true},
		{new(custom.SelectRawValuesQuery), false},
		{new(custom.SelectRawSettingQuery), true},
		{new(custom.SelectNextIdQuery), true},
	} {
		if tt.q.IsWrite() != tt.isWrite || tt.q.IsRead() == tt.isWrite {
			t.Errorf("%T: unexpected result: %t, %t", tt.q, tt.q.IsWrite(), tt.q.IsRead())
		}
	}

	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO tickets (title, state) VALUES ('a', 'open'), ('bc', 'closed')`); err != nil {
		t.Fatal(err)
	}
	q1 := new(custom.SelectTicketsQuery)
	if err := q1.Filter.ParseFilter(`state:"closed",Title_length:2`); err != nil {
		t.Fatal(err)
	}
	if err := q1.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if len(q1.Tickets) != 1 || q1.Tickets[0].State != app.CLOSED {
		t.Errorf("unexpected tickets: %+v", q1.Tickets)
	}
	var e *filter.Error
	err = q1.Filter.ParseFilter(`state:"lost"`)
	if !stderrors.Is(err, app.ErrState) || !stderrors.As(err, &e) || e.Key != "state" {
		t.Errorf("unexpected error: %v", err)
	}
	if err := q1.Filter.ParseFilter(`state:1`); !stderrors.As(err, &e) {
		t.Errorf("unexpected error: %v", err)
	}

	q2 := new(quoted.SelectAuthorsQuery)
	q2.Where.MinPosts = 1
	if err := q2.Filter.ParseFilter("lastId:>1"); err != nil {
		t.Fatal(err)
	}
	if err := q2.Filter.ParseSort("-meta.views"); err != nil {
		t.Fatal(err)
	}
	if err := q2.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if a := q2.Authors; q2.Total != 1 || len(a) != 1 || a[0].Id != 1 || a[0].PostCount != 2 {
		t.Errorf("unexpected authors: %d, %+v", q2.Total, a)
	}
	q3 := &quoted.InsertUserQuery{User: &quoted.User{Email: "a@b.c"}}
	if err := q3.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if q3.User.Id != 1 || q3.User.Role == "" {
		t.Errorf("unexpected user: %+v", q3.User)
	}
}

// Test_exec_after_scan checks that AfterScan is called once for each
// of the records. The methods append to the labels.
func Test_exec_after_scan(t *testing.T) {
	ctx := context.Background()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	exec := func(q interface {
		Exec(context.Context, pgxdb.Conn) error
	}) {
		t.Helper()
		if err := q.Exec(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}
	equal := func(got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}

	insert := &ok.InsertScanPostQuery{Post: &ok.ScanPost{UserId: 2, Title: "Three"}}
	insert.Post.Meta.Lang = "de"
	exec(insert)
	equal(insert.Post.Label, "Three ") // no column of Meta was read
	equal(insert.Post.Meta.Label, "")

	views := new(ok.SelectScanViewsQuery)
	exec(views)
	if len(views.Posts) != 3 {
		t.Fatalf("unexpected number of posts: %d", len(views.Posts))
	}
	equal(views.Posts[0].Label, "One EN by Ann <a@b.c>")
	equal(views.Posts[0].ScanPost.Label, "One EN")
	equal(views.Posts[2].Label, "Three DE") // the author is missing

	view := new(ok.SelectScanViewQuery)
	view.Where.Id = 2
	exec(view)
	equal(view.Post.Label, "Two EN by Ann <a@b.c>")

	promoted := new(ok.SelectScanPromotedQuery)
	promoted.Where.Id = 1
	exec(promoted)
	equal(promoted.Post.Label, "One EN")

	author := new(ok.SelectScanAuthorQuery)
	author.Where.Id = 1
	exec(author)
	equal(author.Author.Label, "Ann <a@b.c>")

	var labels []string
	exec(&ok.SelectScanIterQuery{Each: func(p *ok.ScanPost) error {
		labels = append(labels, p.Label)
		return nil
	}})
	equal(strings.Join(labels, ","), "One EN,Two EN,Three DE")

	many := &ok.InsertScanPostsQuery{Posts: []ok.ScanPost{{UserId: 2, Title: "a"}, {UserId: 2, Title: "b"}}}
	many.Posts[1].Meta.Lang = "fr"
	exec(many)
	equal(many.Posts[0].Label, "a ")
	equal(many.Posts[1].Label, "b FR")

	update := &ok.UpdateScanPostsQuery{Posts: []*ok.ScanPost{{Id: 1, UserId: 1, Title: "x"}, {Id: -1}}}
	exec(update)
	equal(update.Posts[0].Label, "x ")
	equal(update.Posts[1].Label, "") // there's no such row

	del := new(ok.DeleteScanPostsQuery)
	del.Where.UserId = 2
	exec(del)
	if len(del.Result) != 3 {
		t.Fatalf("unexpected number of posts: %d", len(del.Result))
	}
	equal(del.Result[0].Label, "Three DE")

	unread := &ok.InsertScanUnreadQuery{Post: &ok.ScanPost{UserId: 2, Title: "c"}}
	exec(unread)
	equal(unread.Post.Label, "")

	raw := new(ok.SelectScanRawQuery)
	exec(raw)
	if len(raw.Metas) != 3 {
		t.Fatalf("unexpected number of rows: %d", len(raw.Metas))
	}
}
