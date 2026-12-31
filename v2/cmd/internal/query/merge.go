package query

import (
	"go/types"
	"regexp"
	"slices"
	"strings"
)

// Merge has the parts of a query that only a MERGE has. The rows to be merged
// are either the records, or the relations of From and Joins.
type Merge struct {
	// The conditions by which the rows are
	// matched, in addition to the key of the record.
	On []*Cond
	// The branches in the order in which they are tried.
	Branches []*Branch
	// The columns of the record that some of the branches can write.
	Values []*Column
}

// Branch is a WHEN clause of a MERGE.
type Branch struct {
	*Field
	// "MATCHED", "NOT MATCHED", or "NOT MATCHED BY SOURCE".
	Keyword string
	// The directives, or nil.
	Update, Insert, Delete, DoNothing *Field
	// The columns that are written with the values of the record. Those of the
	// key are removed from the ones of an update when the query is checked.
	Columns []*Column
	// The other assignments, and the conditions.
	Set, Where []*Cond
}

const (
	MATCHED               = "MATCHED"
	NOT_MATCHED           = "NOT MATCHED"
	NOT_MATCHED_BY_SOURCE = "NOT MATCHED BY SOURCE"
)

var (
	// The number is for when there are more of the same branch.
	rxBranch = regexp.MustCompile(`^(Matched|NotMatched|NotMatchedBySource)\d*$`)
	rxMerge  = regexp.MustCompile(`^[Mm]erge(?:[A-Z0-9_]|$)`)
)

var branchKeywords = map[string]string{
	"Matched":            MATCHED,
	"NotMatched":         NOT_MATCHED,
	"NotMatchedBySource": NOT_MATCHED_BY_SOURCE,
}

// branchActions are the directives that can be used in the branches.
var branchActions = map[string][]string{
	MATCHED:               {"Update", "Delete", "DoNothing"},
	NOT_MATCHED:           {"Insert", "DoNothing"},
	NOT_MATCHED_BY_SOURCE: {"Delete", "DoNothing"},
}

// Actions returns the actions that the branch can have, for error messages.
func (b *Branch) Actions() string {
	names := branchActions[b.Keyword]
	if b.Keyword == NOT_MATCHED_BY_SOURCE { // there's no record
		names = append([]string{"Set"}, names...)
	}
	return strings.Join(names, ", ")
}

// BySource returns the first of the branches for the rows of the
// table that match none of those to be merged, or nil if there's none.
func (q *Query) BySource() *Branch {
	if q.Merge == nil {
		return nil
	}
	for _, b := range q.Merge.Branches {
		if b.Keyword == NOT_MATCHED_BY_SOURCE {
			return b
		}
	}
	return nil
}

// mergeClause analyzes a field of a MERGE
// other than the one with the "rel" tag.
func (a *analyzer) mergeClause(f *Field) (err error) {
	switch name := f.Name(); {
	case rxBranch.MatchString(name):
		return a.branch(f, branchKeywords[rxBranch.FindStringSubmatch(name)[1]])
	case name == "Using":
		return a.writeClause(f)
	case name == "On":
		st, ok := f.Type.Underlying().(*types.Struct)
		if !ok {
			return &Error{Code: ERR_STRUCT_TYPE, Field: f}
		}
		a.q.Merge.On, err = a.conds(f, st)
		return err
	case directive(f.Type) == "Key", directive(f.Type) == "All":
		return a.updateClause(f)
	}
	return a.resultClause(f)
}

// branch analyzes a branch, i.e. a directive, or a struct with one.
func (a *analyzer) branch(f *Field, keyword string) (err error) {
	b := &Branch{Field: f, Keyword: keyword}
	a.q.Merge.Branches = append(a.q.Merge.Branches, b)

	fields := []*Field{f}
	if directive(f.Type) == "" {
		st := structOfFields(f.Type)
		if st == nil || st.NumFields() == 0 {
			return &Error{Code: ERR_STRUCT_TYPE, Field: f}
		}
		fields = nil
		for i := range st.NumFields() {
			fields = append(fields, a.field(f.Path, st, i, "sql"))
		}
	}

	directives := map[string]**Field{
		"Update":    &b.Update,
		"Insert":    &b.Insert,
		"Delete":    &b.Delete,
		"DoNothing": &b.DoNothing,
	}
	actions := 0
	for _, f := range fields {
		sub := structOfFields(f.Type)
		dir := directive(f.Type)
		switch {
		case directives[dir] != nil:
			if !slices.Contains(branchActions[keyword], dir) {
				return &Error{Code: ERR_MERGE_ACTION, Field: b.Field, Value: b.Actions()}
			}
			*directives[dir] = f
			actions++
			if dir == "Update" || dir == "Insert" {
				err = checkText(f)
			}
		case f.Name() == "Set" && sub != nil:
			b.Set, err = a.set(f, sub)
			if err == nil && keyword == NOT_MATCHED {
				err = splitColumns(b.Set)
			}
		case f.Name() == "Where" && sub != nil:
			b.Where, err = a.conds(f, sub)
		default:
			return &Error{Code: ERR_FIELD_UNKNOWN, Field: f}
		}
		if err != nil {
			return err
		}
	}
	// Set belongs to an update, or an insert, but it can also be without them
	if len(b.Set) > 0 && b.Update == nil && b.Insert == nil {
		actions++
	}
	if actions != 1 {
		return &Error{Code: ERR_MERGE_ACTION, Field: b.Field, Value: b.Actions()}
	}
	return nil
}

