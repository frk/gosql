package postgres

import (
	"github.com/frk/gosql/v2/cmd/internal/query"

	"github.com/jackc/pgx/v5"
)

// lists checks the columns that are listed by name, i.e. whether they can be
// written, and whether an INSERT needs OVERRIDING SYSTEM VALUE for it.
func (c *checker) lists(q *query.Query) (err error) {
	switch q.Kind {
	case query.INSERT:
		q.IsOverriding, err = c.hasIdentity(q, q.List, q.Writes)
	case query.UPDATE:
		err = c.updateList(q, q.List, q.Writes)
	case query.MERGE:
		for _, b := range q.Merge.Branches {
			if b.Insert != nil {
				b.IsOverriding, err = c.hasIdentity(q, b.Insert, b.Columns)
			} else {
				err = c.updateList(q, b.Update, b.Columns)
			}
			if err != nil {
				return err
			}
		}
	}
	return err
}

// updateList checks the columns that are listed by name for an update.
func (c *checker) updateList(q *query.Query, list *query.Field, columns []*query.Column) error {
	for _, col := range columns {
		if col.IsNamed && col.In(q.Match) {
			return &Error{Code: ERR_LIST_KEY, Field: list, Names: col.Ident}
		}
	}
	hasIdentity, err := c.hasIdentity(q, list, columns)
	if err == nil && hasIdentity {
		return &Error{Code: ERR_LIST_IDENTITY, Field: list}
	}
	return err
}

// hasIdentity reports whether or not one of the columns that are listed by name is
// GENERATED ALWAYS AS IDENTITY. A column that's computed can't be listed at all.
func (c *checker) hasIdentity(q *query.Query, list *query.Field, columns []*query.Column) (bool, error) {
	hasIdentity := false
	for _, col := range columns {
		if !col.IsNamed {
			continue
		}
		var isIdentity, isComputed bool
		row := c.conn.QueryRow(c.ctx, `SELECT attidentity = 'a', attgenerated <> ''
			FROM pg_attribute WHERE attrelid = to_regclass($1) AND attname = $2 AND attnum > 0
		`, q.Table, col.Source)
		switch err := row.Scan(&isIdentity, &isComputed); {
		case err != nil && err != pgx.ErrNoRows:
			return false, err
		case err == pgx.ErrNoRows:
			// the error from preparing the statement says why
		case isComputed:
			return false, &Error{Code: ERR_LIST_COMPUTED, Field: list, Names: col.Ident}
		case isIdentity:
			hasIdentity = true
		}
	}
	return hasIdentity, nil
}

// defaults checks that the columns to which Set assigns
// DEFAULT exist, because they aren't in the statement.
func (c *checker) defaults(q *query.Query) error {
	for _, item := range q.Defaults {
		var exists bool
		row := c.conn.QueryRow(c.ctx, `SELECT EXISTS (SELECT 1 FROM pg_attribute
			WHERE attrelid = to_regclass($1) AND attname = $2 AND attnum > 0)
		`, q.Table, item.ColumnName())
		if err := row.Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return &Error{Code: ERR_NO_COLUMN, Field: item.Field}
		}
	}
	return nil
}
