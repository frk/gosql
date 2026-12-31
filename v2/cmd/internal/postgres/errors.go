package postgres

import (
	"context"

	"github.com/frk/gosql/v2/cmd/internal/errors"
	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5"
)

// CheckErrorMap checks that the constraints, and the NOT
// NULL columns, whose errors are mapped exist in the database.
func CheckErrorMap(ctx context.Context, conn *pgx.Conn, m *query.ErrorMap) error {
	var errs errors.List
	for _, f := range m.Constraints {
		var exists, isDeferred bool
		// the same name can be used in more than one table
		row := conn.QueryRow(ctx, `SELECT count(*) > 0, COALESCE(bool_and(is_deferred), false) FROM (
			SELECT condeferred AS is_deferred FROM pg_constraint WHERE conname = $1
			UNION ALL
			SELECT NOT indimmediate FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
			WHERE i.indisunique AND c.relname = $1
		) x`, f.Tag)
		switch err := row.Scan(&exists, &isDeferred); {
		case err != nil:
			return err
		case !exists:
			errs.Add(&Error{Code: ERR_ERRORS_CONSTRAINT, Field: f})
		case isDeferred:
			errs.Add(&Error{Code: ERR_ERRORS_DEFERRED, Field: f})
		}
	}
	for _, f := range m.NotNull {
		var exists bool
		row := conn.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM pg_attribute a
			JOIN pg_class c ON c.oid = a.attrelid
			JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE a.attnotnull AND a.attnum > 0
			AND $1 IN (concat_ws('.', c.relname, a.attname), concat_ws('.', n.nspname, c.relname, a.attname))
		)`, f.Tag)
		if err := row.Scan(&exists); err != nil {
			return err
		}
		if !exists {
			errs.Add(&Error{Code: ERR_ERRORS_NOT_NULL, Field: f})
		}
	}
	return errs.Err()
}
