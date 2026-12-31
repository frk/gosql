package query

import (
	"testing"

	"github.com/frk/compare"
)

func Test_splitRaw(t *testing.T) {
	tests := []struct {
		sql          string
		parts        []string
		placeholders []int
	}{
		{"SELECT 1", []string{"SELECT 1"}, nil},
		{"SELECT 1 ; -- $1;\n /* ; */", []string{"SELECT 1"}, nil},
		{"-- a\nSELECT 1", []string{"-- a\nSELECT 1"}, nil},
		{"-- a", []string{""}, nil},
		{"/* a", []string{""}, nil},
		{"SELECT 1; SELECT 2;", []string{"SELECT 1; SELECT 2"}, nil},
		{"$2 + $10::int", []string{"", " + ", "::int"}, []int{2, 10}},
		{"$1;", []string{"", ""}, []int{1}},
		{"a$1 + é$1 + $1", []string{"a$1 + é$1 + ", ""}, []int{1}},
		{"/* /* $1 */ $2 */ $3", []string{"/* /* $1 */ $2 */ ", ""}, []int{3}},
		{"'$1;''--' || $2", []string{"'$1;''--' || ", ""}, []int{2}},
		{`"$1--" || $2`, []string{`"$1--" || `, ""}, []int{2}},
		{"$$ $1; $$ || $x$ $2 $$ $x$ || $3", []string{"$$ $1; $$ || $x$ $2 $$ $x$ || ", ""}, []int{3}},
		{`E'\'$1' || $2`, []string{`E'\'$1' || `, ""}, []int{2}},
		{`a LIKE'\' || $2`, []string{`a LIKE'\' || `, ""}, []int{2}},
		{"a-$1/$2", []string{"a-", "/", ""}, []int{1, 2}},
	}
	for _, tt := range tests {
		parts, placeholders := splitRaw(tt.sql)
		if err := compare.Compare(parts, tt.parts); err != nil {
			t.Errorf("%q: %v", tt.sql, err)
		}
		if err := compare.Compare(placeholders, tt.placeholders); err != nil {
			t.Errorf("%q: %v", tt.sql, err)
		}
	}
}
