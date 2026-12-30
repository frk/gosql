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
}

func (e *Error) Error() string {
	return errors.String(e.Code.ident(), e)
}

type ErrorCode uint

const (
	_ ErrorCode = iota

	ERR_SQL         // Postgres can't prepare the statement
	ERR_PARAM_TYPE  // the field can't be passed to the parameter
	ERR_COLUMN_TYPE // the column can't be scanned into the field
	ERR_COLUMN_NULL // the column can be NULL but the field can't
)

func (e ErrorCode) ident() string {
	return fmt.Sprintf("%T_%d", e, uint(e))
}

func init() {
	errors.ParseTemplate(error_template)
}

var error_template = `
{{ define "` + ERR_SQL.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.PgErr.Message}}, in the tag "{{bad .Field.Tag}}" of {{.Field.Path}}
{{- with .PgErr.Hint}}
	({{.}})
{{- end }}
{{- end }}

{{ define "` + ERR_PARAM_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Path}} of type {{bad .Field.Type.String}} can't be used as {{good .PgType}}
{{- end }}

{{ define "` + ERR_COLUMN_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{good .PgType}} can't be scanned into {{.Field.Path}} of type {{bad .Field.Type.String}}
{{- end }}

{{ define "` + ERR_COLUMN_NULL.ident() + `" -}}
{{pos .Field.FileAndLine}}: the column of {{.Field.Path}} can be NULL but the type {{bad .Field.Type.String}} can't
	(use a pointer, or the option "{{good "coalesce"}}")
{{- end }}
`
