package command

import (
	"context"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/frk/gosql/v2/cmd/internal/command/testdata/ok"
	"github.com/frk/gosql/v2/cmd/internal/command/testdata/ok/model"
	"github.com/frk/gosql/v2/cmd/internal/errors"
	"github.com/frk/gosql/v2/cmd/internal/testdb"

	"github.com/frk/compare"
	"github.com/jackc/pgx/v5"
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

func Test_generate(t *testing.T) {
	out, err := generate(context.Background(), conn, "testdata/ok")
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 8 {
		t.Fatalf("unexpected number of output files: %d", len(out))
	}
	for _, f := range out {
		expect(t, "testdata/ok/"+filepath.Base(f.path), f.code)
	}
}

func Test_generate_errors(t *testing.T) {
	_, err := generate(context.Background(), conn, "testdata/bad")
	if err == nil {
		t.Fatal("expected an error")
	}
	expect(t, "testdata/bad/errors.txt", []byte(err.Error()+"\n"))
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
	if err := q2.Exec(ctx, conn); err != pgx.ErrNoRows || q2.User != nil {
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
	if err := q4.Exec(ctx, conn); err != pgx.ErrNoRows || q4.Post.Meta != nil {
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
	if err := q2.Exec(ctx, conn); err != pgx.ErrNoRows {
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
}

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
	if p := q2.Posts; len(p) != 2 || p[0].Rank != 2 || p[1].Rank != 1 {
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
