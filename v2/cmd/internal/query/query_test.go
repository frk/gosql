package query

import (
	"testing"
)

func Test_isColumn(t *testing.T) {
	for _, tt := range []struct {
		sql  string
		want bool
	}{
		{`role`, true},
		{`role::text`, true},
		{`"Role" :: public."Role"[]`, true},
		{`total::numeric(10, 2)::text`, true},
		{`created_at::timestamp without time zone`, true},
		{`u.role`, false},
		{`u.role::text`, false},
		{`current_date::text`, false},
		{`NULL::text`, false},
		{`now()::text`, false},
		{`'x'::text`, false},
		{`role::text || 'x'`, false},
		{`a::int + b`, false},
	} {
		if got := isColumn(tt.sql); got != tt.want {
			t.Errorf("%s: got %t", tt.sql, got)
		}
	}
}

func Test_operator(t *testing.T) {
	tests := []struct{ tag, want string }{
		{"id", " = "},
		{"u.id", " = "},
		{`u."Id"::text`, " = "},
		{"u.role::public.role::text", " = "},
		{"u.name :: varchar(10)", " = "},
		{"u.total::numeric(10, 2)", " = "},
		{"u.tags::text[]", " = "},
		{"u.x::double precision", " = "},
		{"u.x::character varying(10)[]", " = "},
		{"u.created_at::timestamp(3) without time zone", " = "},
		{"u.id >", " "},
		{"u.role::text LIKE", " "},
		{"u.role::text NOT LIKE", " "},
		{"u.role::text IS DISTINCT FROM", " "},
		{"u.x::double precision >", " "},
		{"u.tags::text[] @>", " "},
		{"u.created_at::date + 1 =", " "},
		{"lower(u.email)", " "},
	}
	for _, tt := range tests {
		if got := operator(tt.tag); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.tag, got, tt.want)
		}
	}
}
