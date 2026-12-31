package command

import (
	"context"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"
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
	if len(out) != 3 {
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
