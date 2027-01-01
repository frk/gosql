package command

import (
	"context"
	"database/sql"
	stderrors "errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/frk/gosql/v2"
	fixture "github.com/frk/gosql/v2/cmd/internal/command/testdata/sqldb"
	"github.com/frk/gosql/v2/cmd/internal/config"
	"github.com/frk/gosql/v2/filter"
	"github.com/frk/gosql/v2/sqldb"

	"github.com/frk/compare"
	"github.com/jackc/pgx/v5/pgtype"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/lib/pq"
)

func Test_generate_sqldb(t *testing.T) {
	cfg := testConfig("testdata/sqldb")
	cfg.Driver = config.SQL
	out, err := generate(context.Background(), conn, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range out {
		expect(t, "testdata/sqldb/"+filepath.Base(f.path), f.code)
	}

	// the type of the connection has to be one for the driver
	cfg.ConnType = config.Ident{PkgPath: appPath, Name: "Querier"}
	_, err = generate(context.Background(), conn, cfg)
	if err == nil || !strings.Contains(err.Error(), "methods of sqldb.Conn") {
		t.Errorf("unexpected error: %v", err)
	}
	cfg.ConnType = config.Ident{}

	// what can be used with pgx can be used also with database/sql
	cfg.Packages = []string{"testdata/ok"}
	if _, err := generate(context.Background(), conn, cfg); err != nil {
		t.Error(err)
	}
}

// Test_exec_sqldb executes the queries with each of the drivers.
func Test_exec_sqldb(t *testing.T) {
	host := conn.Config().Host
	for _, tt := range []struct{ name, driver, options string }{
		{"pq", "postgres", " sslmode=disable"},
		{"pq_binary", "postgres", " sslmode=disable binary_parameters=yes"},
		{"pgx", "pgx", ""},
		{"pgx_exec", "pgx", " default_query_exec_mode=exec"},
		{"pgx_simple", "pgx", " default_query_exec_mode=simple_protocol"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db, err := sql.Open(tt.driver, "host="+host+" user=test dbname=postgres"+tt.options)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			// the procedure commits, so it can't be in a transaction
			call := new(fixture.CallMovePostsQuery)
			call.Args.From, call.Args.To = 98, 99 // they have no posts
			if err := call.Exec(context.Background(), db); err != nil || call.Result.LastId != nil {
				t.Errorf("unexpected result: %+v, %v", call.Result, err)
			}

			for name, test := range map[string]func(*testing.T, *sql.Tx){
				"orders": testOrders,
				"errors": testOrderErrors,
				"values": testValues,
				"users":  testUsers,
				"late":   testLateError,
			} {
				t.Run(name, func(t *testing.T) {
					tx, err := db.Begin()
					if err != nil {
						t.Fatal(err)
					}
					defer tx.Rollback()
					test(t, tx)
				})
			}
		})
	}
}

