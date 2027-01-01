package postgres

import (
	"slices"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5"
)

// rowsName returns the name by which the statement refers to the rows
// with the values of many records. For a DELETE these are only their keys.
func rowsName(q *query.Query) string {
	if q.Kind == query.DELETE {
		return "keys"
	}
	return "new"
}

// update adds the text of an UPDATE.
func (s *Stmt) update(q *query.Query) {
	s.SQL += "UPDATE "
	s.add(q.Rel, q.Table)
	if q.Alias != "" {
		s.add(q.Rel, " AS "+q.Alias)
	}
	s.SQL += " SET"

	s.recordParams(q)
	indent := s.indent
	s.indent += "\t"
	for i, w := range q.Writes {
		s.newItem(i)
		text := "DEFAULT"
		if !w.IsDefault {
			text = s.value(q, w)
		}
		s.add(w.Field, w.Ident+" = "+text)
	}
	for i, item := range q.Set {
		s.newItem(len(q.Writes) + i)
		s.cond(item)
	}
	s.indent = indent

	s.matchRows(q, "FROM ")
}

// delete adds the text of a DELETE.
func (s *Stmt) delete(q *query.Query) {
	s.SQL += "DELETE FROM "
	s.add(q.Rel, q.Table)
	if q.Alias != "" {
		s.add(q.Rel, " AS "+q.Alias)
	}
	s.recordParams(q)
	s.matchRows(q, "USING ")
}

// recordParams adds the parameters with the record's values, so that they're
// the first ones. With VALUES they're the last ones, see manyRows.
func (s *Stmt) recordParams(q *query.Query) {
	if q.IsMany && !q.IsUnnest {
		return
	}
	for _, r := range q.Rows {
		s.param(r.Field)
	}
}

// value returns the expression with the record's value of the column.
func (s *Stmt) value(q *query.Query, c *query.Column) string {
	if q.IsMany {
		return rowsName(q) + "." + c.Ident
	}
	return s.param(c.Field)
}

// matchRows adds the clause with the other relations, i.e. FROM or USING,
// and those that follow it. Many records are the first of the relations.
func (s *Stmt) matchRows(q *query.Query, keyword string) {
	if !q.IsMany {
		s.others(q, "\n"+s.indent+keyword)
		s.matchEnd(q)
		return
	}
	s.records(q, keyword, func() {
		s.others(q, ", ")
		s.matchEnd(q)
	})
}

// records adds the clause that starts with the values
// of many records, and the rest of the statement.
func (s *Stmt) records(q *query.Query, keyword string, buildEnd func()) {
	names := ""
	for _, r := range q.Rows {
		names += r.Ident + ", "
	}
	names = " " + rowsName(q) + " (" + names + "ord)"

	s.newLine(keyword)
	if q.IsUnnest {
		s.unnest(q)
		s.SQL += " WITH ORDINALITY" + names
		buildEnd()
		return
	}
	s.SQL += "(VALUES "
	s.manyRows(q, func() {
		s.SQL += ")" + names
		buildEnd()
	})
}

// others adds the relations of From, or Using, if there are any.
func (s *Stmt) others(q *query.Query, prefix string) {
	if from := q.From; from != nil {
		s.SQL += prefix
		s.joined(from)
		s.joins(q.Joins)
	}
}

// matchEnd adds the conditions, and what's returned.
func (s *Stmt) matchEnd(q *query.Query) {
	keyword := "WHERE "
	for _, m := range q.Match {
		s.newLine(keyword)
		s.add(m.Field, relation(q)+"."+m.Ident+" = "+s.value(q, m))
		keyword = "AND "
	}
	s.where(q, keyword)
	s.writeEnd(q)
}