// merge analyzes the "rel" field of a MERGE, the
// columns written by the branches, and what is returned.
func (a *analyzer) merge() error {
	m := a.q.Merge
	if a.q.Update == nil {
		a.q.Update = new(Update)
	}
	if len(m.Branches) == 0 {
		return &Error{Code: ERR_MERGE_EMPTY, Field: a.q.Rel}
	}

	isRelation := directive(a.q.Rel.Type) == "Relation"
	switch {
	case isRelation != (a.q.From != nil):
		return &Error{Code: ERR_MERGE_SOURCE, Field: a.q.Rel}
	case isRelation && a.q.Update.Key != nil:
		return &Error{Code: ERR_MERGE_RECORD, Field: a.q.Update.Key}
	case isRelation && len(m.On) == 0:
		return &Error{Code: ERR_MERGE_ON, Field: a.q.Rel}
	case isRelation:
		if err := a.rel(); err != nil {
			return err
		}
		for _, b := range m.Branches {
			for _, f := range []*Field{b.Update, b.Insert} {
				if f != nil {
					return &Error{Code: ERR_MERGE_RECORD, Field: f}
				}
			}
		}
	default:
		if err := a.mergeRecord(); err != nil {
			return err
		}
	}
	if err := a.mergeBySource(); err != nil {
		return err
	}
	return a.results()
}

// mergeRecord analyzes the record, or the slice of
// them, and finds the columns written by the branches.
func (a *analyzer) mergeRecord() (err error) {
	if err := a.unnest(); err != nil {
		return err
	}
	inserts, err := a.ownColumns("wi")
	if err != nil {
		return err
	}
	updates, err := a.ownColumns("wu")
	if err != nil {
		return err
	}
	record, err := a.ownColumns("")
	if err != nil {
		return err
	}
	a.q.Update.Record = record
	if err := a.many(); err != nil {
		return err
	}

	isIn := func(c *Column, list []*Column) bool {
		return slices.ContainsFunc(list, func(other *Column) bool { return other.Path == c.Path })
	}
	for _, b := range a.q.Merge.Branches {
		f, all := b.Update, updates
		if b.Insert != nil {
			f, all = b.Insert, inserts
		}
		if f == nil {
			continue
		}
		for _, c := range record {
			if f.Tag == "*" && isIn(c, all) && !assigns(b.Set, c) {
				b.Columns = append(b.Columns, c)
			}
		}
		if f.Tag == "*" {
			continue
		}
		for _, name := range splitList(f.Tag) {
			c := findColumn(record, name, a.relation())
			if c == nil {
				return &Error{Code: ERR_RETURN_COLUMN, Field: f, Value: name}
			}
			b.Columns = append(b.Columns, c)
		}
	}
	for _, c := range record {
		isListed := slices.ContainsFunc(a.q.Merge.Branches, func(b *Branch) bool {
			return isIn(c, b.Columns)
		})
		if isListed || isIn(c, inserts) || isIn(c, updates) {
			a.q.Merge.Values = append(a.q.Merge.Values, c)
		}
	}
	return nil
}

// mergeBySource checks what's needed for the branches that
// affect the rows of the table that match none of those to be merged.
func (a *analyzer) mergeBySource() error {
	var unlimited *Branch
	for _, b := range a.q.Merge.Branches {
		if b.Keyword == NOT_MATCHED_BY_SOURCE && len(b.Where) == 0 && b.DoNothing == nil {
			unlimited = b
		}
	}
	all, bySource := a.q.Update.All, a.q.BySource()
	switch {
	case unlimited != nil && all == nil:
		return &Error{Code: ERR_MERGE_SCOPE, Field: unlimited.Field}
	case unlimited == nil && all != nil:
		return &Error{Code: ERR_MERGE_ALL, Field: all}
	case bySource != nil && a.q.IsMany && !a.q.IsUnnest:
		return &Error{Code: ERR_MERGE_UNNEST, Field: a.q.Rel, Value: bySource.Path}
	case bySource != nil && !a.q.IsMany && a.returned != nil && !a.isNested:
		return &Error{Code: ERR_MERGE_RETURN, Field: a.returned, Value: bySource.Path}
	}
	return nil
}
