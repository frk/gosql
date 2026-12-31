package query

import (
	"fmt"
	"strconv"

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

type ErrorCode uint

const (
	_ ErrorCode = iota

	ERR_FIELD_UNKNOWN  // the query struct's field has no known meaning
	ERR_REL_MISSING    // no field with a "rel" tag
	ERR_REL_DUPLICATE  // more than one field with a "rel" tag
	ERR_REL_TAG        // not a table with an optional alias
	ERR_REL_COLUMN     // not a table's column with an optional alias
	ERR_REL_TYPE       // a function or interface that's not an iterator
	ERR_REL_EMPTY      // the record has no columns
	ERR_TAG_EMPTY      // options without a column
	ERR_TAG_COMMA      // "," used in place of ";"
	ERR_OPTION_UNKNOWN // unknown option
	ERR_COALESCE_TYPE  // no literal for the type's zero value
	ERR_WHERE_TYPE     // not a struct with fields
	ERR_WHERE_TAG      // condition without a tag
	ERR_BOOL_TAG       // not "or", or it's on the first condition
	ERR_GROUP_NAME     // "And" with the bool tag "or", or "Or" as the first condition
	ERR_COLUMN_VALUE   // "$" used with gosql.Column
	ERR_VALUE_COUNT    // the numbers of "$" and of fields don't match
	ERR_PLACEHOLDER    // "$" followed by a name or number
)

func (e ErrorCode) ident() string {
	return fmt.Sprintf("%T_%d", e, uint(e))
}

func init() {
	errors.ParseTemplate(error_template)
}

var error_template = `
{{ define "` + ERR_FIELD_UNKNOWN.ident() + `" -}}
{{pos .Field.FileAndLine}}: unexpected field {{bad .Field.Path}}
{{- end }}

{{ define "` + ERR_REL_MISSING.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Path}} has no field with a {{good "rel"}} tag
	(if it's not a query, add "gosql:ignore" to its comment)
{{- end }}

{{ define "` + ERR_REL_DUPLICATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Path}} is the second field with a "rel" tag
{{- end }}

{{ define "` + ERR_REL_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid rel tag "{{bad .Field.Tag}}" of {{.Field.Path}}
	(expected a table and an optional alias, e.g. "{{good "users u"}}")
{{- end }}

{{ define "` + ERR_REL_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: the type of {{.Field.Path}} can't be {{bad .Field.Type.String}}
	(an iterator has to be a "{{good "func(T) error"}}", or an interface with one such method)
{{- end }}

{{ define "` + ERR_REL_COLUMN.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid rel tag "{{bad .Field.Tag}}" of {{.Field.Path}}
	(expected a column with its table, e.g. "{{good "users.id"}}")
{{- end }}

{{ define "` + ERR_REL_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the type of {{bad .Field.Path}} has no fields to select
{{- end }}

{{ define "` + ERR_TAG_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the tag "{{bad .Field.Tag}}" of {{.Field.Path}} has no column
{{- end }}

{{ define "` + ERR_TAG_COMMA.ident() + `" -}}
{{pos .Field.FileAndLine}}: unexpected "," in the tag "{{bad .Field.Tag}}" of {{.Field.Path}}
	(options have to be separated from the column by "{{good ";"}}")
{{- end }}

{{ define "` + ERR_OPTION_UNKNOWN.ident() + `" -}}
{{pos .Field.FileAndLine}}: unknown option "{{bad .Value}}" in the tag of {{.Field.Path}}
{{- end }}

{{ define "` + ERR_COALESCE_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: "{{bad "coalesce"}}" of {{.Field.Path}} needs a value, e.g. "{{good "coalesce(x)"}}"
	(there's no default one for the type {{.Field.Type}})
{{- end }}

{{ define "` + ERR_WHERE_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Path}} has to be a struct with at least one field
{{- end }}

{{ define "` + ERR_WHERE_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Path}} has no sql tag
{{- end }}

{{ define "` + ERR_BOOL_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid bool tag "{{bad .Value}}" of {{.Field.Path}}
	(it can only be "{{good "or"}}", and not on the first condition)
{{- end }}

{{ define "` + ERR_GROUP_NAME.ident() + `" -}}
{{pos .Field.FileAndLine}}: the name of the group {{bad .Field.Path}} doesn't match how it's joined
	("Or" can't be the first condition, and "And" can't have the bool tag "or")
{{- end }}

{{ define "` + ERR_COLUMN_VALUE.ident() + `" -}}
{{pos .Field.FileAndLine}}: gosql.Column has no value for the "$" in "{{bad .Field.Tag}}"
{{- end }}

{{ define "` + ERR_VALUE_COUNT.ident() + `" -}}
{{pos .Field.FileAndLine}}: the sql tag "{{bad .Field.Tag}}" of {{.Field.Path}} needs one "$" for each of the struct's fields
{{- end }}

{{ define "` + ERR_PLACEHOLDER.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid placeholder in the sql tag "{{bad .Field.Tag}}" of {{.Field.Path}}
	(the value of the field is just "{{good "$"}}")
{{- end }}
`
