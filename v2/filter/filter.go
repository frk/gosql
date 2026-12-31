// Package filter is used by the FilterXxx types, i.e. by structs with which
// the end-users of a program can filter, sort, and page through the results of
// a query. The struct has to embed Params, the rest is generated.
package filter

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/frk/fql"
)

// Op is a comparison operator.
type Op string

const (
	EQ Op = "="
	NE Op = "<>"
	GT Op = ">"
	LT Op = "<"
	GE Op = ">="
	LE Op = "<="
)

var (
	// ErrEmpty is returned by an UPDATE, or a DELETE, whose filter
	// has no conditions, unless the query has gosql.All.
	ErrEmpty = errors.New("filter: there are no conditions")
	// ErrPaging is returned by an UPDATE, or a DELETE,
	// whose filter is sorted or limited.
	ErrPaging = errors.New("filter: a query that writes can't be sorted or limited")
)

// Error is an error in the end-user's input.
type Error struct {
	// The key of the column.
	Key string
	// What's wrong with it.
	Reason string
	// The error from converting the value, or nil.
	Err error
}

func (e *Error) Error() string {
	msg := fmt.Sprintf("filter: %q: %s", e.Key, e.Reason)
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Err }

// Params holds the conditions, the sort order,
// and the limits. The zero value has none of them.
type Params struct {
	conds               []cond
	sort                []string
	limit, offset, page int
	err                 error
}

// cond is a condition split by its parameters.
type cond struct {
	parts  []string
	values []any
}

// Limit sets the maximum number of rows, 0 is no limit.
func (p *Params) Limit(n int) { p.limit = n }

// Offset sets the number of rows to be skipped.
func (p *Params) Offset(n int) { p.offset = n }

// Page sets the number of the page, starting with 1. The
// size of a page is the limit. It's used only if there's no offset.
func (p *Params) Page(n int) { p.page = n }

////////////////////////////////////////////////////////////////////////////////
// The rest is used by the generated code.
////////////////////////////////////////////////////////////////////////////////

// Columns are the columns that end-users can use, by their keys.
type Columns map[string]Column

type Column struct {
	// The column, or an expression.
	SQL string
	// Converts a value from the end-user's filter to the type of the field.
	Value func(any) (any, error)
	// The column can only be compared with null.
	OnlyNull bool
	// The column can't be sorted by, or compared with operators like ">".
	Unordered bool
	// The column can be NULL, those rows are always sorted as the last ones.
	NullsLast bool
}

// Value converts a value from the end-user's filter to T. They have
// the same representation as in JSON, that's where the keys come from too.
func Value[T any](v any) (any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out T
	err = json.Unmarshal(b, &out)
	return out, err
}

// Parse returns a function that converts a value from the
// end-user's filter to S, see [Value], and passes it to parse.
func Parse[S, T any](parse func(S) (T, error)) func(any) (any, error) {
	return func(v any) (any, error) {
		s, err := Value[S](v)
		if err != nil {
			return nil, err
		}
		return parse(s.(S))
	}
}

var operators = map[fql.CmpOp]Op{
	fql.CmpEq: EQ,
	fql.CmpNe: NE,
	fql.CmpGt: GT,
	fql.CmpLt: LT,
	fql.CmpGe: GE,
	fql.CmpLe: LE,
}

// ParseFilter adds the conditions from the string, which is
// in the language of the package github.com/frk/fql. They're in parentheses,
// so that an OR can't get around the other conditions.
func ParseFilter(p *Params, columns Columns, s string) error {
	s = strings.Trim(s, ";, ")
	if s == "" {
		return nil
	}

	c := cond{parts: []string{"("}}
	add := func(text string) { c.parts[len(c.parts)-1] += text }

	var last fql.Token
	z := fql.NewTokenizer(s)
	for {
		tok, err := z.Next()
		if err == fql.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch tok {
		case fql.LPAREN:
			if last == fql.RULE || last == fql.RPAREN {
				return errors.New(`filter: missing "," or ";" before "("`)
			}
			add("(")
		case fql.RPAREN:
			if last == fql.AND || last == fql.OR {
				return errors.New(`filter: missing condition before ")"`)
			}
			add(")")
		case fql.AND:
			add(" AND ")
		case fql.OR:
			add(" OR ")
		case fql.RULE:
			rule := z.Rule()
			column, value, err := columns.rule(rule)
			switch {
			case err != nil:
				return err
			case value == nil:
				add(column.SQL + isNull(operators[rule.Cmp]))
			default:
				add(column.SQL + " " + string(operators[rule.Cmp]) + " ")
				c.values = append(c.values, value)
				c.parts = append(c.parts, "")
			}
		}
		last = tok
	}
	add(")")
	p.conds = append(p.conds, c)
	return nil
}

// rule returns the column, and the value,
// of the rule. The value is nil if it's null.
func (columns Columns) rule(rule *fql.Rule) (c Column, value any, err error) {
	c, ok := columns[rule.Key]
	isEqual := rule.Cmp == fql.CmpEq || rule.Cmp == fql.CmpNe
	switch {
	case !ok:
		return c, nil, &Error{Key: rule.Key, Reason: "unknown key"}
	case rule.Val == fql.Null:
		return c, nil, nil // the operator was already checked
	case c.OnlyNull:
		return c, nil, &Error{Key: rule.Key, Reason: "it can only be compared with null"}
	case c.Unordered && !isEqual:
		return c, nil, &Error{Key: rule.Key, Reason: "it can only be compared with : and :!"}
	}
	if value, err = c.Value(rule.Val); err != nil {
		return c, nil, &Error{Key: rule.Key, Reason: "invalid value", Err: err}
	}
	return c, value, nil
}

