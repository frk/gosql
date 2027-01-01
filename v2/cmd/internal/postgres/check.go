// Package postgres builds the SQL statements of
// the queries and checks them with a database.
package postgres

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Conn is the connection to the database that checks the queries.
type Conn struct {
	*pgx.Conn
	// Indicates whether the code is generated for database/sql.
	ForSQL bool
}

// Check builds the statement of the query and has it prepared, but not
// executed, by the database. It then checks that the Go types of the query's
// fields can be used with the types of the statement's parameters and columns.
//
// The queries nested in the query are first checked in the same way.
func Check(ctx context.Context, conn *Conn, q *query.Query) (*Stmt, error) {
	c := &checker{ctx: ctx, conn: conn, nulls: make(map[*query.Query]map[string]Nullability)}
	stmt, err := c.query(q, nil, nil)
	if err != nil {
		return nil, err
	}
	stmt.IsVolatile = c.isVolatile
	if q.Filter == nil {
		return stmt, nil
	}
	return stmt, c.filtered(stmt)
}

// checker holds the state of the check of a
// single query, including those that are nested in it.
type checker struct {
	ctx  context.Context
	conn *Conn
	// The nullability of the columns, by their
	// names, of the queries that were already checked.
	nulls map[*query.Query]map[string]Nullability
	// Indicates whether one of the functions is VOLATILE.
	isVolatile bool
}

// query checks the query and those nested in it. The scope has the levels in
// which the query is nested, starting with the outermost. The opScope is that
// of its set operations, it's different if the query is recursive.
func (c *checker) query(q *query.Query, scope, opScope []level) (*Stmt, error) {
	if q.Raw != nil {
		return c.columns(q, scope, opScope)
	}
	if err := c.functions(q); err != nil {
		return nil, err
	}
	if q.Kind == query.UPDATE || q.Kind == query.DELETE {
		if err := c.matchRecord(q); err != nil {
			return nil, err
		}
	}
	if q.Kind == query.MERGE {
		if err := c.matchMerge(q, len(scope) > 0); err != nil {
			return nil, err
		}
	}
	if err := c.lists(q); err != nil {
		return nil, err
	}
	if err := c.nestedQueries(q, scope); err != nil {
		return nil, err
	}
	if err := c.setRowTypes(q); err != nil {
		return nil, err
	}
	if q.Limit != nil && q.Limit.IsAdded {
		isOneRow, err := c.isOneRow(q)
		if err != nil {
			return nil, err
		}
		if isOneRow {
			q.Limit = nil
		}
	}
	stmt, err := c.columns(q, scope, opScope)
	if err != nil {
		return nil, err
	}
	if err := c.defaults(q); err != nil {
		return nil, err
	}
	return stmt, nil
}

// isOneRow reports whether the query has aggregates and no GROUP BY, so that the
// result is always a single row. It's found out by ordering the query by the whole
// row of its table, for which Postgres then has a specific error.
func (c *checker) isOneRow(q *query.Query) (bool, error) {
	if q.GroupBy != nil || len(q.SetOps) > 0 {
		return false, nil
	}
	name := relation(q)
	order := *q.Rel
	order.Tag = name[strings.LastIndex(name, ".")+1:] + " IS NULL"
	ordered := *q
	ordered.OrderBy = &order

	const groupingError = "42803"
	_, err := c.conn.PgConn().Prepare(c.ctx, "", build(&ordered, nil).SQL, nil)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) { // others are reported later
		return pgErr.Code == groupingError, nil
	}
	return false, err
}

// columns checks the query, like the stmt method, and
// stores the nullability of its columns for the other queries.
func (c *checker) columns(q *query.Query, scope, opScope []level) (*Stmt, error) {
	stmt, err := c.stmt(q, scope, opScope)
	if err != nil {
		return nil, err
	}
	c.nulls[q] = make(map[string]Nullability)
	columns := q.Columns
	if stmt.all != nil {
		columns = stmt.all
	}
	for i, col := range columns {
		c.nulls[q][col.ResultName()] = stmt.nulls[i]
	}
	return stmt, nil
}

// nestedQueries checks the queries nested in the clauses of q.
func (c *checker) nestedQueries(q *query.Query, scope []level) error {
	for i, cte := range q.With {
		opLevel := level{ctes: q.With[:i]}
		if cte.IsRecursive {
			opLevel.ctes = q.With[:i+1]
		}
		_, err := c.query(cte.Query, inner(scope, level{ctes: q.With[:i]}), inner(scope, opLevel))
		if err != nil {
			return err
		}
	}
	switch q.Kind {
	case query.INSERT:
		return c.insertQueries(q, scope)
	case query.UPDATE, query.DELETE:
		return c.updateQueries(q, scope)
	case query.MERGE:
		return c.mergeQueries(q, scope)
	}
	if err := c.joinedQueries(q, scope); err != nil {
		return err
	}
	scope = inner(scope, level{q.With, q, len(q.Joins)})
	return c.subqueries(slices.Concat(q.Where, q.Having), scope)
}

