// Package postgres builds the SQL statements of
// the queries and checks them with a database.
package postgres

import (
	"context"
	"errors"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Check builds the statement of the query and has it prepared, but not
// executed, by the database. It then checks that the Go types of the query's
// fields can be used with the types of the statement's parameters and columns.
func Check(ctx context.Context, conn *pgx.Conn, q *query.Query) (*Stmt, error) {
	stmt := build(q)

	desc, err := conn.PgConn().Prepare(ctx, "", stmt.SQL, nil)
	var pgErr *pgconn.PgError
	switch {
	case err != nil && !errors.As(err, &pgErr):
		return nil, err
	case err != nil:
		f := stmt.fieldAt(int(pgErr.Position))
		return nil, &Error{Code: ERR_SQL, Field: f, PgErr: pgErr}
	}

	for i, f := range stmt.Params {
		if !canEncode(conn.TypeMap(), desc.ParamOIDs[i], f.Type) {
			return nil, typeError(ctx, conn, ERR_PARAM_TYPE, f, desc.ParamOIDs[i])
		}
	}
	for i, c := range q.Columns {
		fd := desc.Fields[i]
		if !canScan(conn.TypeMap(), fd.DataTypeOID, c.Type) {
			return nil, typeError(ctx, conn, ERR_COLUMN_TYPE, c.Field, fd.DataTypeOID)
		}
		if canScanNull(c.Type) {
			continue
		}
		nullable, err := isNullable(ctx, conn, fd)
		if err != nil {
			return nil, err
		}
		if nullable {
			return nil, &Error{Code: ERR_COLUMN_NULL, Field: c.Field}
		}
	}
	return stmt, nil
}

// typeError returns the error for a field
// whose type can't be used with the Postgres type.
func typeError(ctx context.Context, conn *pgx.Conn, code ErrorCode, f *query.Field, oid uint32) error {
	e := &Error{Code: code, Field: f}
	row := conn.QueryRow(ctx, `SELECT format_type($1, NULL)`, oid)
	if err := row.Scan(&e.PgType); err != nil {
		return err
	}
	return e
}

// isNullable reports whether or not the result's column is known to be
// nullable. That's known only for the columns of tables, not for those
// of views and not for the results of expressions.
func isNullable(ctx context.Context, conn *pgx.Conn, fd pgconn.FieldDescription) (nullable bool, err error) {
	err = conn.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		WHERE a.attrelid = $1 AND a.attnum = $2
		AND c.relkind IN ('r', 'p') AND NOT a.attnotnull
	)`, fd.TableOID, int16(fd.TableAttributeNumber)).Scan(&nullable)
	return nullable, err
}
