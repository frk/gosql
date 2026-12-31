package postgres

import (
	"fmt"

	"github.com/frk/gosql/v2/cmd/internal/errors"
	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5/pgconn"
)

// Error is an error in the SQL of a query,
// or in the Go types that are used with it.
type Error struct {
	Code ErrorCode
	// The field to which the error belongs.
	Field *query.Field
	// The error reported by Postgres, if any.
	PgErr *pgconn.PgError
	// The Postgres type that doesn't match the type of the field, if any.
	PgType string
	// The columns of the primary key, if any.
	Key string
	// The field into which the column of a UNION is scanned, if any.
	Target *query.Field
}

func (e *Error) Error() string {
	return errors.String(e.Code.ident(), e)
}

type ErrorCode uint

const (
	_ ErrorCode = iota

	ERR_SQL           // Postgres can't prepare the statement
	ERR_PARAM_TYPE    // the field can't be passed to the parameter
	ERR_COLUMN_TYPE   // the column can't be scanned into the field
	ERR_COLUMN_OUTER  // the column can be NULL because of an outer join
	ERR_NESTED_KEY    // the optional record has no NOT NULL column
	ERR_COLUMN_NULL   // the column can be NULL but the field can't
	ERR_UNNEST_ARRAY  // the column is an array, unnest would flatten it
	ERR_NO_COLUMN     // the table has no such column
	ERR_KEY_COLUMN    // the record doesn't have all of the columns of Key
	ERR_KEY_PARTIAL   // the record has only a part of the primary key
	ERR_KEY_MANY      // many records without a key
	ERR_NO_CONDITION  // UPDATE or DELETE without a condition
	ERR_ALL_CONDITION // gosql.All together with a condition
	ERR_UPDATE_EMPTY  // UPDATE that sets nothing
	ERR_RETURN_MATCH  // rows returned into a record without a key
	ERR_FILTER_SQL    // the query can't be used with its filter
	ERR_FILTER_UNUSED // a filter with a column of a table that no query joins
	ERR_UNION_NULL    // the same for a column of a UNION
)

func (e ErrorCode) ident() string {
	return fmt.Sprintf("%T_%d", e, uint(e))
}

func init() {
	errors.ParseTemplate(error_template)
}

var error_template = `
{{ define "` + ERR_SQL.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.PgErr.Message}}, in the tag "{{bad .Field.Tag}}" of {{.Field.Label}}
{{- with .PgErr.Hint}}
	({{.}})
{{- end }}
{{- end }}

{{ define "` + ERR_PARAM_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} of type {{bad .Field.Type.String}} can't be used as {{good .PgType}}
{{- end }}

{{ define "` + ERR_COLUMN_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{good .PgType}} can't be scanned into {{.Field.Label}} of type {{bad .Field.Type.String}}
{{- end }}

{{ define "` + ERR_COLUMN_OUTER.ident() + `" -}}
{{pos .Field.FileAndLine}}: the column of {{.Field.Label}} can be NULL because of an outer join but the type {{bad .Field.Type.String}} can't
	(use a pointer to it, or to the nested struct, or the option "{{good "coalesce"}}")
{{- end }}

{{ define "` + ERR_NESTED_KEY.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs a field with a {{good "NOT NULL"}} column
	(without it there's no way to tell if the row is missing because of an outer join)
{{- end }}

{{ define "` + ERR_COLUMN_NULL.ident() + `" -}}
{{pos .Field.FileAndLine}}: the column of {{.Field.Label}} can be NULL but the type {{bad .Field.Type.String}} can't
	(use a pointer, or the option "{{good "coalesce"}}")
{{- end }}

{{ define "` + ERR_UNION_NULL.ident() + `" -}}
{{pos .Field.FileAndLine}}: the column of {{.Field.Label}} can be NULL but the type {{bad .Target.Type.String}} of {{.Target.Label}} can't
	(use a pointer for both, or the option "{{good "coalesce"}}")
{{- end }}

{{ define "` + ERR_UNNEST_ARRAY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the column of {{.Field.Label}} is of type {{bad .PgType}}, arrays can't be used with unnest
{{- end }}

{{ define "` + ERR_NO_COLUMN.ident() + `" -}}
{{pos .Field.FileAndLine}}: the table has no column for the tag "{{bad .Field.Tag}}" of {{.Field.Label}}
{{- end }}

{{ define "` + ERR_KEY_COLUMN.ident() + `" -}}
{{pos .Field.FileAndLine}}: the record needs a field for each of the columns "{{bad .Field.Tag}}" of {{.Field.Label}}
{{- end }}

{{ define "` + ERR_KEY_PARTIAL.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has only some of the columns of the primary key: {{good .Key}}
	(add the others, or use {{good "gosql.Key"}})
{{- end }}

{{ define "` + ERR_KEY_MANY.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs a field with the primary key, or {{good "gosql.Key"}}
	(without it there's no way to tell which row belongs to which record)
{{- end }}

{{ define "` + ERR_NO_CONDITION.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has no primary key, and there are no conditions
	(if it's meant for all of the rows, add {{good "gosql.All"}})
{{- end }}

{{ define "` + ERR_ALL_CONDITION.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used together with Where, or with a record that has a key
{{- end }}

{{ define "` + ERR_UPDATE_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the update of {{bad .Field.Label}} has nothing to set
{{- end }}

{{ define "` + ERR_RETURN_MATCH.ident() + `" -}}
{{pos .Field.FileAndLine}}: gosql.Return can't be used, since {{bad .Field.Label}} has no key, and there can be more rows
	(use {{good "Result"}})
{{- end }}

{{ define "` + ERR_FILTER_SQL.ident() + `" -}}
{{pos .Field.FileAndLine}}: the filter {{bad .Field.Label}} can't be used with the query: {{.PgErr.Message}}
{{- if eq .PgErr.Code "42P01" }}
	(the query has to join all of the tables that are used by the filter)
{{- end }}
{{- end }}

{{ define "` + ERR_FILTER_UNUSED.ident() + `" -}}
{{pos .Field.FileAndLine}}: the table of "{{bad .Field.Tag}}", the tag of {{.Field.Label}}, is not known
	(it has to be joined by a select query in the same package that uses the filter)
{{- end }}
`