// joinedQueries checks the queries that are joined, or in the joins' conditions.
func (c *checker) joinedQueries(q *query.Query, scope []level) error {
	for i, j := range q.Joins {
		if j.Query != nil {
			l := level{ctes: q.With}
			if j.IsLateral {
				l.outer, l.joins = q, i
			}
			if _, err := c.query(j.Query, inner(scope, l), inner(scope, l)); err != nil {
				return err
			}
		}
		if err := c.subqueries(j.On, inner(scope, level{q.With, q, i + 1})); err != nil {
			return err
		}
	}
	return nil
}

// insertQueries checks the queries nested in the clauses of an INSERT.
func (c *checker) insertQueries(q *query.Query, scope []level) error {
	if q.Select != nil {
		scope := inner(scope, level{ctes: q.With})
		if _, err := c.query(q.Select, scope, scope); err != nil {
			return err
		}
	}
	from, err := c.fromQueries(q, scope)
	if err != nil {
		return err
	}
	fromScope := inner(scope, level{q.With, from, len(from.Joins)})
	if err := c.subqueries(slices.Concat(q.Set, q.Where), fromScope); err != nil {
		return err
	}
	if q.OnConflict == nil {
		return nil
	}

	// the relations that can be used are the table and "excluded"
	excluded := *q.Rel
	excluded.Tag = q.Table + " excluded"
	outer := &query.Query{Rel: q.Rel, Table: q.Table, Alias: q.Alias,
		Joins: []*query.Join{{Field: &excluded, Keyword: "CROSS JOIN"}}}
	conds := slices.Concat(q.OnConflict.Set, q.OnConflict.Where)
	return c.subqueries(conds, inner(scope, level{q.With, outer, 1}))
}

// subqueries checks the queries in the conditions.
func (c *checker) subqueries(conds []*query.Cond, scope []level) error {
	for _, cond := range conds {
		if cond.Query != nil {
			if _, err := c.query(cond.Query, scope, scope); err != nil {
				return err
			}
		}
		if err := c.subqueries(cond.Group, scope); err != nil {
			return err
		}
	}
	return nil
}

// inner returns the scope with the level added to it.
func inner(scope []level, l level) []level {
	return append(slices.Clone(scope), l)
}

