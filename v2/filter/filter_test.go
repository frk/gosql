package filter

import (
	"errors"
	"testing"
	"time"

	"github.com/frk/compare"
)

type status int

func (s *status) UnmarshalText(b []byte) error {
	if string(b) != "open" {
		return errors.New("unknown status")
	}
	*s = 7
	return nil
}

var columns = Columns{
	"id":       {SQL: "f.id", Value: Value[int]},
	"org.name": {SQL: "o.name", Value: Value[string], NullsLast: true},
	"created":  {SQL: "f.created_at", Value: Value[time.Time]},
	"public":   {SQL: "f.is_public", Value: Value[bool], Unordered: true},
	"status":   {SQL: "f.status", Value: Value[status]},
	"data":     {SQL: "f.data", OnlyNull: true},
}

func Test_ParseFilter(t *testing.T) {
	const own = "\n\tAND f.org_id = $2"
	tests := []struct {
		filter string
		where  string
		args   []any
		err    string
	}{
		{filter: "", where: own},
		{filter: " ;, ", where: own},
		{filter: "id:5", where: "\n\tAND (f.id = $2)\n\tAND f.org_id = $3", args: []any{5}},
		// an OR must not get around the condition
		{filter: "id:5,id:>0", where: "\n\tAND (f.id = $2 OR f.id > $3)\n\tAND f.org_id = $4", args: []any{5, 0}},
		{
			filter: `(id:<=1;org.name:!"x\"y"),public:true`,
			where:  "\n\tAND ((f.id <= $2 AND o.name <> $3) OR f.is_public = $4)\n\tAND f.org_id = $5",
			args:   []any{1, `x"y`, true},
		},
		{filter: "data:null;id:!null", where: "\n\tAND (f.data IS NULL AND f.id IS NOT NULL)" + own},
		{filter: `status:"open"`, where: "\n\tAND (f.status = $2)\n\tAND f.org_id = $3", args: []any{status(7)}},

		{filter: "x:1", err: `filter: "x": unknown key`},
		{filter: "id:5,x:1", err: `filter: "x": unknown key`},
		{filter: "id:1.5", err: `filter: "id": invalid value: json: cannot unmarshal number 1.5 into Go value of type int`},
		{filter: `status:"x"`, err: `filter: "status": invalid value: unknown status`},
		{filter: `data:"x"`, err: `filter: "data": it can only be compared with null`},
		{filter: `public:>1`, err: `filter: "public": it can only be compared with : and :!`},
		{filter: "id:1(id:2)", err: `filter: missing "," or ";" before "("`},
		{filter: "(id:1;)", err: `filter: missing condition before ")"`},
	}
	for _, tt := range tests {
		t.Run(tt.filter, func(t *testing.T) {
			var p Params
			err := ParseFilter(&p, columns, tt.filter)
			if tt.err != "" {
				if err == nil || err.Error() != tt.err {
					t.Errorf("got=%v\nwant=%s", err, tt.err)
				}
				if len(p.conds) > 0 {
					t.Error("there are conditions despite the error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			Add(&p, "f.org_id", EQ, 9)
			where, args, err := Where(&p, "AND", []any{"first"})
			if err != nil {
				t.Fatal(err)
			}
			if where != tt.where {
				t.Errorf("got=%s\nwant=%s", where, tt.where)
			}
			want := append(append([]any{"first"}, tt.args...), 9)
			if err := compare.Compare(args, want); err != nil {
				t.Error(err)
			}
		})
	}

	// a time is the number of seconds, or the same as in JSON
	for _, filter := range []string{`created:>d86400`, `created:>"1970-01-02T00:00:00Z"`} {
		var p Params
		if err := ParseFilter(&p, columns, filter); err != nil {
			t.Fatal(err)
		}
		if got := p.conds[0].values[0].(time.Time); got.Unix() != 86400 {
			t.Errorf("unexpected time: %v", got)
		}
	}
}

func Test_ParseSort(t *testing.T) {
	var p Params
	if err := ParseSort(&p, columns, "-org.name, id,,"); err != nil {
		t.Fatal(err)
	}
	want := "\n\tORDER BY o.name DESC NULLS LAST, f.id, f.x DESC"
	if got := OrderBy(&p, "f.x DESC"); got != want {
		t.Errorf("got=%s\nwant=%s", got, want)
	}
	if got := OrderBy(new(Params), "f.x DESC"); got != "\n\tORDER BY f.x DESC" {
		t.Errorf("got=%s", got)
	}
	for _, sort := range []string{"x", "id,-x", "public", "data", "id DESC"} {
		if err := ParseSort(&p, columns, sort); err == nil {
			t.Errorf("%q: expected an error", sort)
		}
	}
	if got := OrderBy(&p, ""); got != "\n\tORDER BY o.name DESC NULLS LAST, f.id" {
		t.Errorf("got=%s", got)
	}
}

func Test_Add(t *testing.T) {
	var p Params
	name := "x"
	Add(&p, "a", EQ, (*string)(nil))
	Add(&p, "b", NE, (*string)(nil))
	Add(&p, "c", GE, &name)
	where, args, err := Where(&p, "WHERE", nil)
	if err != nil || len(args) != 1 {
		t.Fatal(err, args)
	}
	if want := "\n\tWHERE a IS NULL\n\tAND b IS NOT NULL\n\tAND c >= $1"; where != want {
		t.Errorf("got=%s\nwant=%s", where, want)
	}

	for _, op := range []Op{GT, "= 1 OR 1 ="} {
		var p Params
		Add(&p, "a", op, (*string)(nil))
		if _, _, err := Where(&p, "WHERE", nil); err == nil {
			t.Errorf("%q: expected an error", op)
		}
	}
}

func Test_Search(t *testing.T) {
	var p Params
	Search(&p, "f.doc", "  ")
	Search(&p, "f.doc", ` red  o'x\ `)
	where, args, _ := Where(&p, "WHERE", nil)
	if want := "\n\tWHERE f.doc @@ to_tsquery('simple', $1)"; where != want {
		t.Errorf("got=%s\nwant=%s", where, want)
	}
	if err := compare.Compare(args, []any{`'red':* & 'o''x\\':*`}); err != nil {
		t.Error(err)
	}
}

func Test_Limit(t *testing.T) {
	tests := []struct {
		limit, offset, page int
		sql                 string
		args                []any
		isComplete          bool // with 5 rows
	}{
		{0, 0, 0, "", []any{"a"}, true},
		{5, 0, 0, "\n\tLIMIT $2", []any{"a", 5}, false},
		{6, 0, 1, "\n\tLIMIT $2", []any{"a", 6}, true},
		{6, 0, 3, "\n\tLIMIT $2\n\tOFFSET $3", []any{"a", 6, 12}, false},
		{6, 2, 3, "\n\tLIMIT $2\n\tOFFSET $3", []any{"a", 6, 2}, false},
		{0, 2, 0, "\n\tOFFSET $2", []any{"a", 2}, false},
	}
	for _, tt := range tests {
		var p Params
		p.Limit(tt.limit)
		p.Offset(tt.offset)
		p.Page(tt.page)
		sql, args := Limit(&p, []any{"a"})
		if sql != tt.sql || IsComplete(&p, 5) != tt.isComplete {
			t.Errorf("%+v: got %q, %t", tt, sql, IsComplete(&p, 5))
		}
		if err := compare.Compare(args, tt.args); err != nil {
			t.Error(err)
		}
	}
}

func Test_WriteWhere(t *testing.T) {
	var p Params
	if _, _, err := WriteWhere(&p, "WHERE", nil, false); err != ErrEmpty {
		t.Errorf("unexpected error: %v", err)
	}
	if where, _, err := WriteWhere(&p, "WHERE", nil, true); err != nil || where != "" {
		t.Errorf("unexpected result: %q, %v", where, err)
	}
	Add(&p, "a", EQ, 1)
	if _, _, err := WriteWhere(&p, "WHERE", nil, false); err != nil {
		t.Error(err)
	}
	p.Limit(1)
	if _, _, err := WriteWhere(&p, "WHERE", nil, true); err != ErrPaging {
		t.Errorf("unexpected error: %v", err)
	}
}
