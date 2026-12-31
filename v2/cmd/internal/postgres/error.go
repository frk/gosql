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
	// The field into which the column of a UNION is scanned, if any.
	Target *query.Field
}

func (e *Error) Error() string {
	return errors.String(e.Code.ident(), e)
}

type ErrorCode uint

const (
	_ ErrorCode = iota

	ERR_SQL          // Postgres can't prepare the statement
	ERR_PARAM_TYPE   // the field can't be passed to the parameter
	ERR_COLUMN_TYPE  // the column can't be scanned into the field
	ERR_COLUMN_OUTER // the column can be NULL because of an outer join
	ERR_NESTED_KEY   // the optional record has no NOT NULL column
	ERR_COLUMN_NULL  // the column can be NULL but the field can't
	ERR_UNNEST_ARRAY // the column is an array, unnest would flatten it
	ERR_UNION_NULL   // the same for a column of a UNION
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
`