func testOrders(t *testing.T, tx *sql.Tx) {
	ctx := context.Background()
	one := 1
	address := &fixture.Address{Street: `Main "1", {x}`, City: `\`}
	insert := &fixture.InsertOrdersQuery{Orders: []*fixture.Order{
		{UserId: &one, Number: "A1", Address: address, Total: 12.5},
		{Number: "A2", Total: 3},
	}}
	if err := insert.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	insertOne := new(fixture.InsertOrderQuery)
	insertOne.Order = new(struct {
		fixture.Order `sql:"*"`
		Tags          []string `sql:"tags"`
	})
	insertOne.Order.Number = "A3"
	insertOne.Order.Tags = []string{"x", `q"`, "NULL"}
	if err := insertOne.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if o := insertOne.Order; o.Id == 0 || o.Address != nil || len(o.Tags) != 3 || o.Tags[2] != "NULL" {
		t.Errorf("unexpected order: %+v", o)
	}
	if _, err := tx.Exec(`UPDATE orders SET tags = '{x,y}', roles = '{admin,member}' WHERE number = 'A1'`); err != nil {
		t.Fatal(err)
	}

	q := new(fixture.SelectOrdersQuery)
	q.Where.Tags = []string{"x"}
	q.Where.Roles = []fixture.Role{"admin", "member"}
	if err := q.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if len(q.Orders) != 2 || q.Total != 2 {
		t.Fatalf("unexpected result: %d orders, total %d", len(q.Orders), q.Total)
	}
	o := q.Orders[0]
	if err := compare.Compare(o.Order, *insert.Orders[0]); err != nil {
		t.Error(err)
	}
	if err := compare.Compare(o.Roles, []fixture.Role{"admin", "member"}); err != nil {
		t.Error(err)
	}
	if o.User == nil || o.User.Email != "a@b.c" || o.User.CreatedAt.IsZero() {
		t.Errorf("unexpected user: %+v", o.User)
	}
	if o := q.Orders[1]; o.User != nil || o.Roles != nil || o.Address != nil {
		t.Errorf("unexpected order: %+v", o)
	}

	// a filter with converted values, and with the total of a page
	q.Filter.Address(filter.EQ, address)
	q.Filter.Tags(filter.EQ, []string{"x", "y"})
	q.Filter.Limit(1)
	if err := q.Filter.ParseFilter(`total:>1`); err != nil {
		t.Fatal(err)
	}
	if err := q.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if len(q.Orders) != 1 || q.Total != 1 {
		t.Errorf("unexpected result: %d orders, total %d", len(q.Orders), q.Total)
	}
	q.Filter = fixture.FilterOrders{}
	q.Filter.Address(filter.EQ, nil) // IS NULL
	if err := q.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if len(q.Orders) != 1 || q.Orders[0].Number != "A3" {
		t.Errorf("unexpected orders: %+v", q.Orders)
	}

	for i, o := range insert.Orders {
		o.Address = &fixture.Address{City: o.Number}
		o.Total = float64(i) + 0.25
	}
	update := &fixture.UpdateOrdersQuery{Orders: insert.Orders}
	if err := update.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	for i, o := range update.Orders {
		if o.Address.City != o.Number || o.Total != float64(i)+0.25 {
			t.Errorf("unexpected order: %+v", o)
		}
	}

	var tags [][]string
	stop := stderrors.New("stop")
	iter := &fixture.SelectIterQuery{Iter: func(v []string) error {
		tags = append(tags, v)
		if len(tags) == 3 {
			return stop
		}
		return nil
	}}
	if err := iter.Exec(ctx, tx); err != stop {
		t.Errorf("unexpected error: %v", err)
	}
	del := new(fixture.DeleteOrdersQuery)
	del.Where.Ids = []int{insert.Orders[0].Id, insert.Orders[1].Id, -1}
	if err := del.Exec(ctx, tx); err != nil || del.RowsAffected != 2 {
		t.Errorf("unexpected result: %d, %v", del.RowsAffected, err)
	}
}

func testOrderErrors(t *testing.T, tx *sql.Tx) {
	ctx := context.Background()
	one := new(fixture.SelectOrderQuery)
	one.Where.Number = "none"
	if err := one.Exec(ctx, tx); !stderrors.Is(err, fixture.ErrNoOrder) {
		t.Errorf("unexpected error: %v", err)
	}
	q := &fixture.InsertOrdersQuery{Orders: []*fixture.Order{{Number: "B"}, {Number: "B"}}}
	if err := q.Exec(ctx, tx); !stderrors.Is(err, fixture.ErrNumberTaken) {
		t.Errorf("unexpected error: %v", err)
	}
}

func testLateError(t *testing.T, tx *sql.Tx) {
	ctx := context.Background()
	row := sqldb.QueryRow(ctx, tx, lateErrorSQL)
	err := row.Scan(sqldb.ScanFunc(func(rows *sqldb.Rows) error { return nil }))
	if err == nil || !strings.Contains(err.Error(), "division by zero") {
		t.Errorf("unexpected error: %v", err)
	}
}

func testValues(t *testing.T, tx *sql.Tx) {
	ctx := context.Background()
	day := time.Date(2026, 5, 6, 0, 0, 0, 0, time.UTC)
	q := new(fixture.SelectValuesQuery)
	q.Args.Uuid = [16]byte{1, 2, 15: 3}
	q.Args.Matrix = [][]int{{1, 2}, {3, 4}}
	q.Args.Interval = 90 * time.Minute
	q.Args.Time = pgtype.Time{Microseconds: 3723000001, Valid: true}
	q.Args.Times = []time.Time{day.Add(time.Microsecond)}
	q.Args.Bytes = []byte{0, 200}
	q.Args.Day = day
	q.Args.Count = 7
	if err := q.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	v := &q.Values
	if v.Uuid != q.Args.Uuid || v.Interval != q.Args.Interval || v.Time != q.Args.Time ||
		v.Text != "10:20:30+02" || !v.Times[0].Equal(q.Args.Times[0]) || !v.Day.Equal(day) || v.Count != 7 {
		t.Errorf("unexpected values: %+v", v)
	}
	if err := compare.Compare(v.Matrix, q.Args.Matrix); err != nil {
		t.Error(err)
	}
	if err := compare.Compare(v.Bytes, q.Args.Bytes); err != nil {
		t.Error(err)
	}
}

func testUsers(t *testing.T, tx *sql.Tx) {
	ctx := context.Background()
	rows := &fixture.InsertRowsQuery{Users: []*fixture.User{{Email: "x"}, {Email: "y"}}}
	if err := rows.Exec(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if u := rows.Users[1]; u.Id == 0 || u.Role != "member" {
		t.Errorf("unexpected user: %+v", u)
	}

	// the error comes from the server, and not from one of Errors
	roles := new(fixture.InsertRolesQuery)
	roles.Users = append(roles.Users, &struct {
		Email string       `sql:"email"`
		Role  fixture.Role `sql:"role;nullempty"`
	}{Email: "z", Role: "admin"})
	if err := roles.Exec(ctx, tx); err != nil || roles.RowsAffected != 1 {
		t.Errorf("unexpected result: %d, %v", roles.RowsAffected, err)
	}
	roles.Users[0].Email, roles.Users[0].Role = "zz", ""
	var e *gosql.Error
	var state interface{ SQLState() string }
	err := roles.Exec(ctx, tx)
	if !stderrors.As(err, &e) || !stderrors.As(err, &state) || state.SQLState() != "23502" {
		t.Errorf("unexpected error: %v", err)
	}
}
