// Package postgres builds the SQL statements of
// the queries and checks them with a database.
package postgres

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Check builds the statement of the query and has it prepared, but not
// executed, by the database. It then checks that the Go types of the query's
// fields can be used with the types of the statement's parameters and columns.
//
// The queries nested in the query are first checked in the same way.
func Check(ctx context.Context, conn *pgx.Conn, q *query.Query) (*Stmt, error) {
	c := &checker{ctx, conn, make(map[*query.CTE]map[string]Nullability)}
	return c.query(q, nil, nil)
}

// checker holds the state of the check of a
// single query, including those that are nested in it.
type checker struct {
	ctx  context.Context
	conn *pgx.Conn
	// The nullability of the columns, by their
	// names, of the queries that were already checked.
	nulls map[*query.CTE]map[string]Nullability
}

// query checks the query and those nested in it. The scope has the WITH clauses
// of the queries that contain it, starting with the outermost. The opScope is
// that of its set operations, it's different if the query is recursive.
func (c *checker) query(q *query.Query, scope, opScope [][]*query.CTE) (*Stmt, error) {
	for i, cte := range q.With {
		scope := append(slices.Clone(scope), q.With[:i])
		opScope := scope
		if cte.IsRecursive {
			opScope = append(slices.Clone(scope[:len(scope)-1]), q.With[:i+1])
		}
		stmt, err := c.query(cte.Query, scope, opScope)
		if err != nil {
			return nil, err
		}
		c.nulls[cte] = make(map[string]Nullability)
		for i, col := range cte.Query.Columns {
			c.nulls[cte][col.ResultName()] = stmt.nulls[i]
		}
	}
	if len(q.SetOps) == 0 {
		return c.selectStmt(q, scope)
	}

	first := *q
	first.SetOps, first.OrderBy, first.Limit, first.Offset = nil, nil, nil, nil
	firstStmt, err := c.selectStmt(&first, scope)
	if err != nil {
		return nil, err
	}
	var opStmts []*Stmt
	for _, op := range q.SetOps {
		scope := append(slices.Clone(opScope), q.With)
		stmt, err := c.query(op.Query, scope, scope)
		if err != nil {
			return nil, err
		}
		opStmts = append(opStmts, stmt)
	}

	stmt, _, err := c.prepare(q, opScope)
	if err != nil {
		return nil, err
	}
	stmt.Keys = firstStmt.Keys
	stmt.nulls = firstStmt.nulls
	for i, op := range q.SetOps {
		if !strings.HasPrefix(op.Keyword, "UNION") {
			continue // it only removes rows
		}
		if err := unionNulls(stmt, opStmts[i]); err != nil {
			return nil, err
		}
	}
	return stmt, nil
}

// unionNulls updates the nullability of the statement's columns with that of
// the columns of a UNION, and checks that the fields can be NULL if those can.
func unionNulls(stmt, op *Stmt) error {
	for i, col := range stmt.Query.Columns {
		opCol := op.Query.Columns[i]
		// If both are in an optional record, then the row is
		// missing. The other NULLs were already checked.
		isMissing := col.Parent.Optional() != nil &&
			opCol.Parent.Optional() != nil && !canScanNull(opCol.Type)

		switch n := op.nulls[i]; {
		case n == NULLABLE && !canScanNull(col.Type) && !isMissing:
			return &Error{Code: ERR_UNION_NULL, Field: opCol.Field, Target: col.Field}
		case n == NULLABLE:
			stmt.nulls[i] = NULLABLE
		case n == UNKNOWN && stmt.nulls[i] == NOT_NULL:
			stmt.nulls[i] = UNKNOWN
		}
	}
	return nil
}

// selectStmt checks a query without set operations.
// The queries of its WITH clause must be already checked.
func (c *checker) selectStmt(q *query.Query, scope [][]*query.CTE) (*Stmt, error) {
	stmt, desc, err := c.prepare(q, scope)
	if err != nil {
		return nil, err
	}
	for i, col := range q.Columns {
		n, err := c.nullability(q, scope, col, desc.Fields[i])
		if err != nil {
			return nil, err
		}
		if err := checkNull(stmt, col, n); err != nil {
			return nil, err
		}
		switch {
		case col.IsCoalesced:
			n = NOT_NULL
		case col.IsOuter:
			n = NULLABLE
		}
		stmt.nulls = append(stmt.nulls, n)
	}
	for _, n := range q.NestedPtrs {
		if n.IsOptional && stmt.Keys[n] == nil {
			return nil, &Error{Code: ERR_NESTED_KEY, Field: n.Field}
		}
	}
	return stmt, nil
}

// prepare builds the statement, has it prepared by the database, and
// checks the types of the fields used for its parameters and columns.
func (c *checker) prepare(q *query.Query, scope [][]*query.CTE) (*Stmt, *pgconn.StatementDescription, error) {
	stmt := build(q, scope)

	desc, err := c.conn.PgConn().Prepare(c.ctx, "", stmt.SQL, nil)
	var pgErr *pgconn.PgError
	switch {
	case err != nil && !errors.As(err, &pgErr):
		return nil, nil, err
	case err != nil:
		f := stmt.fieldAt(int(pgErr.Position))
		return nil, nil, &Error{Code: ERR_SQL, Field: f, PgErr: pgErr}
	}

	for i, f := range stmt.Params {
		if !canEncode(c.conn.TypeMap(), desc.ParamOIDs[i], f.Type) {
			return nil, nil, c.typeError(ERR_PARAM_TYPE, f, desc.ParamOIDs[i])
		}
	}
	for i, col := range q.Columns {
		oid := desc.Fields[i].DataTypeOID
		if !canScan(c.conn.TypeMap(), oid, col.Type) {
			return nil, nil, c.typeError(ERR_COLUMN_TYPE, col.Field, oid)
		}
	}
	return stmt, desc, nil
}

// checkNull checks that the field of the column can be NULL if the column
// can. The n is the column's nullability without the effects of outer joins.
func checkNull(stmt *Stmt, c *query.Column, n Nullability) error {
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
func (c *checker) typeError(code ErrorCode, f *query.Field, oid uint32) error {
	e := &Error{Code: code, Field: f}
	row := c.conn.QueryRow(c.ctx, `SELECT format_type($1, NULL)`, oid)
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

// nullability returns the nullability of the query's column, as declared by its
// table, or as known from the query in a WITH clause from which it's selected.
// The effects of the query's own outer joins are not included.
func (c *checker) nullability(q *query.Query, scope [][]*query.CTE, col *query.Column, fd pgconn.FieldDescription) (Nullability, error) {
	if col.IsCoalesced {
		return UNKNOWN, nil // not needed, see checkNull
	}
	if table := q.Tables[col.Relation]; table != "" {
		// the innermost query with the name is the one that's used
		for _, ctes := range slices.Backward(append(slices.Clone(scope), q.With)) {
			for _, cte := range ctes {
				if cte.TableName() == table {
					return c.nulls[cte][col.Source], nil
				}
			}
		}
	}

	var isNotNull bool
	err := c.conn.QueryRow(c.ctx, `SELECT a.attnotnull FROM pg_attribute a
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
