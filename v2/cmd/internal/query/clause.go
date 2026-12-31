package query

import (
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Lock is a locking clause.
type Lock struct {
	*Field
	// The keyword of the clause, e.g. "FOR UPDATE".
	Keyword string
	// The relation whose rows are locked,
	// or an empty string if it's all of them.
	Relation string
	// "NOWAIT", "SKIP LOCKED", or an empty string.
	Option string
}

// lockKeywords are the keywords of the locking directives.
var lockKeywords = map[string]string{
	"ForUpdate":      "FOR UPDATE",
	"ForNoKeyUpdate": "FOR NO KEY UPDATE",
	"ForShare":       "FOR SHARE",
	"ForKeyShare":    "FOR KEY SHARE",
}

// Window is a window of the WINDOW clause.
type Window struct {
	*Field
	// The directives, or nil.
	PartitionBy, OrderBy, Frame *Field
}

// Join is a joined table or query.
type Join struct {
	// The directive. Its tag is the text of the join
	// without the conditions in On, unless Query is set.
	*Field
	// The keyword of the join, e.g. "LEFT JOIN".
	Keyword string
	// The joined query, or nil.
	Query *Query
	// The joined function, or nil if it's a table, a query,
	// or a function whose arguments are written in the tag.
	Func *Func
	// The alias of the joined query.
	Alias string
	// Indicates whether the query can use the relations that precede it.
	IsLateral bool
	// The conditions of the join.
	On []*Cond
}

// CTE is a query of a WITH clause.
type CTE struct {
	*Field
	// The name, as written in the tag.
	Name string
	// "MATERIALIZED", "NOT MATERIALIZED", or an empty string.
	Option string
	Query  *Query
	// Indicates whether the query refers to itself.
	IsRecursive bool
}

// TableName returns the name by which queries can select from c.
func (c *CTE) TableName() string {
	return relationName(c.Name)
}

// SetOp is a query whose result is combined with that of another one.
type SetOp struct {
	*Field
	// The keyword of the operation, e.g. "UNION ALL".
	Keyword string
	Query   *Query
}

// joinKeywords are the keywords of the join directives.
var joinKeywords = map[string]string{
	"InnerJoin": "INNER JOIN",
	"LeftJoin":  "LEFT JOIN",
	"RightJoin": "RIGHT JOIN",
	"FullJoin":  "FULL JOIN",
	"CrossJoin": "CROSS JOIN",
}

// Limit is the argument of LIMIT or OFFSET.
type Limit struct {
	*Field
	// Indicates whether the argument is the value of the field, with the tag
	// as an optional default. If not, the argument is the tag of a directive.
	HasValue bool
	// Indicates whether the field is a pointer, whose value is
	// then used as it is: nil is no limit, and zero is zero.
	IsPtr bool
}

// clause analyzes a field other than the
// "rel" field. The f must have its "sql" tag.
func (a *analyzer) clause(f *Field) (err error) {
	dir := directive(f.Type)
	switch f.Name() {
	case "Join":
		return a.join(f)
	case "Window":
		return a.windows(f)
	case "Where", "Having":
		st, ok := f.Type.Underlying().(*types.Struct)
		if !ok {
			return &Error{Code: ERR_STRUCT_TYPE, Field: f}
		}
		conds, err := a.conds(f, st)
		if f.Name() == "Where" {
			a.q.Where = conds
		} else {
			a.q.Having = conds
		}
		return err
	}

	// clauses that can be repeated
	if m := rxSetOpName.FindStringSubmatch(f.Name()); m != nil {
		return a.setOp(f, strings.ToUpper(m[1]), m[2] != "")
	}
	if keyword := lockKeywords[dir]; keyword != "" {
		return a.lock(f, keyword)
	}

	single := map[string]**Field{
		"Distinct":   &a.q.Distinct,
		"DistinctOn": &a.q.DistinctOn,
		"GroupBy":    &a.q.GroupBy,
		"OrderBy":    &a.q.OrderBy,
	}
	limits := map[string]**Limit{
		"Limit":  &a.q.Limit,
		"Offset": &a.q.Offset,
	}
	name := dir
	if name == "" {
		name = f.Name()
	}
	switch target, limit := single[dir], limits[name]; {
	case (target != nil && *target != nil) || (limit != nil && *limit != nil):
		return &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
	case target != nil:
		*target = f
		switch {
		case dir != "Distinct":
			return checkText(f)
		case f.Tag != "":
			return &Error{Code: ERR_DISTINCT_TAG, Field: f}
		}
		return nil
	case limit != nil && dir != "":
		*limit = &Limit{Field: f}
		return checkText(f)
	case limit != nil:
		*limit, err = a.limit(f)
		return err
	}
	return &Error{Code: ERR_FIELD_UNKNOWN, Field: f}
}

// notWithAggregate returns a field with a clause that makes no
// sense with Count, or with Exists, or nil if there's none.
func (a *analyzer) notWithAggregate() *Field {
	fields := []*Field{a.q.Distinct, a.q.DistinctOn, a.q.OrderBy}
	if a.q.Rel.Name() == "Count" { // there would be more counts, or none
		fields = append(fields, a.q.GroupBy)
		if len(a.q.Having) > 0 {
			fields = append(fields, a.q.Having[0].Field)
		}
	}
	for _, l := range []*Limit{a.q.Limit, a.q.Offset} {
		if l != nil {
			fields = append(fields, l.Field)
		}
	}
	for _, w := range a.q.Windows {
		fields = append(fields, w.Field)
	}
	for _, op := range a.q.SetOps {
		fields = append(fields, op.Field)
	}
	for _, c := range a.q.Locks {
		fields = append(fields, c.Field)
	}

	for _, f := range fields {
		if f != nil {
			return f
		}
	}
	return nil
}

// lock analyzes a locking directive.
func (a *analyzer) lock(f *Field, keyword string) error {
	l := &Lock{Field: f, Keyword: keyword}
	a.q.Locks = append(a.q.Locks, l)
	if f.Tag == "" {
		return nil
	}
	relation, opts, err := splitTag(f)
	if err != nil {
		return err
	}
	if !rxName.MatchString(relation) {
		return &Error{Code: ERR_LOCK_RELATION, Field: f}
	}
	l.Relation = relation
	for _, opt := range opts {
		if opt != "nowait" && opt != "skip locked" {
			return &Error{Code: ERR_OPTION_UNKNOWN, Field: f, Value: opt}
		}
		l.Option = strings.ToUpper(opt)
	}
	return nil
}

// windows analyzes the Window field.
func (a *analyzer) windows(window *Field) error {
	st, ok := window.Type.Underlying().(*types.Struct)
	if !ok || st.NumFields() == 0 {
		return &Error{Code: ERR_STRUCT_TYPE, Field: window}
	}
	for i := range st.NumFields() {
		w := &Window{Field: a.field(window.Path, st, i, "sql")}
		if !rxName.MatchString(w.Tag) {
			return &Error{Code: ERR_WITH_NAME, Field: w.Field}
		}
		sub := structOfFields(w.Type)
		if sub == nil {
			return &Error{Code: ERR_STRUCT_TYPE, Field: w.Field}
		}
		directives := map[string]**Field{
			"PartitionBy": &w.PartitionBy,
			"OrderBy":     &w.OrderBy,
			"Frame":       &w.Frame,
		}
		for i := range sub.NumFields() {
			f := a.field(w.Path, sub, i, "sql")
			target := directives[directive(f.Type)]
			switch {
			case target == nil:
				return &Error{Code: ERR_FIELD_UNKNOWN, Field: f}
			case *target != nil:
				return &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
			}
			*target = f
			if err := checkText(f); err != nil {
				return err
			}
		}
		a.q.Windows = append(a.q.Windows, w)
	}
	return nil
}

// with analyzes the With field.
func (a *analyzer) with(with *Field) error {
	st, ok := with.Type.Underlying().(*types.Struct)
	if !ok || st.NumFields() == 0 {
		return &Error{Code: ERR_STRUCT_TYPE, Field: with}
	}
	for i := range st.NumFields() {
		cte := &CTE{Field: a.field(with.Path, st, i, "sql")}
		if cte.Tag == "" {
			return &Error{Code: ERR_TAG_MISSING, Field: cte.Field}
		}
		name, opts, err := splitTag(cte.Field)
		if err != nil {
			return err
		}
		if !rxName.MatchString(name) {
			return &Error{Code: ERR_WITH_NAME, Field: cte.Field}
		}
		cte.Name = name
		for _, opt := range opts {
			if opt != "materialized" && opt != "not materialized" {
				return &Error{Code: ERR_OPTION_UNKNOWN, Field: cte.Field, Value: opt}
			}
			cte.Option = strings.ToUpper(opt)
		}

		kind := withKind(cte.Field)
		if kind != SELECT && a.isNested {
			return &Error{Code: ERR_NESTED_KIND, Field: cte.Field}
		}
		if cte.Query, err = a.queryOfKind(cte.Field, kind); err != nil {
			return err
		}
		switch q := cte.Query; {
		case q.IsMany && !q.IsUnnest:
			return &Error{Code: ERR_WITH_UNNEST, Field: q.Rel}
		case q.RowsAffected != nil:
			return &Error{Code: ERR_WITH_AFFECTED, Field: q.RowsAffected}
		}
		if cte.Query.Raw == nil {
			if err := nameColumns(cte.Query); err != nil {
				return err
			}
		}
		for _, op := range cte.Query.SetOps {
			if op.Query.selectsFrom(cte.TableName()) {
				cte.IsRecursive = true
			}
		}
		a.q.With = append(a.q.With, cte)
	}
	return nil
}

// rxVerb matches the name of a field whose query writes.
var rxVerb = regexp.MustCompile(`^(?:Insert|Update|Delete|Merge)(?:[A-Z0-9_]|$)`)

// withKind returns the kind of the query in a field of With. It's given by
// the name of the field's type, or of the field itself if the type has none.
func withKind(f *Field) Kind {
	n, ok := types.Unalias(f.Type).(*types.Named)
	switch {
	case ok:
		return kindOf(n.Obj().Name())
	case rxVerb.MatchString(f.Name()):
		return kindOf(f.Name())
	}
	return SELECT
}

// nameColumns makes sure that the columns of
// the query have names, so that it can be selected from.
func nameColumns(q *Query) error {
	for _, c := range q.Columns {
		switch {
		case c.Name == "":
			return &Error{Code: ERR_COLUMN_UNNAMED, Field: c.Field}
		case c.IsCoalesced && !rxAlias.MatchString(c.SQL):
			c.SQL += " AS " + c.Name
		}
	}
	return nil
}

// selectsFrom reports whether or not the query selects from the table.
func (q *Query) selectsFrom(table string) bool {
	for _, t := range q.Tables {
		if t == table {
			return true
		}
	}
	for _, sub := range q.Queries {
		if sub.selectsFrom(table) {
			return true
		}
	}
	return slices.ContainsFunc(q.SetOps, func(op *SetOp) bool {
		return op.Query.selectsFrom(table)
	})
}

// nestedQuery analyzes a field that is itself a struct of a query that selects.
func (a *analyzer) nestedQuery(f *Field) (*Query, error) {
	if n, ok := types.Unalias(f.Type).(*types.Named); ok && kindOf(n.Obj().Name()) != SELECT {
		return nil, &Error{Code: ERR_NESTED_KIND, Field: f}
	}
	q, err := a.queryOfKind(f, SELECT)
	if err == nil && q.Raw != nil {
		return nil, &Error{Code: ERR_RAW_NESTED, Field: f}
	}
	return q, err
}

// queryOfKind analyzes a field that is itself a query struct of the kind.
func (a *analyzer) queryOfKind(f *Field, kind Kind) (*Query, error) {
	st, ok := f.Type.Underlying().(*types.Struct)
	if !ok || st.NumFields() == 0 {
		return nil, &Error{Code: ERR_STRUCT_TYPE, Field: f}
	}
	if isCallType(f.Type) {
		return nil, &Error{Code: ERR_CALL_NESTED, Field: f}
	}
	q, err := a.query(f, kind, f.Path, st)
	if err != nil || kind != SELECT {
		return q, err
	}
	return q, checkColumns(q)
}

// The number is for when there are more of the same operation.
var rxSetOpName = regexp.MustCompile(`^(Union|Intersect|Except)(All)?\d*$`)

// setOp analyzes a field with the query of a set operation.
func (a *analyzer) setOp(f *Field, keyword string, isAll bool) error {
	// INTERSECT takes precedence over the other operations,
	// the query would not be executed in the order of the fields.
	if n := len(a.q.SetOps); keyword == "INTERSECT" && n > 0 &&
		!strings.HasPrefix(a.q.SetOps[n-1].Keyword, keyword) {
		return &Error{Code: ERR_INTERSECT_ORDER, Field: f, Value: a.q.SetOps[n-1].Path}
	}
	if isAll {
		keyword += " ALL"
	}
	q, err := a.nestedQuery(f)
	if err != nil {
		return err
	}
	a.q.SetOps = append(a.q.SetOps, &SetOp{f, keyword, q})
	return nil
}

// limit analyzes the Limit, or the Offset, field.
func (a *analyzer) limit(f *Field) (*Limit, error) {
	l := &Limit{Field: f, HasValue: true}
	typ := f.Type.Underlying()
	if p, ok := typ.(*types.Pointer); ok {
		l.IsPtr = true
		typ = p.Elem().Underlying()
	}
	if b, ok := typ.(*types.Basic); !ok || b.Info()&types.IsInteger == 0 {
		return nil, &Error{Code: ERR_LIMIT_TYPE, Field: f}
	}
	if f.Tag != "" {
		_, err := strconv.ParseUint(f.Tag, 10, 63)
		if err != nil || l.IsPtr {
			return nil, &Error{Code: ERR_LIMIT_DEFAULT, Field: f}
		}
	}
	return l, nil
}

// checkText checks a tag that is copied to the query as it is.
func checkText(f *Field) error {
	if f.Tag == "" {
		return &Error{Code: ERR_TAG_MISSING, Field: f}
	}
	parts, err := splitValues(f)
	if err == nil && len(parts) > 1 {
		err = &Error{Code: ERR_NO_VALUE, Field: f}
	}
	return err
}

// join analyzes the Join field.
func (a *analyzer) join(join *Field) error {
	st, ok := join.Type.Underlying().(*types.Struct)
	if !ok || st.NumFields() == 0 {
		return &Error{Code: ERR_STRUCT_TYPE, Field: join}
	}
	return a.joins(join, st, 0)
}

// joins analyzes the joins in st, starting with the field with
// the index first. The st is the type of the field join.
func (a *analyzer) joins(join *Field, st *types.Struct, first int) error {
	for i := first; i < st.NumFields(); i++ {
		f := a.field(join.Path, st, i, "sql")
		if sub := structOfFields(f.Type); sub != nil && sub.NumFields() > 0 {
			if err := a.joinStruct(f, sub); err != nil {
				return err
			}
			continue
		}
		j, err := newJoin(f)
		if err != nil {
			return err
		}
		a.q.Joins = append(a.q.Joins, j)
	}
	return nil
}

// newJoin returns the join of the directive.
func newJoin(f *Field) (*Join, error) {
	keyword, ok := joinKeywords[directive(f.Type)]
	if !ok {
		return nil, &Error{Code: ERR_JOIN_TYPE, Field: f}
	}
	return &Join{Field: f, Keyword: keyword}, checkText(f)
}

// joinStruct analyzes a join that's a struct, i.e. a directive
// followed by the join's conditions, and by the query to be joined.
func (a *analyzer) joinStruct(f *Field, st *types.Struct) error {
	j, err := newJoin(a.field(f.Path, st, 0, "sql"))
	if err != nil {
		return err
	}

	var conds []*types.Var
	var tags []string
	for i := 1; i < st.NumFields(); i++ {
		switch field := a.field(f.Path, st, i, "sql"); field.Name() {
		case "Query":
			err = a.joinQuery(j, field)
		case "Args":
			j.Func, _, err = a.newFunc(j.Field, j.Tag, field)
		default:
			conds = append(conds, st.Field(i))
			tags = append(tags, st.Tag(i))
		}
		if err != nil {
			return err
		}
	}
	if len(conds) > 0 {
		if j.On, err = a.conds(f, types.NewStruct(conds, tags)); err != nil {
			return err
		}
	}

	isCross := j.Keyword == "CROSS JOIN"
	if (isCross && len(conds) > 0) || (!isCross && !j.IsLateral && j.Func == nil && len(conds) == 0) {
		return &Error{Code: ERR_JOIN_CONDITION, Field: f, Value: j.Keyword}
	}
	a.q.Joins = append(a.q.Joins, j)
	return nil
}

// joinQuery analyzes the query to be joined. The
// tag of the join is then the alias with options.
func (a *analyzer) joinQuery(j *Join, f *Field) error {
	alias, opts, err := splitTag(j.Field)
	if err != nil {
		return err
	}
	if !rxName.MatchString(alias) {
		return &Error{Code: ERR_WITH_NAME, Field: j.Field}
	}
	j.Alias = alias
	for _, opt := range opts {
		if opt != "lateral" {
			return &Error{Code: ERR_OPTION_UNKNOWN, Field: j.Field, Value: opt}
		}
		j.IsLateral = true
	}

	if j.Query, err = a.nestedQuery(f); err != nil {
		return err
	}
	return nameColumns(j.Query)
}

// relations collects the names of the selected tables. It also
// marks the columns, and the nested pointers, of the relations
// whose rows can be missing because of an outer join.
func (a *analyzer) relations() {
	name := a.q.Alias
	if name == "" {
		name = a.q.Table
	}
	relations := []string{relationName(name)}
	nullable := make(map[string]bool)

	a.q.Tables = make(map[string]string)
	a.q.Queries = make(map[string]*Query)
	addTable := func(name, table string) {
		a.q.Tables[name] = ""
		if rxName.MatchString(table) {
			a.q.Tables[name] = relationName(table)
		}
	}
	addTable(relations[0], a.q.Table)
	if a.q.Func != nil {
		a.q.Tables[relations[0]] = ""
	}

	joins := a.q.Joins
	switch {
	case a.q.Kind == INSERT:
		joins = nil // RETURNING can't use them
	case a.q.From != nil:
		// the joins are with the first item, not with the updated table
		joins = append([]*Join{a.q.From}, joins...)
		relations = nil
	}
	for _, j := range joins {
		name := joinedRelation(j.Tag)
		if j.Query != nil {
			name = relationName(j.Alias)
		}
		if j.Keyword == "RIGHT JOIN" || j.Keyword == "FULL JOIN" {
			for _, r := range relations {
				nullable[r] = true
			}
		}
		if j.Keyword == "LEFT JOIN" || j.Keyword == "FULL JOIN" {
			nullable[name] = true
		}
		relations = append(relations, name)
		switch {
		case j.Query != nil:
			a.q.Queries[name] = j.Query
		case j.Func != nil:
			a.q.Tables[name] = ""
		default:
			addTable(name, rxJoinedTable.FindString(j.Tag))
		}
	}
	if a.q.BySource() != nil && a.q.From != nil { // these match none of the source's rows
		for _, r := range relations {
			nullable[r] = true
		}
	}
	for _, c := range a.q.Columns {
		c.IsOuter = c.Relation != "" && nullable[c.Relation]
	}
	for _, n := range a.q.NestedPtrs {
		n.IsOptional = n.Relation != "" && nullable[n.Relation]
	}
}

// rxJoinedTable matches the table at the start of a join's tag.
var rxJoinedTable = regexp.MustCompile(`^` + rxIdent + `(?:\.` + rxIdent + `)*`)

// relationName returns the name by which the columns of the
// relation are qualified, e.g. "users" for "public.users".
func relationName(s string) string {
	name := rxLastName.FindString(s)
	if strings.HasPrefix(name, `"`) {
		return strings.ReplaceAll(name[1:len(name)-1], `""`, `"`)
	}
	return strings.ToLower(name)
}

// joinedRelation returns the name of the relation in the tag of a join, i.e.
// the last name before the join's condition, e.g. "p" for "posts p ON ...". It
// returns an empty string if there's none.
func joinedRelation(tag string) string {
	end, word := len(tag), 0 // the end of the last word
	walk(tag, func(i, depth int) bool {
		if i < word {
			return true
		}
		w := rxWord.FindString(tag[i:])
		word = i + len(w)
		if depth == 0 && (strings.EqualFold(w, "on") || strings.EqualFold(w, "using")) {
			end = i
			return false
		}
		return true
	})

	item := strings.TrimSpace(tag[:end])
	if strings.HasSuffix(item, ")") { // the arguments, or column aliases
		walk(item, func(i, depth int) bool {
			if item[i] == '(' && depth == 1 {
				end = i
			}
			return true
		})
		item = strings.TrimSpace(item[:end])
	}
	return relationName(item)
}
