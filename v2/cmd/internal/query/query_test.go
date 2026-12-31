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
