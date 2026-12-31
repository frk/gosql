package query

import (
	"go/types"
	"regexp"
	"slices"
	"strings"
)

// OnConflict is the ON CONFLICT clause of an INSERT.
type OnConflict struct {
	*Field
	// The directives, or nil.
	Conflict, ConflictWhere, Constraint, Update, DoNothing *Field
	// The columns listed by the directives.
	Columns, Updates []string
	// The assignments, and the conditions, of the update.
	Set, Where []*Cond
}

// insertClause analyzes a field of an
// INSERT other than the one with the "rel" tag.
func (a *analyzer) insertClause(f *Field) error {
	if directive(f.Type) == "Insert" {
		return a.columnList(f)
	}
	switch f.Name() {
	case "Select":
		a.selected = f
		return nil
	case "OnConflict":
		return a.onConflict(f)
	case "Set", "From", "Where":
		return a.writeClause(f)
	}
	return a.resultClause(f)
}

// resultClause analyzes a field that says
// what is returned by a query that writes.
func (a *analyzer) resultClause(f *Field) error {
	switch {
	case directive(f.Type) == "Return" && a.returned == nil:
		a.returned = f
		return checkText(f)
	case directive(f.Type) == "Return":
		return &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
	case f.Name() == "Result":
		a.result = f
		return nil
	case f.Name() == "RowsAffected":
		return a.rowsAffected(f)
	}
	return &Error{Code: ERR_FIELD_UNKNOWN, Field: f}
}

