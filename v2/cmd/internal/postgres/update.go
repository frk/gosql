package postgres

import (
	"slices"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5"
)

// newRows is the name by which the statement
// of an UPDATE refers to the rows with the new values.
const newRows = "new"

// update adds the text of an UPDATE.
func (s *Stmt) update(q *query.Query) {
	u := q.Update
	s.SQL += "UPDATE "
	s.add(q.Rel, q.Table)
	if q.Alias != "" {
		s.add(q.Rel, " AS "+q.Alias)
	}
	s.SQL += " SET"

	if !q.IsMany || q.IsUnnest {
		for _, r := range q.Rows { // the record goes first
			s.param(r.Field)
		}
	}
	value := func(c *query.Column) string {
		if q.IsMany {
			return newRows + "." + c.Ident
		}
		return s.param(c.Field)
	}

	indent := s.indent
	s.indent += "\t"
	sep := ""
	for _, w := range q.Writes {
		s.SQL += sep
		s.newLine("")
		text := "DEFAULT"
		if !w.IsDefault {
			text = value(w)
		}
		s.add(w.Field, w.Ident+" = "+text)
		sep = ","
	}
	for _, item := range u.Set {
		s.SQL += sep
		s.newLine("")
		s.cond(item)
		sep = ","
	}
	s.indent = indent

	end := func() { s.updateEnd(q, value) }
	if !q.IsMany {
		end()
		return
	}
	s.newLine("FROM ")
	names := ""
	for _, r := range q.Rows {
		names += r.Ident + ", "
	}
	names = " " + newRows + " (" + names + "ord)"
	if q.IsUnnest {
		s.SQL += "unnest("
		for i, r := range q.Rows {
			s.item(i, r.Field, s.param(r.Field)+arrayCast(s.Types[i]))
		}
		s.SQL += ") WITH ORDINALITY" + names
		end()
		return
	}
	s.SQL += "(VALUES "
	s.manyRows(q, func() {
		s.SQL += ")" + names
		end()
	})
}

// updateEnd adds the clauses that follow the new values. The value function
// returns the expression with the new value of a column.
func (s *Stmt) updateEnd(q *query.Query, value func(*query.Column) string) {
	if from := q.Update.From; from != nil {
		if q.IsMany {
			s.SQL += ", "
		} else {
			s.newLine("FROM ")
		}
		s.joined(from)
		s.joins(q.Joins)
	}

	keyword := "WHERE "
	for _, m := range q.Update.Match {
		s.newLine(keyword)
		s.add(m.Field, relation(q)+"."+m.Ident+" = "+value(m))
		keyword = "AND "
	}
	hasOr := slices.ContainsFunc(q.Where, func(c *query.Cond) bool { return c.Or })
	switch {
	case len(q.Where) == 0:
		// all of the rows, or only those that match the record
	case len(q.Update.Match) > 0 && hasOr:
		s.newLine(keyword + "(")
		s.conds(q.Where, " ")
		s.SQL += ")"
	default:
		s.newLine(keyword)
		s.conds(q.Where, "\n"+s.indent)
	}

	if len(q.Columns) > 0 {
		s.newLine("RETURNING ")
		if q.IsMany && q.Dest == q.Rel {
			s.HasNumber = true
			s.SQL += newRows + ".ord, "
		}
		s.columns(q.Columns)
	}
}

// relation returns what qualifies the columns of the query's table.
func relation(q *query.Query) string {
	if q.Alias != "" {
		return q.Alias
	}
	return q.Table
}