// writeEnd adds the last clauses of a query that writes.
func (s *Stmt) writeEnd(q *query.Query) {
	if q.OnConflict != nil {
		s.onConflict(q.OnConflict)
	}
	if len(q.Columns) > 0 {
		s.newLine("RETURNING")
		columns := q.Columns
		if q.Kind != query.INSERT && q.IsMany && q.Dest == q.Rel {
			s.HasNumber = true
			number := &query.Column{Field: q.Rel, SQL: rowsName(q) + ".ord"}
			columns = append([]*query.Column{number}, columns...)
		}
		s.selectList(columns)
	}
}

// relation returns what qualifies the columns of the query's table.
func relation(q *query.Query) string {
	if q.Alias != "" {
		return q.Alias
	}
	return q.Table
}

// matchRecord finds the columns by which the record of the query is matched
// with its row, i.e. those of the primary key, or those listed by gosql.Key. The
// rest are written by an UPDATE, unless Set assigns something else to them.
func (c *checker) matchRecord(q *query.Query) error {
	u := q.Update
	primaryKey, isTable, err := c.primaryKey(q.Table)
	switch {
	case err != nil:
		return err
	case !isTable:
		// The error from preparing the statement says
		// why, but an UPDATE needs something to set.
		q.Rows, q.IsMany = q.Writes, false
		return nil
	}
	isPrimary := func(col *query.Column) bool { return slices.Contains(primaryKey, col.Source) }
	isKey, err := matchKey(q, primaryKey)
	if err != nil {
		return err
	}
	switch hasMatch := len(q.Match) > 0; {
	case !hasMatch && q.IsMany:
		return &Error{Code: ERR_KEY_MANY, Field: q.Rel}
	case !hasMatch && len(q.Where) == 0 && q.Filter == nil && u.All == nil:
		return &Error{Code: ERR_NO_CONDITION, Field: q.Rel}
	case u.All != nil && q.Filter == nil && (hasMatch || len(q.Where) > 0):
		return &Error{Code: ERR_ALL_CONDITION, Field: u.All}
	case !hasMatch && len(q.Columns) > 0 && q.Dest == q.Rel:
		return &Error{Code: ERR_RETURN_MATCH, Field: q.Rel}
	}

	if q.Kind == query.DELETE {
		q.Rows = q.Match
		return nil
	}

	isUnwritten := func(w *query.Column) bool { return (isKey(w) || isPrimary(w)) && !w.IsNamed }
	q.Writes = slices.DeleteFunc(slices.Clone(q.Writes), func(w *query.Column) bool {
		return isUnwritten(w) || q.Assigns(w)
	})
	if len(q.Writes) == 0 && len(q.Set) == 0 {
		return &Error{Code: ERR_UPDATE_EMPTY, Field: q.Rel}
	}

	if q.IsMany {
		// the conditions, and Set, can use also the values that aren't written
		q.Rows = slices.Concat(q.Match, slices.DeleteFunc(slices.Clone(u.Values), isUnwritten))
	} else {
		q.Rows = slices.DeleteFunc(slices.Clone(q.Writes), func(w *query.Column) bool { return w.IsDefault })
		q.Rows = append(q.Rows, q.Match...)
	}
	return nil
}

// matchKey finds the record's columns that belong to the primary key, or to the
// one listed by gosql.Key. The isKey says if a column belongs to it.
func matchKey(q *query.Query, primaryKey []string) (isKey func(*query.Column) bool, err error) {
	u := q.Update
	isKey = func(col *query.Column) bool { return slices.Contains(primaryKey, col.Source) }
	size := len(primaryKey)
	if u.Key != nil {
		isKey, size = u.HasKeyName, len(u.KeyNames)
	}
	for _, col := range u.Record {
		if isKey(col) {
			q.Match = append(q.Match, col)
		}
	}
	switch {
	case u.Key != nil && len(q.Match) != size:
		return nil, &Error{Code: ERR_KEY_COLUMN, Field: u.Key}
	case len(q.Match) > 0 && len(q.Match) != size:
		return nil, &Error{Code: ERR_KEY_PARTIAL, Field: q.Rel, Key: strings.Join(primaryKey, ", ")}
	}
	return isKey, nil
}

