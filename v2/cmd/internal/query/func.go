package query

import (
	"go/types"
	"regexp"
	"strings"
)

// Func is a function from which a query selects, or a procedure.
type Func struct {
	// The field whose tag has the name followed by "()".
	*Field
	// The name, as written in the tag.
	Name string
	// The rest of the tag, e.g. the alias.
	Rest string
	// The arguments. Those for the output parameters
	// of a procedure are added when the query is checked.
	Args []*Arg

	// These are set when the query is checked.
	IsProcedure  bool
	IsOverloaded bool
}

// Arg is an argument of a function. Its SQL
// includes the name of the parameter, if it has one.
type Arg struct {
	*Cond
	// The name of the parameter, or an empty
	// string if it's passed by its position.
	Name string
	// Indicates whether the argument is an array
	// with the values of a variadic parameter.
	IsVariadic bool
}

var (
	rxFunc = regexp.MustCompile(`^(` + rxIdent + `(?:\.` + rxIdent + `)*)\(\)` +
		`((?:\s+(?i:WITH ORDINALITY))?(?:\s+(?:(?i:AS)\s+)?(` + rxIdent + `)(?:\s*\(.+\))?)?)$`)
	rxArgName = regexp.MustCompile(`^(` + rxIdent + `)\s*=>\s*`)
	// A name alone would match types like Callback.
	rxCall = regexp.MustCompile(`^[Cc]all(?:[A-Z0-9_]|$)`)
)

// IsCall reports whether or not the name is that
// of a query struct that only calls a function, or a procedure.
func IsCall(name string) bool {
	return rxCall.MatchString(name)
}

// Funcs returns the functions that are used by
// the query itself, not those of the nested queries.
func (q *Query) Funcs() (funcs []*Func) {
	if q.Func != nil {
		funcs = append(funcs, q.Func)
	}
	if q.From != nil && q.From.Func != nil {
		funcs = append(funcs, q.From.Func)
	}
	for _, j := range q.Joins {
		if j.Func != nil {
			funcs = append(funcs, j.Func)
		}
	}
	return funcs
}

// newFunc returns the function with the arguments, and its alias. The tag is
// that of f without options. The args can be nil if there are none.
func (a *analyzer) newFunc(f *Field, tag string, args *Field) (fn *Func, alias string, err error) {
	m := rxFunc.FindStringSubmatch(tag)
	switch {
	case m == nil && args != nil:
		return nil, "", &Error{Code: ERR_ARGS_FUNC, Field: args, Value: f.Tag}
	case m == nil:
		return nil, "", nil
	}
	fn = &Func{Field: f, Name: m[1], Rest: m[2]}
	if args != nil {
		fn.Args, err = a.args(args)
	}
	return fn, m[3], err
}

// relFunc analyzes the "rel" tag and the
// arguments, if the query selects from a function.
func (a *analyzer) relFunc(args *Field) (err error) {
	tag, _, _ := strings.Cut(a.q.Rel.Tag, ";")
	a.q.Func, a.q.Alias, err = a.newFunc(a.q.Rel, strings.TrimSpace(tag), args)
	switch {
	case err != nil:
		return err
	case a.q.Func != nil:
		a.q.Table = a.q.Func.Name
	case a.q.IsCall:
		return &Error{Code: ERR_CALL_FUNC, Field: a.q.Rel}
	}
	return nil
}

// args analyzes the Args field.
func (a *analyzer) args(args *Field) (out []*Arg, err error) {
	st := structOfFields(args.Type)
	if st == nil || st.NumFields() == 0 {
		return nil, &Error{Code: ERR_STRUCT_TYPE, Field: args}
	}
	for i := range st.NumFields() {
		arg := &Arg{Cond: &Cond{Field: a.field(args.Path, st, i, "sql")}}
		if err := arg.analyze(); err != nil {
			return nil, err
		}
		out = append(out, arg)
	}
	return out, nil
}

// analyze analyzes the argument's tag. It's either the name of the parameter,
// an expression, or both, separated by "=>". It can also be empty.
func (arg *Arg) analyze() (err error) {
	f := arg.Field
	if arg.Parts, err = splitValues(f); err != nil {
		return err
	}
	if m := rxArgName.FindStringSubmatch(f.Tag); m != nil {
		arg.Name = relationName(m[1])
	}

	switch dir := directive(f.Type); {
	case dir != "" && dir != "Column":
		return &Error{Code: ERR_FIELD_UNKNOWN, Field: f}
	case dir == "Column":
		return checkText(f)
	case f.Tag == "":
		arg.Parts = []string{"", ""}
	case rxName.MatchString(f.Tag):
		arg.Name = relationName(f.Tag)
		arg.Parts = []string{f.Tag + " => ", ""}
	case len(arg.Parts) == 1:
		return &Error{Code: ERR_ARG_VALUE, Field: f}
	}
	for range len(arg.Parts) - 1 {
		arg.Values = append(arg.Values, f)
	}
	return nil
}

// funcValue analyzes the "rel" tag of a field that's
// not a record, but the single value returned by the function.
func (a *analyzer) funcValue() error {
	_, opts, err := splitTag(a.q.Rel)
	if err != nil {
		return err
	}
	name := a.q.Alias
	if name == "" {
		name = rxLastName.FindString(a.q.Table)
	}
	f := *a.q.Rel
	f.Type = a.q.RowType
	if err := a.column(&f, name, "", opts, nil); err != nil {
		return err
	}
	for _, c := range a.q.Columns {
		switch {
		case c.IsCoalesced || c.Aggregate != "":
			// the function's name is also that of the value
		case a.q.IsCall:
			c.SQL = "*"
		default:
			c.SQL = name + ".*"
		}
	}
	return nil
}

// isCallType reports whether or not t is a declared query struct that's a call.
func isCallType(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && IsCall(n.Obj().Name())
}
