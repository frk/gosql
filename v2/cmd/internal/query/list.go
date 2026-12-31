package query

import (
	"slices"
	"strings"
)

// columnList analyzes the directive that lists the columns to be written.
func (a *analyzer) columnList(f *Field) error {
	if a.q.List != nil {
		return &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
	}
	a.q.List = f
	return checkText(f)
}

// listed returns those of the record's columns that are listed by f, in the
// order of the record. "*" stands for the columns in all. Those that are
// listed by name are written with their values in spite of their options.
func (a *analyzer) listed(f *Field, record, all []*Column) (columns []*Column, err error) {
	names, hasAll := splitColumnList(f.Tag)
	var named []*Column
	for _, name := range names {
		if !rxName.MatchString(name) {
			return nil, &Error{Code: ERR_COLUMN_LIST, Field: f, Value: name}
		}
		c := findColumn(record, name, a.relation())
		if c == nil {
			return nil, &Error{Code: ERR_RETURN_COLUMN, Field: f, Value: name}
		}
		named = append(named, c)
	}
	for _, c := range record {
		switch {
		case slices.Contains(named, c):
			c := *c
			c.IsNamed, c.IsDefault = true, false
			columns = append(columns, &c)
		case hasAll && c.In(all):
			columns = append(columns, c)
		}
	}
	return columns, nil
}

// splitColumnList returns the names in the
// list, and whether or not it also has "*".
func splitColumnList(tag string) (names []string, hasAll bool) {
	items := splitList(tag)
	names = slices.DeleteFunc(slices.Clone(items), func(s string) bool { return s == "*" })
	return names, len(names) < len(items)
}

// In reports whether or not one of the columns belongs to the same field as c.
func (c *Column) In(columns []*Column) bool {
	return slices.ContainsFunc(columns, func(other *Column) bool { return other.Path == c.Path })
}

// valuesOf returns those of the record's columns that
// are written with their values in at least one of the lists.
func valuesOf(record []*Column, lists ...[]*Column) (values []*Column) {
	written := slices.DeleteFunc(slices.Concat(lists...), func(c *Column) bool { return c.IsDefault })
	for _, c := range record {
		i := slices.IndexFunc(written, func(w *Column) bool { return w.Path == c.Path })
		if i != -1 {
			values = append(values, written[i])
		}
	}
	return values
}

// splitDefaults removes the assignments of DEFAULT from Set. An INSERT
// has the same result if the column is left out, and SELECT can't have DEFAULT.
func (a *analyzer) splitDefaults() {
	isDefault := func(item *Cond) bool {
		return len(item.Parts) == 1 && strings.EqualFold(item.Parts[0], "DEFAULT")
	}
	for _, item := range a.q.Set {
		if isDefault(item) {
			a.q.Defaults = append(a.q.Defaults, item)
		}
	}
	a.q.Set = slices.DeleteFunc(a.q.Set, isDefault)
}
