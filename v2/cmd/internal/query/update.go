package query

import (
	"go/types"
	"regexp"
	"slices"
)

// Update has the parts of a query that only an UPDATE, or a DELETE, has.
type Update struct {
	// All of the record's columns that belong to the table,
	// including those that aren't written.
	Record []*Column
	// The directives, or nil.
	Key, All *Field
	// The columns listed by Key.
	KeyNames []string
	// The assignments in Set, which a DELETE doesn't have.
	Set []*Cond
	// The first item of FROM, or USING, or nil. The rest are the query's Joins.
	From *Join
	// The columns by which the record is matched with its row. These depend on
	// the table's primary key, so they're set when the query is checked.
	Match []*Column
}

// updateClause analyzes a field of an UPDATE, or
// a DELETE, other than the one with the "rel" tag.
func (a *analyzer) updateClause(f *Field) (err error) {
	if a.q.Update == nil {
		a.q.Update = new(Update)
	}
	u := a.q.Update

	switch {
	case directive(f.Type) == "Key" && u.Key == nil:
		u.Key = f
		u.KeyNames = splitList(f.Tag)
		for _, name := range u.KeyNames {
			if !rxName.MatchString(name) {
				return &Error{Code: ERR_KEY_LIST, Field: f}
			}
		}
		return nil
	case directive(f.Type) == "All" && u.All == nil:
		u.All = f
		return nil
	case directive(f.Type) == "Key", directive(f.Type) == "All":
		return &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
	}

	name := f.Name()
	switch {
	case name == "Where",
		a.q.Kind == UPDATE && (name == "Set" || name == "From"),
		a.q.Kind == DELETE && name == "Using":
		st, ok := f.Type.Underlying().(*types.Struct)
		if !ok || st.NumFields() == 0 {
			return &Error{Code: ERR_STRUCT_TYPE, Field: f}
		}
		switch name {
		case "Set":
			u.Set, err = a.set(f, st)
		case "Where":
			a.q.Where, err = a.conds(f, st)
		case "From", "Using":
			err = a.from(f, st)
		}
		return err
	}
	return a.resultClause(f)
}

// from analyzes the items of the From, or the Using, field.
func (a *analyzer) from(from *Field, st *types.Struct) error {
	f := a.field(from.Path, st, 0, "sql")
	sub := structOfFields(f.Type)
	switch {
	case directive(f.Type) == "Relation":
		a.q.Update.From = &Join{Field: f}
		if err := checkText(f); err != nil {
			return err
		}
	case sub != nil && sub.NumFields() == 2 && sub.Field(1).Name() == "Query" &&
		directive(sub.Field(0).Type()) == "Relation":
		j := &Join{Field: a.field(f.Path, sub, 0, "sql")}
		if err := a.joinQuery(j, a.field(f.Path, sub, 1, "sql")); err != nil {
			return err
		}
		a.q.Update.From = j
	default:
		return &Error{Code: ERR_FROM_FIRST, Field: f, Value: from.Path}
	}
	return a.joins(from, st, 1)
}

// update analyzes the "rel" field of an UPDATE,
// or a DELETE, and what it returns.
func (a *analyzer) update() error {
	if a.q.Update == nil {
		a.q.Update = new(Update)
	}
	u := a.q.Update

	if directive(a.q.Rel.Type) == "Relation" {
		if err := a.rel(); err != nil {
			return err
		}
		return a.results()
	}

	if err := a.unnest(); err != nil {
		return err
	}
	var err error
	if u.Record, err = a.ownColumns(""); err != nil {
		return err
	}
	if a.q.Kind == UPDATE {
		if a.q.Writes, err = a.ownColumns("wu"); err != nil {
			return err
		}
	}
	if err := a.many(); err != nil {
		return err
	}
	return a.results()
}

// ownColumns returns the record's columns that belong to the table, without
// those that are excluded by one of the letters of the mode options.
func (a *analyzer) ownColumns(skip string) (columns []*Column, err error) {
	a.skip = skip
	if err := a.rel(); err != nil {
		return nil, err
	}
	columns = slices.DeleteFunc(a.q.Columns, func(c *Column) bool {
		return c.Ident == "" || c.Relation != a.relation()
	})
	a.q.Columns, a.q.NestedPtrs = nil, nil
	return columns, nil
}

// rxAssigned matches the start of an assignment to a single column.
var rxAssigned = regexp.MustCompile(`^(` + rxIdent + `)\s*(?:=|$)`)

// Assigns reports whether or not one of the assignments in Set is to the column.
func (u *Update) Assigns(c *Column) bool {
	return slices.ContainsFunc(u.Set, func(item *Cond) bool {
		m := rxAssigned.FindStringSubmatch(item.Tag)
		return m != nil && relationName(m[1]) == c.Source
	})
}

// HasKeyName reports whether or not the column is listed by Key.
func (u *Update) HasKeyName(c *Column) bool {
	return slices.ContainsFunc(u.KeyNames, func(name string) bool {
		return relationName(name) == c.Source
	})
}
