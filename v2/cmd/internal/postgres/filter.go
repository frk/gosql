package postgres

import (
	"context"
	"errors"
	"go/types"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5/pgconn"
)

// FilterColumn is a column of a filter with
// what's known about it from the database.
type FilterColumn struct {
	*query.FilterColumn
	// The column can only be compared with null.
	OnlyNull bool
	// The column can't be sorted by, or compared with operators like ">".
	IsUnordered bool
	// The column can be NULL.
	IsNullable bool
	// The Postgres type to which the values are converted, or an empty string.
	ArgType string
}

// CheckFilter checks the columns of the filter. The user is a query that has the
// filter and that was already checked, or nil. It's needed if the filter has columns
// of tables that are joined.
func CheckFilter(ctx context.Context, conn *Conn, f *query.Filter, user *query.Query) ([]*FilterColumn, error) {
	c := &checker{ctx: ctx, conn: conn, nulls: make(map[*query.Query]map[string]Nullability)}
	q := f.Query
	if user != nil {
		// only its relations are used
		q = &query.Query{
			Rel: user.Rel, Table: user.Table, Alias: user.Alias, Func: user.Func,
			With: user.With, Joins: user.Joins,
			Tables: user.Tables, Queries: user.Queries,
			Columns: f.Query.Columns,
		}
	}

	stmt := build(q, nil)
	desc, err := c.describe(stmt)
	var e *Error
	isUnknown := func() bool { // a joined table, or a function with arguments
		return e.PgErr.Code == "42P01" && e.Field != q.Rel ||
			e.PgErr.Code == "42883" && e.Field == q.Rel
	}
	switch {
	case user == nil && errors.As(err, &e) && isUnknown():
		return nil, &Error{Code: ERR_FILTER_UNUSED, Field: e.Field}
	case err != nil:
		return nil, err
	}
	if f.Search != nil {
		search := *q
		search.Columns = nil
		search.Where = []*query.Cond{{
			Field: f.Search,
			Parts: []string{f.Search.Tag + " @@ to_tsquery('simple', '')"},
		}}
		if _, err := c.describe(build(&search, nil)); err != nil {
			return nil, err
		}
	}

	byType := make(map[uint32]*FilterColumn)
	columns := make([]*FilterColumn, len(f.Columns))
	for i, fc := range f.Columns {
		oid := desc.Fields[i].DataTypeOID
		if byType[oid] == nil {
			if byType[oid], err = c.operators(oid); err != nil {
				return nil, err
			}
		}
		col := *byType[oid]
		col.FilterColumn = fc
		typ, err := c.pgType(oid)
		if err != nil {
			return nil, err
		}
		if !c.canEncode(typ, fc.Type) {
			col.OnlyNull = true
		}
		col.ArgType = c.argType(typ, fc.Type)

		n, err := c.nullability(q, nil, fc.Column, desc.Fields[i])
		if err != nil {
			return nil, err
		}
		// if it's not known, then the field says whether NULL is expected
		col.IsNullable = n == NULLABLE || fc.IsOuter ||
			n == UNKNOWN && (canScanNull(fc.Type) || fc.Parent != nil)
		columns[i] = &col
	}
	return columns, nil
}

// describe has the statement prepared by the database.
func (c *checker) describe(stmt *Stmt) (*pgconn.StatementDescription, error) {
	desc, err := c.conn.PgConn().Prepare(c.ctx, "", stmt.SQL, nil)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		f := stmt.fieldAt(int(pgErr.Position))
		return nil, &Error{Code: ERR_SQL, Field: f, PgErr: pgErr}
	}
	return desc, err
}

// operators finds out which operators can be used with the type.
func (c *checker) operators(oid uint32) (*FilterColumn, error) {
	var name string
	row := c.conn.QueryRow(c.ctx, `SELECT format_type($1, NULL)`, oid)
	if err := row.Scan(&name); err != nil {
		return nil, err
	}
	isValid := func(sql string) (bool, error) {
		sql = strings.ReplaceAll(sql, "?", "NULL::"+name)
		_, err := c.conn.PgConn().Prepare(c.ctx, "", sql, nil)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return false, nil
		}
		return err == nil, err
	}
	hasEqual, err := isValid("SELECT ? = $1, ? <> $1")
	if err != nil {
		return nil, err
	}
	hasOrder, err := isValid("SELECT 1 WHERE ? < $1 AND ? >= $1 ORDER BY ?")
	if err != nil {
		return nil, err
	}
	return &FilterColumn{OnlyNull: !hasEqual, IsUnordered: !hasOrder}, nil
}

// filtered checks that the query can be used with its filter,
// and it builds the statement that counts all of the rows.
func (c *checker) filtered(stmt *Stmt) error {
	q := stmt.Query
	f := q.Filter

	sql := stmt.SQL[:stmt.FilterStart] + " " + stmt.FilterKeyword + " true"
	for _, fc := range f.Columns {
		sql += " AND " + fc.Expr + " IS NULL"
	}
	if f.Search != nil {
		sql += " AND " + f.Search.Tag + " IS NULL"
	}
	if q.Kind != query.SELECT || q.IsAggregate {
		sql += stmt.SQL[stmt.FilterStart:]
	} else {
		columns, err := CheckFilter(c.ctx, c.conn, f, q)
		if err != nil {
			return err
		}
		sql += stmt.SQL[stmt.FilterStart:stmt.OrderStart]
		sep := " ORDER BY "
		for _, fc := range columns {
			if !fc.OnlyNull && !fc.IsUnordered {
				sql += sep + fc.Expr
				sep = ", "
			}
		}
		sql += stmt.SQL[stmt.OrderEnd:]
	}
	_, err := c.conn.PgConn().Prepare(c.ctx, "", sql, nil)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return &Error{Code: ERR_FILTER_SQL, Field: f.Field, PgErr: pgErr}
	}
	if err != nil || q.Total == nil {
		return err
	}

	stmt.Total = buildTotal(q)
	_, err = c.describe(stmt.Total)
	return err
}

// buildTotal builds the statement that counts the rows of the query.
func buildTotal(q *query.Query) *Stmt {
	total := *q
	total.OrderBy, total.Locks = nil, nil
	isGrouped := q.GroupBy != nil || len(q.Having) > 0 || q.Distinct != nil || q.DistinctOn != nil
	if !isGrouped {
		total.Columns = []*query.Column{{Field: q.Total, SQL: "count(*)"}}
		total.Windows = nil
		return build(&total, nil)
	}

	s := newStmt(&total)
	s.SQL = "SELECT count(*) FROM "
	s.subquery(&total)
	s.SQL += " total"
	return s
}

// FindUser returns the query of one of the statements with which the
// filter can be checked, see [CheckFilter], or nil if there's none.
func FindUser(stmts []*Stmt, f *query.Filter) *query.Query {
	for _, s := range stmts {
		q := s.Query
		if q.Kind == query.SELECT && q.Filter != nil && types.Identical(q.Filter.Type, f.Type) {
			return q
		}
	}
	return nil
}