// stmt checks the query, those nested in its clauses must be already
// checked. The scopes are the same as those of the query method.
func (c *checker) stmt(q *query.Query, scope, opScope []level) (*Stmt, error) {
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
		scope := inner(opScope, level{ctes: q.With})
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
func (c *checker) selectStmt(q *query.Query, scope []level) (*Stmt, error) {
	stmt, desc, err := c.prepare(q, scope)
	if err != nil {
		return nil, err
	}
	columns := q.Columns
	if len(columns) == 1 && columns[0].IsAll {
		stmt.all = allColumns(columns[0], desc.Fields)
		columns = stmt.all
	}
	for i, col := range columns {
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

// allColumns returns the columns for which "*" stands. They have no fields of
// their own, and they're not read, so there are no types to be checked.
func allColumns(all *query.Column, fields []pgconn.FieldDescription) []*query.Column {
	columns := make([]*query.Column, len(fields))
	for i, fd := range fields {
		col := *all
		col.Name = pgx.Identifier{fd.Name}.Sanitize()
		col.Source = fd.Name
		col.IsUnread = true
		columns[i] = &col
	}
	return columns
}

// prepare builds the statement, has it prepared by the database, and
// checks the types of the fields used for its parameters and columns.
func (c *checker) prepare(q *query.Query, scope []level) (*Stmt, *pgconn.StatementDescription, error) {
	stmt := build(q, scope)

	desc, err := c.conn.PgConn().Prepare(c.ctx, "", stmt.SQL, nil)
	var pgErr *pgconn.PgError
	switch {
	case err != nil && !errors.As(err, &pgErr):
		return nil, nil, err
	case err != nil:
		f := stmt.fieldAt(int(pgErr.Position))
		if raw := q.Raw; raw != nil && raw.File != "" && pgErr.Position > 0 {
			pos := raw.File + ":" + strconv.Itoa(stmt.rawLine(int(pgErr.Position)))
			return nil, nil, &Error{Code: ERR_RAW_SQL, Field: f, PgErr: pgErr, FileAndLine: pos}
		}
		return nil, nil, &Error{Code: ERR_SQL, Field: f, PgErr: pgErr}
	}

	for i, f := range stmt.Params {
		typ, err := c.pgType(desc.ParamOIDs[i])
		if err != nil {
			return nil, nil, err
		}
		if stmt.IsArray(f) {
			// the type of its elements was already checked
			stmt.ParamTypes = append(stmt.ParamTypes, typ.name)
			continue
		}
		stmt.ParamTypes = append(stmt.ParamTypes, c.argType(typ, f.Type))
		if !c.canEncode(typ, f.Type) {
			code := ERR_PARAM_TYPE
			if isOverloadedArg(q, f) {
				code = ERR_ARG_TYPE
			}
			return nil, nil, c.typeError(code, f, desc.ParamOIDs[i])
		}
	}
	if q.Func != nil && !q.IsRecord && len(q.Columns) == 1 && !q.Columns[0].IsAll && len(desc.Fields) > 1 {
		names := make([]string, len(desc.Fields))
		for i, fd := range desc.Fields {
			names[i] = fd.Name
		}
		return nil, nil, &Error{Code: ERR_FUNC_COLUMNS, Field: q.Rel, Names: strings.Join(names, ", ")}
	}
	if stmt.HasNumber {
		desc.Fields = desc.Fields[1:]
	}
	if q.Raw != nil {
		if err := rawColumns(q, desc.Fields); err != nil {
			return nil, nil, err
		}
	}
	for i, col := range q.Columns {
		if col.IsUnread || col.IsAll {
			stmt.ColumnTypes = append(stmt.ColumnTypes, "")
			continue
		}
		oid := desc.Fields[i].DataTypeOID
		typ, err := c.pgType(oid)
		switch {
		case err != nil:
			return nil, nil, err
		case !c.canScan(typ, col.Type):
			return nil, nil, c.typeError(ERR_COLUMN_TYPE, col.Field, oid)
		}
		stmt.ColumnTypes = append(stmt.ColumnTypes, c.targetType(typ, col.Type))
	}
	if q.OnConflict != nil {
		if err := c.plan(stmt, len(desc.ParamOIDs)); err != nil {
			return nil, nil, err
		}
	}
	return stmt, desc, nil
}

// plan has the statement planned, but not executed, by the database. That's
// needed to find out if there's a unique index for ON CONFLICT.
func (c *checker) plan(stmt *Stmt, params int) error {
	_, err := c.explain(stmt.SQL, params)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		f := stmt.Query.OnConflict.Field
		if stmt.Query.OnConflict.Conflict != nil {
			f = stmt.Query.OnConflict.Conflict
		}
		return &Error{Code: ERR_SQL, Field: f, PgErr: pgErr}
	}
	return err
}

// explain returns the plan of the statement as JSON. It's
// the generic one, so it doesn't depend on the values, which are NULL.
func (c *checker) explain(sql string, params int) (plan string, err error) {
	const name = "gosql_plan"
	if _, err := c.conn.PgConn().Prepare(c.ctx, name, sql, nil); err != nil {
		return "", err
	}
	explain := "EXPLAIN (FORMAT JSON) EXECUTE " + name
	if params > 0 {
		explain += "(NULL" + strings.Repeat(", NULL", params-1) + ")"
	}
	results, err := c.conn.PgConn().Exec(c.ctx, "SET plan_cache_mode = force_generic_plan; "+explain).ReadAll()
	if err := c.conn.PgConn().Exec(c.ctx, "DEALLOCATE "+name).Close(); err != nil {
		return "", err
	}
	if err != nil {
		return "", err
	}
	for _, row := range results[len(results)-1].Rows {
		plan += string(row[0])
	}
	return plan, nil
}

// IsWrite reports whether or not the statement, which was already checked, writes
// something, or locks rows, i.e. whether it can't be executed by a standby. If that's
// not known then it does. Functions inside of expressions are not checked.
func IsWrite(ctx context.Context, conn *Conn, stmt *Stmt) (bool, error) {
	if stmt.Query.Kind != query.SELECT || stmt.IsVolatile {
		return true, nil
	}
	c := &checker{ctx: ctx, conn: conn}
	plan, err := c.explain(stmt.SQL, len(stmt.Params))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return true, nil
	}
	return !strings.Contains(plan, `"Node Type"`) ||
		strings.Contains(plan, `"Node Type": "ModifyTable"`) ||
		strings.Contains(plan, `"Node Type": "LockRows"`), err
}

// setRowTypes sets the types of the columns with the
// values of many records, unless Postgres can infer them.
func (c *checker) setRowTypes(q *query.Query) error {
	switch {
	case q.Kind == query.MERGE: // the types are needed also for a single record
		return c.rowTypes(q)
	case !q.IsMany:
		return nil
	case q.Kind != query.INSERT:
		return c.rowTypes(q)
	case q.IsUnnest || q.SelectsRecord():
		return c.insertTypes(q)
	}
	return nil
}

// insertTypes sets the types of the inserted
// columns, to be used in casts. It checks also whether the fields can be written at all.
func (c *checker) insertTypes(q *query.Query) error {
	// the parameters of a single row have the types of the columns
	one := &query.Query{Kind: q.Kind, Rel: q.Rel, Table: q.Table, Writes: q.Rows,
		IsOverriding: q.IsOverriding}
	_, desc, err := c.prepare(one, nil)
	if err != nil {
		return err
	}

	q.RowTypes = make([]string, len(q.Rows))
	for i, w := range q.Rows {
		oid := desc.ParamOIDs[i]
		var name string
		var isArray bool
		row := c.conn.QueryRow(c.ctx, `SELECT format_type(oid, NULL), typcategory = 'A'
			FROM pg_type WHERE oid = $1`, oid)
		if err := row.Scan(&name, &isArray); err != nil {
			return err
		}
		q.RowTypes[i] = name
		if !q.IsUnnest {
			continue
		}
		if isArray { // it would be flattened
			return &Error{Code: ERR_UNNEST_ARRAY, Field: w.Field, PgType: name}
		}
		q.RowTypes[i] = c.unnestType(name, oid)
	}
	return nil
}

// unnestType returns the type to be used in a cast to an array of the type
// with the name. If pgx doesn't know it, then it's first an array of text.
func (c *checker) unnestType(name string, oid uint32) string {
	if _, ok := c.conn.TypeMap().TypeForOID(oid); !ok {
		return "text[]::" + name // see pgType
	}
	return name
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
	case canScanNull(c.Type) || c.IsCoalesced || c.IsUnread:
		return nil
	case isOuter:
		return &Error{Code: ERR_COLUMN_OUTER, Field: c.Field}
	case n == NULLABLE && stmt.Query.Raw != nil:
		return &Error{Code: ERR_RAW_NULL, Field: c.Field}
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
// table, or as known from the nested query from which it's selected.
// The effects of the query's own outer joins are not included.
func (c *checker) nullability(q *query.Query, scope []level, col *query.Column, fd pgconn.FieldDescription) (Nullability, error) {
	if col.IsCoalesced {
		return UNKNOWN, nil // not needed, see checkNull
	}
	if col.Aggregate != "" {
		return c.aggregateNull(q, scope, col)
	}
	if sub := q.Queries[col.Relation]; sub != nil {
		return c.nulls[sub][col.Source], nil
	}
	if q.Raw != nil {
		n, err := c.columnNull(fd)
		if n == NOT_NULL {
			n = UNKNOWN // there can be an outer join
		}
		return n, err
	}
	table, ok := q.Tables[col.Relation]
	if !ok {
		return UNKNOWN, nil // an expression, or a column of an outer query
	}
	// the innermost query with the name is the one that's used
	for _, l := range slices.Backward(inner(scope, level{ctes: q.With})) {
		for _, cte := range l.ctes {
			if cte.TableName() == table {
				return c.nulls[cte.Query][col.Source], nil
			}
		}
	}

	return c.columnNull(fd)
}

// aggregateNull returns the nullability of the result of an aggregate
// function. Except for COUNT it's NULL if there are no rows, or only NULLs.
func (c *checker) aggregateNull(q *query.Query, scope []level, col *query.Column) (Nullability, error) {
	switch {
	case col.Aggregate == "COUNT":
		return NOT_NULL, nil
	case q.GroupBy == nil || col.Where != "" || col.Arg.IsOuter:
		return NULLABLE, nil
	case col.Arg.Relation == "":
		return UNKNOWN, nil
	}
	// the argument is checked as if it were selected
	arg := *q
	arg.Columns = []*query.Column{col.Arg}
	arg.Distinct, arg.GroupBy, arg.Having, arg.OrderBy = nil, nil, nil, nil
	desc, err := c.conn.PgConn().Prepare(c.ctx, "", build(&arg, scope).SQL, nil)
	if err != nil {
		return UNKNOWN, err
	}
	n, err := c.nullability(q, scope, col.Arg, desc.Fields[0])
	if n == NOT_NULL {
		n = UNKNOWN // ROLLUP has a row also if the table is empty
	}
	return n, err
}

// columnNull returns the nullability of the table's column from
// which the result's column comes, without the effects of outer joins.
func (c *checker) columnNull(fd pgconn.FieldDescription) (Nullability, error) {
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
