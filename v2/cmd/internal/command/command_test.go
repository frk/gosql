package command

import (
	"context"
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/frk/gosql/v2/cmd/internal/command/testdata/ok"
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
	if len(out) != 1 || filepath.Base(out[0].path) != "select_gosql.go" {
		t.Fatalf("unexpected output files: %v", out)
	}
	expect(t, "testdata/ok/select_gosql.go", out[0].code)
}

func Test_generate_errors(t *testing.T) {
	_, err := generate(context.Background(), conn, "testdata/bad")
	if err == nil {
		t.Fatal("expected an error")
	}
	expect(t, "testdata/bad/errors.txt", []byte(err.Error()+"\n"))
}

// Test_exec executes the generated code.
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
