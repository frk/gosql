package query

import (
	"testing"

	"github.com/frk/compare"
)

func Test_splitTag(t *testing.T) {
	tests := []struct {
		tag  string
		sql  string
		opts []string
	}{
		{"id", "id", nil},
		{"id;", "id", nil},
		{"id; -w , nullempty", "id", []string{"-w", "nullempty"}},
		{"concat(a, ';')", "concat(a, ';')", nil},
		{`";,"`, `";,"`, nil},
		{"ARRAY[a, b]", "ARRAY[a, b]", nil},
		{`E'\';,';-w`, `E'\';,'`, []string{"-w"}},
		{"'it''s; ok';-w", "'it''s; ok'", []string{"-w"}},
		{"$x$;$x$;-w", "$x$;$x$", []string{"-w"}},
		{"a;coalesce(f(1, ','))", "a", []string{"coalesce(f(1, ','))"}},
	}
	for _, tt := range tests {
		sql, opts, err := splitTag(&Field{Tag: tt.tag})
		if err != nil {
			t.Errorf("%s: %v", tt.tag, err)
		}
		if err := compare.Compare(sql, tt.sql); err != nil {
			t.Errorf("%s: %v", tt.tag, err)
		}
		if err := compare.Compare(opts, tt.opts); err != nil {
			t.Errorf("%s: %v", tt.tag, err)
		}
	}
}

func Test_splitValues(t *testing.T) {
	tests := []struct {
		tag  string
		want []string
	}{
		{"u.id >", []string{"u.id >"}},
		{"$ = ANY(tags)", []string{"", " = ANY(tags)"}},
		{"a = $ OR b = $", []string{"a = ", " OR b = ", ""}},
		{"now() - $::interval", []string{"now() - ", "::interval"}},
		{"a = '$' || $", []string{"a = '$' || ", ""}},
	}
	for _, tt := range tests {
		got, err := splitValues(&Field{Tag: tt.tag})
		if err != nil {
			t.Errorf("%s: %v", tt.tag, err)
		}
		if err := compare.Compare(got, tt.want); err != nil {
			t.Errorf("%s: %v", tt.tag, err)
		}
	}
}

func Test_hasOr(t *testing.T) {
	tests := []struct {
		sql  string
		want bool
	}{
		{"a = 1 or b = 2", true},
		{"a = 1 OR(b = 2)", true},
		{"(a = 1 OR b = 2)", false},
		{"a = ' OR '", false},
		{"color = 1 AND order_id = 2 AND x_or = 3", false},
	}
	for _, tt := range tests {
		if got := hasOr(tt.sql); got != tt.want {
			t.Errorf("%s: got %t", tt.sql, got)
		}
	}
}