// primaryKey returns the names of the columns in the table's
// primary key. The isTable is false if there's no such table.
func (c *checker) primaryKey(table string) (names []string, isTable bool, err error) {
	row := c.conn.QueryRow(c.ctx, `SELECT to_regclass($1) IS NOT NULL, ARRAY(
		SELECT a.attname::text FROM pg_index i
		JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY (i.indkey)
		WHERE i.indrelid = to_regclass($1) AND i.indisprimary
	)`, table)
	err = row.Scan(&isTable, &names)
	return names, isTable, err
}

// rowTypes sets the types of the columns with the values
// of many records, and checks that the fields can be used with them.
func (c *checker) rowTypes(q *query.Query) error {
	q.RowTypes = make([]string, len(q.Rows))
	for i, r := range q.Rows {
		var oid uint32
		var name string
		var isArray bool
		// the parameters can't have the type of a domain, only its base type
		row := c.conn.QueryRow(c.ctx, `SELECT b.oid, format_type(b.oid, NULL), b.typcategory = 'A'
			FROM pg_attribute a
			JOIN pg_type t ON t.oid = a.atttypid
			JOIN pg_type b ON b.oid = COALESCE(NULLIF(t.typbasetype, 0), t.oid)
			WHERE a.attrelid = to_regclass($1) AND a.attname = $2 AND a.attnum > 0
		`, q.Table, r.Source)
		switch err := row.Scan(&oid, &name, &isArray); {
		case err != nil && err != pgx.ErrNoRows:
			return err
		case err == pgx.ErrNoRows:
			return &Error{Code: ERR_NO_COLUMN, Field: r.Field}
		case isArray && q.IsUnnest: // it would be flattened
			return &Error{Code: ERR_UNNEST_ARRAY, Field: r.Field, PgType: name}
		}
		typ, err := c.pgType(oid)
		if err != nil {
			return err
		}
		if !c.canEncode(typ, r.Type) {
			return c.typeError(ERR_PARAM_TYPE, r.Field, oid)
		}
		q.RowTypes[i] = name
		if q.IsUnnest {
			q.RowTypes[i] = c.unnestType(name, oid)
		}
	}
	return nil
}

// updateQueries checks the queries nested in
// the clauses of an UPDATE, or a DELETE.
func (c *checker) updateQueries(q *query.Query, scope []level) error {
	outer, err := c.fromQueries(q, scope)
	if err != nil {
		return err
	}
	outer.Table, outer.Alias = q.Table, q.Alias
	scope = inner(scope, level{q.With, outer, len(outer.Joins)})
	return c.subqueries(slices.Concat(q.Set, q.Where), scope)
}

// fromQueries checks the queries nested in From, or Using. The result has
// the relations that can be used in Set and Where, all of them as joins. The
// table that's written is not one of them.
func (c *checker) fromQueries(q *query.Query, scope []level) (*query.Query, error) {
	from := &query.Query{Rel: q.Rel, Table: "(SELECT)", Alias: "gosql_from", With: q.With}
	if q.From != nil {
		first := *q.From
		first.Keyword = "CROSS JOIN"
		from.Joins = append([]*query.Join{&first}, q.Joins...)
	}
	if err := c.joinedQueries(from, scope); err != nil {
		return nil, err
	}
	if len(q.Rows) > 0 && (q.IsMany || q.Kind == query.MERGE) {
		names := ""
		for _, r := range q.Rows {
			names += r.Ident + ", "
		}
		rows := *q.Rel
		rows.Tag = "(SELECT " + names + "1 AS ord FROM " + q.Table + ") " + rowsName(q)
		from.Joins = append([]*query.Join{{Field: &rows, Keyword: "CROSS JOIN"}}, from.Joins...)
	}
	return from, nil
}
