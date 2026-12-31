package query

import (
	"fmt"
	"go/types"
	"strconv"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/errors"
)

// Error is an error in how a query struct is written.
type Error struct {
	Code ErrorCode
	// The field with the error, or the query struct itself.
	Field *Field
	// The part of the tag that's wrong, may be empty.
	Value string
}

func (e *Error) Error() string {
	return errors.String(e.Code.ident(), e)
}

// FileAndLine returns the field's position in the "file:line" format.
func (f *Field) FileAndLine() string {
	return f.Pos.Filename + ":" + strconv.Itoa(f.Pos.Line)
}

// Label returns the name for the field to be used in
// error messages: its path, or, if it's blank, its type.
func (f *Field) Label() string {
	if f.Path == "_" || strings.HasSuffix(f.Path, "._") {
		name := func(p *types.Package) string { return p.Name() }
		return types.TypeString(f.Type, name)
	}
	return f.Path
}

type ErrorCode uint

const (
	_ ErrorCode = iota

	ERR_FIELD_UNKNOWN    // the query struct's field has no known meaning
	ERR_REL_MISSING      // no field with a "rel" tag
	ERR_REL_DUPLICATE    // more than one field with a "rel" tag
	ERR_REL_TAG          // not a table with an optional alias
	ERR_REL_COLUMN       // not a table's column with an optional alias
	ERR_REL_TYPE         // a function or interface that's not an iterator
	ERR_REL_EMPTY        // the record has no columns
	ERR_TAG_EMPTY        // options without a column
	ERR_TAG_COMMA        // "," used in place of ";"
	ERR_OPTION_UNKNOWN   // unknown option
	ERR_COALESCE_TYPE    // no literal for the type's zero value
	ERR_STRUCT_TYPE      // Where, Join, or a group, is not a struct with fields
	ERR_TAG_MISSING      // condition, or directive, without a tag
	ERR_BOOL_TAG         // not "or", or it's on the first condition
	ERR_GROUP_NAME       // "And" with the bool tag "or", or "Or" as the first condition
	ERR_NO_VALUE         // "$" in a tag that has no value
	ERR_VALUE_COUNT      // the numbers of "$" and of fields don't match
	ERR_FIELD_UNEXPORTED // the field of another package's type is not accessible
	ERR_NESTED_TYPE      // "*" on something other than a struct
	ERR_NESTED_RECURSIVE // the struct contains itself
	ERR_JOIN_TYPE        // not a join directive
	ERR_CLAUSE_DUPLICATE // more than one of the same clause
	ERR_LIMIT_TYPE       // not an integer or a pointer to one
	ERR_LIMIT_DEFAULT    // not a number, or the field is a pointer
	ERR_AGGREGATE_TYPE   // Count is not an integer, or Exists not a bool
	ERR_CLAUSE_AGGREGATE // clause that makes no sense with Count or Exists
	ERR_WITH_NAME        // the tag of a query in With is not a name
	ERR_COLUMN_UNNAMED   // expression without a name in a query in With
	ERR_INTERSECT_ORDER  // Intersect after another set operation
	ERR_PLACEHOLDER      // "$" followed by a name or number
)

func (e ErrorCode) ident() string {
	return fmt.Sprintf("%T_%d", e, uint(e))
}

func init() {
	errors.ParseTemplate(error_template)
}

