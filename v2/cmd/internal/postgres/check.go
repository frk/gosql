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
		if err := checkNull(ctx, conn, stmt, c, fd); err != nil {
			return nil, err
		}
	}
	for _, n := range q.NestedPtrs {
		if n.IsOptional && stmt.Keys[n] == nil {
			return nil, &Error{Code: ERR_NESTED_KEY, Field: n.Field}
		}
	}
	return stmt, nil
}

// checkNull checks that the field of the column can be NULL if the column can.
func checkNull(ctx context.Context, conn *pgx.Conn, stmt *Stmt, c *query.Column, fd pgconn.FieldDescription) error {
	n, err := nullability(ctx, conn, fd)
	if err != nil {
		return err
	}

	// The columns of an optional record are scanned only if its row isn't
	// missing, so for them the outer join of that relation doesn't matter.
	optional := c.Parent.Optional()
	isOuter := c.IsOuter
	for p := optional; p != nil; p = p.Parent.Optional() {
		if p.Relation == c.Relation {
			isOuter = false
		}
	}
	if optional != nil && optional.Relation == c.Relation &&
		n == NOT_NULL && stmt.Keys[optional] == nil {
		stmt.Keys[optional] = c
	}

	switch {
	case canScanNull(c.Type) || c.IsCoalesced:
		return nil
	case isOuter:
		return &Error{Code: ERR_COLUMN_OUTER, Field: c.Field}
	case n == NULLABLE:
		return &Error{Code: ERR_COLUMN_NULL, Field: c.Field}
	}
	return nil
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

// Nullability says whether or not a column can be NULL.
type Nullability uint

const (
	UNKNOWN Nullability = iota // the column of a view, or an expression
	NULLABLE
	NOT_NULL
)

// nullability returns the nullability of the result's column, as declared by
// its table. The effects of outer joins are not included.
func nullability(ctx context.Context, conn *pgx.Conn, fd pgconn.FieldDescription) (Nullability, error) {
	var isNotNull bool
	err := conn.QueryRow(ctx, `SELECT a.attnotnull FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		WHERE a.attrelid = $1 AND a.attnum = $2
		AND c.relkind IN ('r', 'p')
	`, fd.TableOID, int16(fd.TableAttributeNumber)).Scan(&isNotNull)
	switch {
	case err != nil && err != pgx.ErrNoRows:
		return UNKNOWN, err
	case err == pgx.ErrNoRows:
		return UNKNOWN, nil
	case isNotNull:
		return NOT_NULL, nil
	}
	return NULLABLE, nil
}