func (a *analyzer) rowsAffected(f *Field) error {
	b, ok := f.Type.Underlying().(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 {
		return &Error{Code: ERR_AFFECTED_TYPE, Field: f}
	}
	a.q.RowsAffected = f
	return nil
}

// insert analyzes the "rel" field of an INSERT, the
// query that is inserted, if any, and what is returned.
func (a *analyzer) insert() (err error) {
	isRelation := directive(a.q.Rel.Type) == "Relation"
	isSelect := a.selected != nil
	switch {
	case isSelect && a.q.SelectsRecord():
		return &Error{Code: ERR_INSERT_CLAUSE, Field: a.selected}
	case isSelect && !isRelation, isRelation && !isSelect && len(a.q.Set) == 0:
		return &Error{Code: ERR_INSERT_SELECT, Field: a.q.Rel}
	}
	if err := splitColumns(a.q.Set); err != nil {
		return err
	}
	a.splitDefaults()
	switch {
	case isRelation && a.q.List != nil:
		return &Error{Code: ERR_LIST_RECORD, Field: a.q.List}
	case isRelation && !isSelect && len(a.q.Set) == 0:
		return &Error{Code: ERR_REL_EMPTY, Field: a.q.Rel}
	case isRelation && !isSelect:
		err = a.rel()
	case isRelation:
		if err := a.rel(); err != nil {
			return err
		}
		if a.q.Select, err = a.nestedQuery(a.selected); err != nil {
			return err
		}
		err = nameColumns(a.q.Select)
	default:
		err = a.writes()
	}
	if err != nil {
		return err
	}
	if c := a.q.OnConflict; c != nil && c.Update != nil {
		names, hasAll := splitColumnList(c.Update.Tag)
		if hasAll {
			c.Updates = a.updatesOfAll(c)
		}
		for _, name := range names {
			if !slices.Contains(c.Updates, name) {
				c.Updates = append(c.Updates, name)
			}
		}
	}

	if a.returned != nil && a.q.IsMany && !a.isNested {
		switch {
		case a.q.OnConflict.canSkip():
			return &Error{Code: ERR_RETURN_CONFLICT, Field: a.returned}
		case a.q.From != nil, len(a.q.Where) > 0:
			return &Error{Code: ERR_RETURN_FROM, Field: a.returned}
		}
	}
	return a.results()
}

// rxSetColumn matches the start of an assignment.
var rxSetColumn = regexp.MustCompile(`^(` + rxIdent + `)\s*=\s*`)

// splitColumns separates the columns of the assignments from their values.
func splitColumns(set []*Cond) error {
	for _, item := range set {
		m := rxSetColumn.FindStringSubmatch(item.Parts[0])
		if m == nil {
			return &Error{Code: ERR_SET_COLUMN, Field: item.Field}
		}
		item.Column = m[1]
		item.Parts[0] = item.Parts[0][len(m[0]):]
	}
	return nil
}

// results analyzes what is returned by a query that writes.
func (a *analyzer) results() error {
	switch {
	case a.returned != nil && a.result != nil:
		return &Error{Code: ERR_RETURN_RESULT, Field: a.returned}
	case a.q.RowsAffected != nil && (a.returned != nil || a.result != nil):
		return &Error{Code: ERR_AFFECTED_RESULT, Field: a.q.RowsAffected}
	case a.returned != nil && a.isNested:
		return a.nestedReturn()
	case a.returned != nil:
		return a.returnColumns()
	case a.result != nil:
		return a.resultColumns()
	}
	return nil
}

// canSkip reports whether or not some of
// the rows may be neither inserted nor updated.
func (c *OnConflict) canSkip() bool {
	return c != nil && (c.DoNothing != nil || len(c.Where) > 0)
}

// writes analyzes the record, or the
// slice of them, whose columns are written.
func (a *analyzer) writes() error {
	if err := a.unnest(); err != nil {
		return err
	}
	columns, err := a.ownColumns("wi")
	if err != nil {
		return err
	}
	if a.q.List != nil {
		record, err := a.ownColumns("")
		if err != nil {
			return err
		}
		if columns, err = a.listed(a.q.List, record, columns); err != nil {
			return err
		}
	}
	if err := a.many(); err != nil {
		return err
	}
	for _, c := range columns {
		switch {
		case assigns(a.q.Defaults, c):
			// it's left out
		case c.IsDefault && (a.q.IsMany || a.q.SelectsRecord()):
			// a column that's left out has its default in each of the rows
		case a.q.Assigns(c):
			if a.q.IsMany { // the value can still be used, see [Query.Rows]
				a.q.Rows = append(a.q.Rows, c)
			}
		default:
			a.q.Writes = append(a.q.Writes, c)
			if !c.IsDefault {
				a.q.Rows = append(a.q.Rows, c)
			}
		}
	}
	if len(a.q.Writes) == 0 && len(a.q.Set) == 0 {
		return &Error{Code: ERR_REL_EMPTY, Field: a.q.Rel}
	}
	return nil
}

// many finds out whether there are many records to be written.
func (a *analyzer) many() error {
	a.q.IsMany = a.q.Target == SLICE
	switch {
	case a.q.Target == ITERATOR:
		return &Error{Code: ERR_WRITE_TYPE, Field: a.q.Rel}
	case a.q.IsUnnest && !a.q.IsMany:
		return &Error{Code: ERR_UNNEST_ONE, Field: a.q.Rel}
	}
	return nil
}

// unnest removes the option "unnest" from the "rel"
// tag, the other options are those of a single column.
func (a *analyzer) unnest() error {
	sql, opts, err := splitTag(a.q.Rel)
	if err != nil {
		return err
	}
	n := len(opts)
	opts = slices.DeleteFunc(opts, func(opt string) bool { return opt == "unnest" })
	if len(opts) == n {
		return nil
	}
	a.q.IsUnnest = true
	a.q.Rel.Tag = sql
	if len(opts) > 0 {
		a.q.Rel.Tag += ";" + strings.Join(opts, ",")
	}
	return nil
}

// onConflict analyzes the OnConflict field.
func (a *analyzer) onConflict(f *Field) (err error) {
	st, ok := f.Type.Underlying().(*types.Struct)
	if !ok || st.NumFields() == 0 {
		return &Error{Code: ERR_STRUCT_TYPE, Field: f}
	}
	c := &OnConflict{Field: f}
	a.q.OnConflict = c
	directives := map[string]**Field{
		"Conflict":      &c.Conflict,
		"ConflictWhere": &c.ConflictWhere,
		"Constraint":    &c.Constraint,
		"Update":        &c.Update,
		"DoNothing":     &c.DoNothing,
	}
	for i := range st.NumFields() {
		f := a.field(f.Path, st, i, "sql")
		sub := structOfFields(f.Type)
		target := directives[directive(f.Type)]
		switch {
		case target != nil && *target != nil:
			return &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
		case target != nil:
			*target = f
			if directive(f.Type) != "DoNothing" {
				err = checkText(f)
			}
		case f.Name() == "Set" && sub != nil:
			c.Set, err = a.set(f, sub)
		case f.Name() == "Where" && sub != nil:
			c.Where, err = a.conds(f, sub)
		default:
			return &Error{Code: ERR_FIELD_UNKNOWN, Field: f}
		}
		if err != nil {
			return err
		}
	}

	isUpdate := c.Update != nil || len(c.Set) > 0
	switch {
	case isUpdate == (c.DoNothing != nil), len(c.Where) > 0 && !isUpdate:
		return &Error{Code: ERR_CONFLICT_ACTION, Field: c.Field}
	case c.Conflict != nil && c.Constraint != nil,
		c.ConflictWhere != nil && c.Conflict == nil:
		return &Error{Code: ERR_CONFLICT_TARGET, Field: c.Field}
	}
	if c.Conflict != nil {
		// NOTE: these can also be expressions, e.g. "lower(email)"
		c.Columns = splitList(c.Conflict.Tag)
	}
	if c.Update != nil {
		names, _ := splitColumnList(c.Update.Tag)
		for _, name := range names {
			if !rxName.MatchString(name) {
				return &Error{Code: ERR_COLUMN_LIST, Field: c.Update, Value: name}
			}
		}
	}
	return nil
}

// splitList splits the tag by commas that aren't in parentheses.
func splitList(tag string) (items []string) {
	start := 0
	walk(tag, func(i, depth int) bool {
		if tag[i] == ',' && depth == 0 {
			items = append(items, strings.TrimSpace(tag[start:i]))
			start = i + 1
		}
		return true
	})
	return append(items, strings.TrimSpace(tag[start:]))
}

// updatesOfAll returns the columns for which "*" stands in
// Update, i.e. those that are written and that can't be in conflict.
func (a *analyzer) updatesOfAll(c *OnConflict) (names []string) {
	columns := a.q.Writes
	if a.q.Select != nil {
		columns = a.q.Select.Columns
	}
	for _, col := range columns {
		isSame := func(name string) bool { return relationName(name) == col.ResultName() }
		if !slices.ContainsFunc(c.Columns, isSame) {
			names = append(names, col.Name)
		}
	}
	for _, item := range slices.Concat(a.q.Set, a.q.Defaults) {
		if !slices.Contains(c.Columns, item.Column) {
			names = append(names, item.Column)
		}
	}
	return names
}

// set analyzes the assignments in st, which is the type of the parent.
func (a *analyzer) set(parent *Field, st *types.Struct) (items []*Cond, err error) {
	if st.NumFields() == 0 {
		return nil, &Error{Code: ERR_STRUCT_TYPE, Field: parent}
	}
	for i := range st.NumFields() {
		c := &Cond{Field: a.field(parent.Path, st, i, "sql")}
		if c.Tag == "" {
			return nil, &Error{Code: ERR_TAG_MISSING, Field: c.Field}
		}
		sub := structOfFields(c.Type)
		if sub != nil && isQueryStruct(sub) {
			err = a.subquery(c)
		} else {
			err = a.cond(c, sub)
		}
		if err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, nil
}

// relation returns the name by which the columns of
// the table in the "rel" tag are qualified.
func (a *analyzer) relation() string {
	if a.q.Alias != "" {
		return relationName(a.q.Alias)
	}
	return relationName(a.q.Table)
}

// returnColumns finds the columns of
// the Return directive among those of the record.
func (a *analyzer) returnColumns() error {
	isAll := a.returned.Tag == "*"
	a.skip = "" // the listed ones are always returned
	if isAll {
		a.skip = "r"
	}
	if err := a.rel(); err != nil {
		return err
	}
	columns, nested := a.q.Columns, a.q.NestedPtrs
	a.q.Columns, a.q.NestedPtrs = nil, nil

	if isAll {
		for _, c := range columns {
			if c.Relation == "" || c.Relation == a.relation() {
				a.q.Columns = append(a.q.Columns, c)
			}
		}
	} else {
		for name := range strings.SplitSeq(a.returned.Tag, ",") {
			name = strings.TrimSpace(name)
			c := findColumn(columns, name, a.relation())
			if c == nil {
				return &Error{Code: ERR_RETURN_COLUMN, Field: a.returned, Value: name}
			}
			a.q.Columns = append(a.q.Columns, c)
		}
	}
	for _, n := range nested {
		for _, c := range a.q.Columns {
			if c.IsInside(n) {
				a.q.NestedPtrs = append(a.q.NestedPtrs, n)
				break
			}
		}
	}
	return nil
}

// nestedReturn is like returnColumns, but for a query in With. Nothing is read
// into the record, so the columns don't need to have a field in it.
func (a *analyzer) nestedReturn() error {
	var columns []*Column
	if directive(a.q.Rel.Type) != "Relation" {
		a.skip = ""
		if a.returned.Tag == "*" {
			a.skip = "r"
		}
		if err := a.rel(); err != nil {
			return err
		}
		columns = a.q.Columns
		a.q.Columns, a.q.NestedPtrs = nil, nil
	}

	names := splitList(a.returned.Tag)
	if a.returned.Tag == "*" {
		names = nil
		for _, c := range columns {
			if c.Name != "" && (c.Relation == "" || c.Relation == a.relation()) {
				names = append(names, c.Name)
			}
		}
	}
	if len(names) == 0 {
		return &Error{Code: ERR_RETURN_ALL, Field: a.returned}
	}

	qualifier := a.q.Alias
	if qualifier == "" {
		qualifier = a.q.Table
	}
	for _, name := range names {
		if !rxName.MatchString(name) {
			return &Error{Code: ERR_COLUMN_LIST, Field: a.returned, Value: name}
		}
		c := &Column{
			SQL:      qualifier + "." + name,
			Name:     name,
			Ident:    name,
			Relation: a.relation(),
			Source:   relationName(name),
		}
		if found := findColumn(columns, name, a.relation()); found != nil {
			*c = *found
			c.Parent = nil
		}
		c.Field = a.returned
		c.IsUnread = true
		a.q.Columns = append(a.q.Columns, c)
	}
	a.q.Dest = a.returned
	return nil
}

// findColumn returns the column with the name in the
// result, either of the relation or an expression, or nil if there's none.
func findColumn(columns []*Column, name, relation string) *Column {
	if !rxName.MatchString(name) {
		return nil
	}
	for _, c := range columns {
		if (c.Relation == "" || c.Relation == relation) &&
			c.Name != "" && c.ResultName() == relationName(name) {
			return c
		}
	}
	return nil
}

// resultColumns analyzes the Result field. It's either a
// record, or a single value whose "sql" tag is the column.
func (a *analyzer) resultColumns() error {
	rel := *a.result
	r := &analyzer{fset: a.fset, pkg: a.pkg, opts: a.opts, q: &Query{Kind: a.q.Kind, Rel: &rel}, skip: "r"}
	if err := r.target(); err != nil {
		return err
	}
	// it's not known how many rows are inserted from a query, or updated
	isKnown := a.q.IsMany ||
		(a.q.Kind == INSERT && a.q.Select == nil && !a.q.SelectsRecord())
	if isKnown && a.q.IsMany != (r.q.Target != ONE) {
		return &Error{Code: ERR_RESULT_TARGET, Field: a.result, Value: a.q.Rel.Path}
	}

	// the same as the "rel" tag, that of a value includes the column
	isRecord := recordType(r.q.RowType) != nil
	rel.Tag = strings.TrimSpace(a.q.Table + " " + a.q.Alias)
	if !isRecord {
		if a.result.Tag == "" {
			return &Error{Code: ERR_TAG_MISSING, Field: a.result}
		}
		column, opts, _ := strings.Cut(a.result.Tag, ";")
		rel.Tag = strings.TrimSpace(a.q.Table+"."+strings.TrimSpace(column)+" "+a.q.Alias) + ";" + opts
	}
	if err := r.rel(); err != nil {
		return err
	}

	a.q.Dest = a.result
	a.q.Target, a.q.IterMethod = r.q.Target, r.q.IterMethod
	a.q.RowType, a.q.IsRecord = r.q.RowType, r.q.IsRecord
	a.q.Columns, a.q.NestedPtrs = r.q.Columns, r.q.NestedPtrs
	return nil
}