func isNull(op Op) string {
	if op == NE {
		return " IS NOT NULL"
	}
	return " IS NULL"
}

// ParseSort adds the keys, which are separated by
// commas, to the sort order. A "-" before a key means descending.
func ParseSort(p *Params, columns Columns, s string) error {
	var sort []string
	for key := range strings.SplitSeq(s, ",") {
		key, isDesc := strings.CutPrefix(strings.TrimSpace(key), "-")
		if key == "" {
			continue
		}
		c, ok := columns[key]
		switch {
		case !ok:
			return &Error{Key: key, Reason: "unknown key"}
		case c.OnlyNull || c.Unordered:
			return &Error{Key: key, Reason: "it can't be sorted by"}
		}
		item := c.SQL
		if isDesc {
			item += " DESC"
		}
		if c.NullsLast {
			item += " NULLS LAST"
		}
		sort = append(sort, item)
	}
	p.sort = append(p.sort, sort...)
	return nil
}

// Add adds a condition for the column. It's compared with
// NULL if the value is a nil pointer.
func Add[T any](p *Params, column string, op Op, value T) {
	v := reflect.ValueOf(&value).Elem()
	isNil := v.Kind() == reflect.Pointer && v.IsNil()
	if arg, ok := any(value).(interface{ IsNil() bool }); ok { // sqldb.Value
		isNil = isNil || arg.IsNil()
	}
	switch op {
	case EQ, NE:
		if isNil {
			p.conds = append(p.conds, cond{parts: []string{column + isNull(op)}})
			return
		}
	case GT, LT, GE, LE:
		if isNil {
			p.err = fmt.Errorf("filter: %s can't be compared with nil using %q", column, op)
			return
		}
	default:
		p.err = fmt.Errorf("filter: unknown operator %q for %s", op, column)
		return
	}
	p.conds = append(p.conds, cond{
		parts:  []string{column + " " + string(op) + " ", ""},
		values: []any{value},
	})
}

// Search adds a full text search. It finds the rows that
// have all of the words of the text, or words that start with them.
func Search(p *Params, column, text string) {
	words := strings.Fields(text)
	if len(words) == 0 {
		return
	}
	quote := strings.NewReplacer(`'`, `''`, `\`, `\\`)
	for i, w := range words {
		words[i] = `'` + quote.Replace(w) + `':*`
	}
	p.conds = append(p.conds, cond{
		parts:  []string{column + " @@ to_tsquery('simple', ", ")"},
		values: []any{strings.Join(words, " & ")},
	})
}

// Where returns the conditions, and the arguments with their values added.
// The keyword is the one that precedes the first of them, i.e. WHERE or AND.
func Where(p *Params, keyword string, args []any) (string, []any, error) {
	if p.err != nil {
		return "", nil, p.err
	}
	var sb strings.Builder
	for _, c := range p.conds {
		sb.WriteString("\n\t" + keyword + " " + c.parts[0])
		for i, v := range c.values {
			args = append(args, v)
			sb.WriteString("$" + strconv.Itoa(len(args)) + c.parts[i+1])
		}
		keyword = "AND"
	}
	return sb.String(), args, nil
}

// WriteWhere is like Where, but for a query that writes. The
// isAll says whether the filter can be without conditions.
func WriteWhere(p *Params, keyword string, args []any, isAll bool) (string, []any, error) {
	switch {
	case len(p.sort) > 0 || p.limit != 0 || p.offset != 0 || p.page != 0:
		return "", nil, ErrPaging
	case len(p.conds) == 0 && p.err == nil && !isAll:
		return "", nil, ErrEmpty
	}
	return Where(p, keyword, args)
}

// OrderBy returns the ORDER BY clause. The
// query's own order, if any, follows the one of the end-user.
func OrderBy(p *Params, own string) string {
	items := p.sort
	if own != "" {
		items = append(items[:len(items):len(items)], own)
	}
	if len(items) == 0 {
		return ""
	}
	return "\n\tORDER BY " + strings.Join(items, ", ")
}

// Limit returns the LIMIT and OFFSET clauses, and
// a copy of the arguments with their values added.
func Limit(p *Params, args []any) (string, []any) {
	sql := ""
	args = args[:len(args):len(args)]
	if p.limit != 0 {
		args = append(args, p.limit)
		sql += "\n\tLIMIT $" + strconv.Itoa(len(args))
	}
	if n := p.start(); n != 0 {
		args = append(args, n)
		sql += "\n\tOFFSET $" + strconv.Itoa(len(args))
	}
	return sql, args
}

// start returns the number of rows to be skipped.
func (p *Params) start() int {
	if p.offset == 0 && p.page > 1 {
		return (p.page - 1) * p.limit
	}
	return p.offset
}

// IsComplete reports whether the n rows that were returned are
// known to be all of them, so that they don't need to be counted.
func IsComplete(p *Params, n int) bool {
	return p.start() == 0 && (p.limit == 0 || n < p.limit)
}