// matchRecord finds the columns by which the record of the UPDATE is matched
// with its row, i.e. those of the primary key, or those listed by gosql.Key. The
// rest of the columns are written, unless Set assigns something else to them.
func (c *checker) matchRecord(q *query.Query) error {
	u := q.Update
	primaryKey, isTable, err := c.primaryKey(q.Table)
	switch {
	case err != nil:
		return err
	case !isTable:
		// The error from preparing the statement
		// says why, but it needs something to update.
		q.Rows, q.IsMany = q.Writes, false
		return nil
	}
	isPrimary := func(col *query.Column) bool { return slices.Contains(primaryKey, col.Source) }

	isKey, size := isPrimary, len(primaryKey)
	if u.Key != nil {
		isKey, size = u.HasKeyName, len(u.KeyNames)
	}
	for _, col := range u.Record {
		if isKey(col) {
			u.Match = append(u.Match, col)
		}
	}
	switch hasMatch := len(u.Match) > 0; {
	case u.Key != nil && len(u.Match) != size:
		return &Error{Code: ERR_KEY_COLUMN, Field: u.Key}
	case hasMatch && len(u.Match) != size:
		return &Error{Code: ERR_KEY_PARTIAL, Field: q.Rel, Key: strings.Join(primaryKey, ", ")}
	case !hasMatch && q.IsMany:
		return &Error{Code: ERR_KEY_MANY, Field: q.Rel}
	case !hasMatch && len(q.Where) == 0 && u.All == nil:
		return &Error{Code: ERR_UPDATE_ALL, Field: q.Rel}
	case u.All != nil && (hasMatch || len(q.Where) > 0):
		return &Error{Code: ERR_ALL_CONDITION, Field: u.All}
	case !hasMatch && len(q.Columns) > 0 && q.Dest == q.Rel:
		return &Error{Code: ERR_RETURN_MATCH, Field: q.Rel}
	}

	written := slices.DeleteFunc(slices.Clone(q.Writes), func(w *query.Column) bool {
		return isKey(w) || isPrimary(w)
	})
	q.Writes = slices.DeleteFunc(slices.Clone(written), u.Assigns)
	if len(q.Writes) == 0 && len(u.Set) == 0 {
		return &Error{Code: ERR_UPDATE_EMPTY, Field: q.Rel}
	}

	hasNoValue := func(w *query.Column) bool { return w.IsDefault }
	if q.IsMany {
		// the conditions, and Set, can use also the values that aren't written
		q.Rows = slices.Concat(u.Match, slices.DeleteFunc(written, hasNoValue))
	} else {
		q.Rows = slices.Concat(slices.DeleteFunc(slices.Clone(q.Writes), hasNoValue), u.Match)
	}
	return nil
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

// updateTypes returns the types of the columns with the new
// values, and checks that the fields can be used with them.
func (c *checker) updateTypes(q *query.Query) ([]string, error) {
	columnTypes := make([]string, len(q.Rows))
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
			return nil, err
		case err == pgx.ErrNoRows:
			return nil, &Error{Code: ERR_NO_COLUMN, Field: r.Field}
		case isArray && q.IsUnnest: // it would be flattened
			return nil, &Error{Code: ERR_UNNEST_ARRAY, Field: r.Field, PgType: name}
		}
		if !canEncode(c.conn.TypeMap(), oid, r.Type) {
			return nil, c.typeError(ERR_PARAM_TYPE, r.Field, oid)
		}
		columnTypes[i] = name
		if q.IsUnnest {
			columnTypes[i] = c.unnestType(name, oid)
		}
	}
	return columnTypes, nil
}

// updateQueries checks the queries nested in the clauses of an UPDATE.
func (c *checker) updateQueries(q *query.Query) error {
	var items []*query.Join
	if q.Update.From != nil {
		first := *q.Update.From
		first.Keyword = "CROSS JOIN"
		items = append([]*query.Join{&first}, q.Joins...)
	}
	// those in FROM can't use the updated table
	from := &query.Query{Rel: q.Rel, Table: "(SELECT)", Alias: "gosql_from", Joins: items}
	if err := c.joinedQueries(from, nil); err != nil {
		return err
	}

	outer := &query.Query{Rel: q.Rel, Table: q.Table, Alias: q.Alias, Joins: items}
	if q.IsMany {
		names := ""
		for _, r := range q.Rows {
			names += r.Ident + ", "
		}
		rows := *q.Rel
		rows.Tag = "(SELECT " + names + "1 AS ord FROM " + q.Table + ") " + newRows
		outer.Joins = append([]*query.Join{{Field: &rows, Keyword: "CROSS JOIN"}}, items...)
	}
	conds := slices.Concat(q.Update.Set, q.Where)
	return c.subqueries(conds, []level{{outer: outer, joins: len(outer.Joins)}})
}
