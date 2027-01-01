package query

import (
	"go/types"
	"regexp"
	"slices"
)

// Update has the parts of a query that only an UPDATE, a DELETE, or a MERGE, has.
type Update struct {
	// All of the record's columns that belong to the table,
	// including those that aren't written.
	Record []*Column
	// The columns whose values can be used by the statement if there
	// are many records, or if it's a MERGE, even if they aren't written.
	Values []*Column
	// The directives, or nil.
	Key, All *Field
	// The columns listed by Key.
	KeyNames []string
}

// updateClause analyzes a field of an UPDATE, or
// a DELETE, other than the one with the "rel" tag.
func (a *analyzer) updateClause(f *Field) error {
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
	case directive(f.Type) == "Update" && a.q.Kind == UPDATE:
		return a.columnList(f)
	}

	name := f.Name()
	switch {
	case name == "Where",
		a.q.Kind == UPDATE && (name == "Set" || name == "From"),
		a.q.Kind == DELETE && name == "Using":
		return a.writeClause(f)
	}
	return a.resultClause(f)
}

// writeClause analyzes the Set, the From, or
// Using, and the Where field of a query that writes.
func (a *analyzer) writeClause(f *Field) (err error) {
	st, ok := f.Type.Underlying().(*types.Struct)
	if !ok || st.NumFields() == 0 {
		return &Error{Code: ERR_STRUCT_TYPE, Field: f}
	}
	switch f.Name() {
	case "Set":
		a.q.Set, err = a.set(f, st)
	case "Where":
		a.q.Where, err = a.conds(f, st)
	default:
		err = a.from(f, st)
	}
	return err
}

// from analyzes the items of the From, or the Using, field.
func (a *analyzer) from(from *Field, st *types.Struct) error {
	f := a.field(from.Path, st, 0, "sql")
	sub := structOfFields(f.Type)
	switch {
	case directive(f.Type) == "Relation":
		a.q.From = &Join{Field: f}
		if err := checkText(f); err != nil {
			return err
		}
	case sub != nil && isQueryStruct(sub):
		if f.Tag == "" {
			return &Error{Code: ERR_TAG_MISSING, Field: f}
		}
		a.q.From = &Join{Field: f}
		opts, err := a.namedQuery(a.q.From)
		if err != nil {
			return err
		}
		if len(opts) > 0 {
			return &Error{Code: ERR_OPTION_UNKNOWN, Field: f, Value: opts[0]}
		}
	case sub != nil && sub.NumFields() == 2 && sub.Field(1).Name() == "Args" &&
		directive(sub.Field(0).Type()) == "Relation":
		j := &Join{Field: a.field(f.Path, sub, 0, "sql")}
		var err error
		if j.Func, _, err = a.newFunc(j.Field, j.Tag, a.field(f.Path, sub, 1, "sql")); err != nil {
			return err
		}
		a.q.From = j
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
		if a.q.List != nil {
			return &Error{Code: ERR_LIST_RECORD, Field: a.q.List}
		}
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
		all, err := a.ownColumns("wu")
		if err != nil {
			return err
		}
		a.q.Writes = all
		if a.q.List != nil {
			if a.q.Writes, err = a.listed(a.q.List, u.Record, all); err != nil {
				return err
			}
		}
		u.Values = valuesOf(u.Record, a.q.Writes, all)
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
func (q *Query) Assigns(c *Column) bool {
	return assigns(q.Set, c)
}

// assigns reports whether or not one of the assignments is to the column.
func assigns(set []*Cond, c *Column) bool {
	return slices.ContainsFunc(set, func(item *Cond) bool {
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
