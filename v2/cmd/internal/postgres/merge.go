package postgres

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/query"
)

// merge adds the text of a MERGE.
func (s *Stmt) merge(q *query.Query) {
	s.SQL += "MERGE INTO "
	s.add(q.Rel, q.Table)
	if q.Alias != "" {
		s.add(q.Rel, " AS "+q.Alias)
	}

	switch {
	case q.From != nil:
		s.others(q, "\n"+s.indent+"USING ")
		s.mergeEnd(q)
	case q.IsMany:
		s.recordParams(q)
		s.records(q, "USING ", func() { s.mergeEnd(q) })
	default:
		s.recordParams(q)
		s.newLine("USING (VALUES (")
		names := make([]string, len(q.Rows))
		for i, r := range q.Rows {
			s.item(i, r.Field, s.param(r.Field)+"::"+q.RowTypes[i])
			names[i] = r.Ident
		}
		s.SQL += ")) " + rowsName(q) + " (" + strings.Join(names, ", ") + ")"
		s.mergeEnd(q)
	}
}

// mergeEnd adds the conditions, the branches, and what's returned.
func (s *Stmt) mergeEnd(q *query.Query) {
	keyword := "ON "
	for _, m := range q.Match {
		if keyword == "ON " {
			s.newLine(keyword)
		} else {
			s.SQL += keyword
		}
		s.add(m.Field, relation(q)+"."+m.Ident+" = "+rowsName(q)+"."+m.Ident)
		keyword = " AND "
	}
	hasOr := slices.ContainsFunc(q.Merge.On, func(c *query.Cond) bool { return c.Or })
	switch {
	case len(q.Merge.On) == 0:
		// the key is enough
	case len(q.Match) == 0:
		s.newLine(keyword)
		s.conds(q.Merge.On, " ")
	case hasOr:
		s.SQL += keyword + "("
		s.conds(q.Merge.On, " ")
		s.SQL += ")"
	default:
		s.SQL += keyword
		s.conds(q.Merge.On, " ")
	}

	for _, b := range q.Merge.Branches {
		s.branch(b)
	}
	s.writeEnd(q)
}

// branch adds a WHEN clause.
func (s *Stmt) branch(b *query.Branch) {
	s.newLine("WHEN ")
	s.add(b.Field, b.Keyword)
	if len(b.Where) > 0 {
		s.SQL += " AND "
		s.conds(b.Where, " ")
	}
	s.SQL += " THEN "
	switch {
	case b.DoNothing != nil:
		s.SQL += "DO NOTHING"
	case b.Delete != nil:
		s.SQL += "DELETE"
	case b.Keyword == query.NOT_MATCHED:
		s.branchInsert(b)
	default:
		s.SQL += "UPDATE SET"
		indent := s.indent
		s.indent += "\t"
		sep := ""
		for _, c := range b.Columns {
			s.SQL += sep
			s.newLine("")
			s.add(c.Field, c.Ident+" = "+newValue(c))
			sep = ","
		}
		for _, item := range b.Set {
			s.SQL += sep
			s.newLine("")
			s.cond(item)
			sep = ","
		}
		s.indent = indent
	}
}

func (s *Stmt) branchInsert(b *query.Branch) {
	s.SQL += "INSERT ("
	for i, c := range b.Columns {
		s.item(i, c.Field, c.Ident)
	}
	for i, item := range b.Set {
		s.item(len(b.Columns)+i, item.Field, item.Column)
	}
	s.SQL += ")"

	indent := s.indent
	s.indent += "\t"
	s.newLine("VALUES (")
	for i, c := range b.Columns {
		s.item(i, c.Field, newValue(c))
	}
	for i, item := range b.Set {
		if len(b.Columns)+i > 0 {
			s.SQL += ", "
		}
		s.cond(item)
	}
	s.SQL += ")"
	s.indent = indent
}

// newValue returns the expression with the
// value of the column in the record that's merged.
func newValue(c *query.Column) string {
	if c.IsDefault {
		return "DEFAULT"
	}
	return "new." + c.Ident
}

// matchMerge finds the columns by which the records are
// matched, and those whose values are needed by the statement.
func (c *checker) matchMerge(q *query.Query, isNested bool) error {
	if err := c.mergeVersion(q, isNested); err != nil {
		return err
	}
	if q.From != nil {
		return nil
	}
	primaryKey, isTable, err := c.primaryKey(q.Table)
	switch {
	case err != nil:
		return err
	case !isTable: // the error from Postgres says why
		_, _, err := c.prepare(&query.Query{Rel: q.Rel, Table: q.Table}, nil)
		return err
	}
	isKey, err := matchKey(q, primaryKey)
	switch {
	case err != nil:
		return err
	case len(q.Match) == 0 && len(q.Merge.On) == 0:
		return &Error{Code: ERR_KEY_MANY, Field: q.Rel}
	}

	for _, b := range q.Merge.Branches {
		if b.Update != nil && b.Update.Tag == "*" {
			b.Columns = slices.DeleteFunc(b.Columns, func(col *query.Column) bool {
				return isKey(col) || slices.Contains(primaryKey, col.Source)
			})
		}
		isEmpty := len(b.Columns) == 0 && len(b.Set) == 0
		if isEmpty && b.Delete == nil && b.DoNothing == nil {
			return &Error{Code: ERR_UPDATE_EMPTY, Field: b.Field}
		}
	}
	for _, col := range q.Update.Record {
		isValue := slices.Contains(q.Merge.Values, col) && !col.IsDefault
		if isValue || slices.Contains(q.Match, col) {
			q.Rows = append(q.Rows, col)
		}
	}
	return nil
}

var rxDigits = regexp.MustCompile(`^\d+`)

// mergeVersion checks that the server supports what the query uses.
func (c *checker) mergeVersion(q *query.Query, isNested bool) error {
	// e.g. "17.4 (Homebrew)", or "18beta1"
	digits := rxDigits.FindString(c.conn.PgConn().ParameterStatus("server_version"))
	version, err := strconv.Atoi(digits)
	if err != nil {
		return err
	}

	f, needed := q.Rel, 15
	switch b := q.BySource(); {
	case b != nil:
		f, needed = b.Field, 17
	case len(q.Columns) > 0:
		f, needed = q.Dest, 17
	case isNested:
		needed = 17
	}
	if version < needed {
		return &Error{Code: ERR_VERSION, Field: f, Version: needed}
	}
	return nil
}

// mergeQueries checks the queries nested in the clauses of a MERGE.
func (c *checker) mergeQueries(q *query.Query, scope []level) error {
	outer, err := c.fromQueries(q, scope)
	if err != nil {
		return err
	}
	outer.Table, outer.Alias = q.Table, q.Alias
	scope = inner(scope, level{q.With, outer, len(outer.Joins)})
	conds := q.Merge.On
	for _, b := range q.Merge.Branches {
		conds = slices.Concat(conds, b.Set, b.Where)
	}
	return c.subqueries(conds, scope)
}
