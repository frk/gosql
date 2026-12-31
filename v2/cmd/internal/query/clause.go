package query

import (
	"go/types"
	"strconv"
	"strings"
)

// Join is a joined relation.
type Join struct {
	*Field
	// The keywords of the join, e.g. "LEFT JOIN".
	Keyword string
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

// field returns the field of l, or nil if l is nil.
func (l *Limit) field() *Field {
	if l == nil {
		return nil
	}
	return l.Field
}

// clause analyzes a field that's neither the
// "rel" field nor Where. The f must have its "sql" tag.
func (a *analyzer) clause(f *Field) (err error) {
	switch dir := directive(f.Type); {
	case f.Path == "Join":
		return a.join(f)
	case dir == "OrderBy" && a.q.OrderBy != nil,
		(dir == "Limit" || f.Path == "Limit") && a.q.Limit != nil,
		(dir == "Offset" || f.Path == "Offset") && a.q.Offset != nil:
		return &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
	case dir == "OrderBy":
		a.q.OrderBy = f
		return checkText(f)
	case dir == "Limit" || dir == "Offset":
		err = checkText(f)
	case f.Path == "Limit" || f.Path == "Offset":
		return a.limit(f)
	default:
		return &Error{Code: ERR_FIELD_UNKNOWN, Field: f}
	}

	if directive(f.Type) == "Limit" {
		a.q.Limit = &Limit{Field: f}
	} else {
		a.q.Offset = &Limit{Field: f}
	}
	return err
}

// limit analyzes the Limit, or the Offset, field.
func (a *analyzer) limit(f *Field) error {
	l := &Limit{Field: f, HasValue: true}
	typ := f.Type.Underlying()
	if p, ok := typ.(*types.Pointer); ok {
		l.IsPtr = true
		typ = p.Elem().Underlying()
	}
	if b, ok := typ.(*types.Basic); !ok || b.Info()&types.IsInteger == 0 {
		return &Error{Code: ERR_LIMIT_TYPE, Field: f}
	}
	if f.Tag != "" {
		_, err := strconv.ParseUint(f.Tag, 10, 63)
		if err != nil || l.IsPtr {
			return &Error{Code: ERR_LIMIT_DEFAULT, Field: f}
		}
	}

	if f.Path == "Limit" {
		a.q.Limit = l
	} else {
		a.q.Offset = l
	}
	return nil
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
	for i := range st.NumFields() {
		f := a.field(join.Path, st, i, "sql")
		keyword, ok := joinKeywords[directive(f.Type)]
		if !ok {
			return &Error{Code: ERR_JOIN_TYPE, Field: f}
		}
		if err := checkText(f); err != nil {
			return err
		}
		a.q.Joins = append(a.q.Joins, &Join{Field: f, Keyword: keyword})
	}
	return nil
}

// outerJoins marks the columns, and the nested pointers, of the
// relations whose rows can be missing because of an outer join.
func (a *analyzer) outerJoins() {
	name := a.q.Alias
	if name == "" {
		name = a.q.Table
	}
	relations := []string{relationName(name)}
	nullable := make(map[string]bool)

	for _, j := range a.q.Joins {
		name := joinedRelation(j.Tag)
		if j.Keyword == "RIGHT JOIN" || j.Keyword == "FULL JOIN" {
			for _, r := range relations {
				nullable[r] = true
			}
		}
		if j.Keyword == "LEFT JOIN" || j.Keyword == "FULL JOIN" {
			nullable[name] = true
		}
		relations = append(relations, name)
	}
	for _, c := range a.q.Columns {
		c.IsOuter = c.Relation != "" && nullable[c.Relation]
	}
	for _, n := range a.q.NestedPtrs {
		n.IsOptional = n.Relation != "" && nullable[n.Relation]
	}
}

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
