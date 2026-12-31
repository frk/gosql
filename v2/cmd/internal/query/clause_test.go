package query

import (
	"testing"
)

func Test_joinedRelation(t *testing.T) {
	tests := []struct{ tag, want string }{
		{"posts", "posts"},
		{"posts ON true", "posts"},
		{"public.Posts using (id)", "posts"},
		{"posts p ON p.id = 1", "p"},
		{"posts AS p ON p.id = 1", "p"},
		{`posts "P x" ON true`, "P x"},
		{"ONLY posts p ON true", "p"},
		{"LATERAL (SELECT 1 FROM a JOIN b ON true) x ON true", "x"},
		{"(SELECT 1) AS x (a, b) ON true", "x"},
		{"unnest(ARRAY[1]) ON true", "unnest"},
		{"(a JOIN b ON true) ON true", ""},
	}
	for _, tt := range tests {
		if got := joinedRelation(tt.tag); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.tag, got, tt.want)
		}
	}
}