var error_template = `
{{ define "` + ERR_FIELD_UNKNOWN.ident() + `" -}}
{{pos .Field.FileAndLine}}: unexpected field {{bad .Field.Label}}
{{- end }}

{{ define "` + ERR_REL_MISSING.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has no field with a {{good "rel"}} tag
{{- if not .Field.Type}}
	(if it's not a query, add "gosql:ignore" to its comment)
{{- end }}
{{- end }}

{{ define "` + ERR_REL_DUPLICATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is the second field with a "rel" tag
{{- end }}

{{ define "` + ERR_REL_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid rel tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected a table and an optional alias, e.g. "{{good "users u"}}")
{{- end }}

{{ define "` + ERR_REL_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: the type of {{.Field.Label}} can't be {{bad .Field.Type.String}}
	(an iterator has to be a "{{good "func(T) error"}}", or an interface with one such method)
{{- end }}

{{ define "` + ERR_REL_COLUMN.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid rel tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected a column with its table, e.g. "{{good "users.id"}}")
{{- end }}

{{ define "` + ERR_REL_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the type of {{bad .Field.Label}} has no fields to select
{{- end }}

{{ define "` + ERR_TAG_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the tag "{{bad .Field.Tag}}" of {{.Field.Label}} has no column
{{- end }}

{{ define "` + ERR_TAG_COMMA.ident() + `" -}}
{{pos .Field.FileAndLine}}: unexpected "," in the tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(options have to be separated from the column by "{{good ";"}}")
{{- end }}

{{ define "` + ERR_OPTION_UNKNOWN.ident() + `" -}}
{{pos .Field.FileAndLine}}: unknown option "{{bad .Value}}" in the tag of {{.Field.Label}}
{{- end }}

{{ define "` + ERR_COALESCE_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: "{{bad "coalesce"}}" of {{.Field.Label}} needs a value, e.g. "{{good "coalesce(x)"}}"
	(there's no default one for the type {{.Field.Type}})
{{- end }}

{{ define "` + ERR_STRUCT_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has to be a struct with at least one field
{{- end }}

{{ define "` + ERR_TAG_MISSING.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has no sql tag
{{- end }}

{{ define "` + ERR_BOOL_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid bool tag "{{bad .Value}}" of {{.Field.Label}}
	(it can only be "{{good "or"}}", and not on the first condition)
{{- end }}

{{ define "` + ERR_GROUP_NAME.ident() + `" -}}
{{pos .Field.FileAndLine}}: the name of the group {{bad .Field.Label}} doesn't match how it's joined
	("Or" can't be the first condition, and "And" can't have the bool tag "or")
{{- end }}

{{ define "` + ERR_NO_VALUE.ident() + `" -}}
{{pos .Field.FileAndLine}}: there's no value for the "$" in the sql tag "{{bad .Field.Tag}}"
{{- end }}

{{ define "` + ERR_VALUE_COUNT.ident() + `" -}}
{{pos .Field.FileAndLine}}: the sql tag "{{bad .Field.Tag}}" of {{.Field.Label}} needs one "$" for each of the struct's fields
{{- end }}

{{ define "` + ERR_FIELD_UNEXPORTED.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is not exported by its package
{{- end }}

{{ define "` + ERR_NESTED_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} with the tag "{{.Field.Tag}}" can't be of type {{bad .Field.Type.String}}
	(expected a struct or a pointer to a struct)
{{- end }}

{{ define "` + ERR_NESTED_RECURSIVE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is nested in a struct of the same type
{{- end }}

{{ define "` + ERR_JOIN_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is not a join
	(expected one, e.g. {{good "gosql.LeftJoin"}})
{{- end }}

{{ define "` + ERR_CLAUSE_DUPLICATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is the second one of its kind
{{- end }}

{{ define "` + ERR_LIMIT_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} can't be of type {{bad .Field.Type.String}}
	(expected an integer or a pointer to one)
{{- end }}

{{ define "` + ERR_LIMIT_DEFAULT.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid default "{{bad .Field.Tag}}" of {{.Field.Label}}
	(it has to be a number, and the field can't be a pointer)
{{- end }}

{{ define "` + ERR_AGGREGATE_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} can't be of type {{bad .Field.Type.String}}
	(expected {{if eq .Field.Name "Count"}}an integer{{else}}a bool{{end}}, to select a column use another name)
{{- end }}

{{ define "` + ERR_CLAUSE_AGGREGATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used with {{.Value}}
{{- end }}

{{ define "` + ERR_WITH_NAME.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid sql tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected the name of the query, e.g. "{{good "stats"}}")
{{- end }}

{{ define "` + ERR_COLUMN_UNNAMED.ident() + `" -}}
{{pos .Field.FileAndLine}}: the expression "{{bad .Field.Tag}}" of {{.Field.Label}} needs a name
	(add one, e.g. "{{good "count(*) AS total"}}", so that the other queries can use it)
{{- end }}

{{ define "` + ERR_INTERSECT_ORDER.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't follow {{.Value}}, because INTERSECT is executed first
	(put it into {{good .Value}}, or before it)
{{- end }}

{{ define "` + ERR_PLACEHOLDER.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid placeholder in the sql tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(the value of the field is just "{{good "$"}}")
{{- end }}
`
