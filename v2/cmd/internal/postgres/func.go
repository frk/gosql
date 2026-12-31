package postgres

import (
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/query"
)

// signature has the parameters of a function, or a procedure.
type signature struct {
	IsProcedure bool
	// Indicates whether it's VOLATILE, i.e. whether it may write.
	IsVolatile bool
	// The names of the input parameters, empty for those without one.
	Inputs []string
	// The number of the inputs, at the end, that have a default.
	Defaults int
	// Indicates whether the last of the inputs is variadic.
	IsVariadic bool
	// The names of the output parameters, including those that are also
	// inputs. The Nulls are the arguments for those that aren't.
	Outputs, Nulls []string
}

// function adds the call of the function.
func (s *Stmt) function(f *query.Func) {
	s.add(f.Field, f.Name+"(")
	for i, arg := range f.Args {
		if i > 0 {
			s.SQL += ", "
		}
		if arg.IsVariadic {
			s.SQL += "VARIADIC "
		}
		s.cond(arg.Cond)
	}
	s.add(f.Field, ")"+f.Rest)
}

// call adds the text of a query that only calls a function, or a procedure.
func (s *Stmt) call(q *query.Query) {
	if q.Func.IsProcedure {
		s.SQL += "CALL "
		s.function(q.Func)
		return
	}
	s.SQL += "SELECT "
	s.columns(q.Columns)
	switch {
	case q.IsRecord:
		s.newLine("FROM ")
	case len(q.Columns) > 0:
		s.SQL += " FROM "
	default:
		s.SQL += "FROM "
	}
	s.function(q.Func)
}

// functions finds the functions used by the query in the
// database, and checks that their parameters match the arguments.
func (c *checker) functions(q *query.Query) error {
	for _, f := range q.Funcs() {
		sig, err := c.signature(f)
		switch {
		case err != nil:
			return err
		case sig == nil:
			continue // Postgres will report it
		}
		c.isVolatile = c.isVolatile || sig.IsVolatile

		var nulls []*query.Arg
		if q.IsCall && sig.IsProcedure {
			f.IsProcedure = true
			if err := procedureColumns(q, sig); err != nil {
				return err
			}
			for _, null := range sig.Nulls {
				cond := &query.Cond{Field: f.Field, Parts: []string{null}}
				nulls = append(nulls, &query.Arg{Cond: cond})
			}
		}
		variadic := sig.variadicArg(f)
		args := slices.DeleteFunc(f.Args, func(a *query.Arg) bool { return a == variadic })
		f.Args = append(args, nulls...)
		if variadic != nil { // it has to be the last one
			variadic.IsVariadic = true
			f.Args = append(f.Args, variadic)
		}
	}
	return nil
}

// signature returns the signature that matches the arguments of the
// function, or nil if it's not known.
func (c *checker) signature(f *query.Func) (*signature, error) {
	sigs, err := c.signatures(f.Name)
	if err != nil || len(sigs) == 0 {
		return nil, err
	}
	f.IsOverloaded = len(sigs) > 1
	if !f.IsOverloaded {
		return sigs[0], sigs[0].check(f)
	}

	sigs = slices.DeleteFunc(sigs, func(s *signature) bool { return s.check(f) != nil })
	if len(sigs) == 0 {
		return nil, nil
	}
	for _, s := range sigs[1:] {
		// it's not known which of them is chosen
		sigs[0].IsVolatile = sigs[0].IsVolatile || s.IsVolatile
		// Postgres chooses by the types, but the call of
		// a procedure needs also its output parameters.
		isSame := s.IsProcedure == sigs[0].IsProcedure &&
			(!s.IsProcedure || slices.Equal(s.Nulls, sigs[0].Nulls))
		if !isSame {
			return nil, &Error{Code: ERR_FUNC_AMBIGUOUS, Field: f.Field}
		}
	}
	return sigs[0], nil
}

// signatures returns the signatures of all
// the functions, and procedures, with the name.
func (c *checker) signatures(name string) (sigs []*signature, err error) {
	rows, err := c.conn.Query(c.ctx, `WITH name AS (SELECT parse_ident($1) AS parts)
		SELECT p.prokind = 'p', p.provolatile = 'v', p.pronargs, p.pronargdefaults, p.provariadic <> 0,
			coalesce(p.proargnames, '{}'), coalesce(p.proargmodes::text[], '{}'),
			ARRAY(SELECT quote_ident(a) FROM unnest(p.proargnames) a)
		FROM pg_proc p
		JOIN pg_namespace n ON n.oid = p.pronamespace
		JOIN name ON p.proname = name.parts[cardinality(name.parts)]
		WHERE CASE cardinality(name.parts)
			WHEN 1 THEN pg_function_is_visible(p.oid)
			ELSE n.nspname = name.parts[cardinality(name.parts) - 1]
		END
		ORDER BY p.oid`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		s := new(signature)
		var inputs int
		var names, modes, quoted []string
		err := rows.Scan(&s.IsProcedure, &s.IsVolatile, &inputs, &s.Defaults,
			&s.IsVariadic, &names, &modes, &quoted)
		if err != nil {
			return nil, err
		}
		s.addParams(inputs, names, modes, quoted)
		sigs = append(sigs, s)
	}
	return sigs, rows.Err()
}

// addParams adds the parameters. There are no names if none of
// the parameters has one, and no modes if all of them are inputs.
func (s *signature) addParams(inputs int, names, modes, quoted []string) {
	for i := range max(inputs, len(modes)) {
		mode, name, null := "i", "", "NULL"
		if len(modes) > 0 {
			mode = modes[i]
		}
		if len(names) > 0 && names[i] != "" {
			name = names[i]
			null = quoted[i] + " => NULL"
		}
		if mode == "i" || mode == "b" || mode == "v" {
			s.Inputs = append(s.Inputs, name)
		}
		if mode == "o" || mode == "b" {
			s.Outputs = append(s.Outputs, name)
		}
		if mode == "o" {
			s.Nulls = append(s.Nulls, null)
		}
	}
}

// check checks that the arguments match the input parameters.
func (s *signature) check(f *query.Func) error {
	hasNames := slices.ContainsFunc(s.Inputs, func(name string) bool { return name != "" })
	isPassed := make([]bool, len(s.Inputs))
	allNeeded := s.IsVariadic && s.variadicArg(f) != nil
	for i, arg := range f.Args {
		index := i
		if arg.Name != "" {
			index = slices.Index(s.Inputs, arg.Name)
			allNeeded = allNeeded || s.IsVariadic
		}
		switch {
		case arg.Name == "" && hasNames && len(f.Args) > 1:
			return &Error{Code: ERR_ARG_NAME, Field: arg.Field, Names: s.params(nil)}
		case index >= len(s.Inputs) && s.IsVariadic:
			continue // one of the values of the last parameter
		case index == -1 || index >= len(s.Inputs):
			return &Error{Code: ERR_ARG_UNKNOWN, Field: arg.Field, Names: s.params(nil)}
		}
		isPassed[index] = true
	}

	needed := len(s.Inputs) - s.Defaults
	if allNeeded {
		needed = len(s.Inputs)
	}
	if slices.Contains(isPassed[:needed], false) {
		for i := needed; i < len(isPassed); i++ {
			isPassed[i] = true // by default
		}
		return &Error{Code: ERR_ARG_MISSING, Field: f.Field, Names: s.params(isPassed)}
	}
	return nil
}

// variadicArg returns the argument that has all of
// the values of the variadic parameter, or nil if there's none.
func (s *signature) variadicArg(f *query.Func) *query.Arg {
	if !s.IsVariadic {
		return nil
	}
	last := len(s.Inputs) - 1
	for i, arg := range f.Args {
		switch {
		case arg.Name != "" && arg.Name == s.Inputs[last]:
			return arg
		case arg.Name == "" && i == last && i == len(f.Args)-1 && isArray(arg.Type):
			return arg
		}
	}
	return nil
}

// isArray reports whether or not pgx passes a value of the type as an array.
func isArray(t types.Type) bool {
	s, ok := t.Underlying().(*types.Slice)
	if !ok {
		return false
	}
	b, ok := s.Elem().Underlying().(*types.Basic)
	return !ok || b.Kind() != types.Byte
}

// params returns the list of the input parameters without those that are
// passed, for use in error messages. The ones without a name have their number.
func (s *signature) params(isPassed []bool) string {
	var names []string
	for i, name := range s.Inputs {
		switch {
		case isPassed != nil && isPassed[i]:
			continue
		case name == "":
			name = "$" + strconv.Itoa(i+1)
		}
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}

// procedureColumns matches the columns of the query with the output parameters.
// A procedure always returns all of them, in the order of the parameters.
func procedureColumns(q *query.Query, sig *signature) error {
	if len(q.Columns) == 0 {
		return nil
	}
	outputs := strings.Join(sig.Outputs, ", ")
	for _, col := range q.Columns {
		isKnown := !q.IsRecord || col.Ident != "" && slices.Contains(sig.Outputs, col.Source)
		if !isKnown || col.IsCoalesced {
			return &Error{Code: ERR_OUTPUT_UNKNOWN, Field: col.Field, Names: outputs}
		}
	}
	if !q.IsRecord {
		if len(sig.Outputs) != 1 {
			return &Error{Code: ERR_FUNC_COLUMNS, Field: q.Rel, Names: outputs}
		}
		return nil
	}

	columns := make([]*query.Column, len(sig.Outputs))
	for i, name := range sig.Outputs {
		columns[i] = &query.Column{Field: q.Rel, IsUnread: true}
		for _, col := range q.Columns {
			switch {
			case col.Source != name:
				continue
			case !columns[i].IsUnread:
				return &Error{Code: ERR_OUTPUT_UNKNOWN, Field: col.Field, Names: outputs}
			}
			columns[i] = col
		}
	}
	q.Columns = columns
	return nil
}

// isOverloadedArg reports whether or not the field is an
// argument of a function of which there are more with the same name.
func isOverloadedArg(q *query.Query, f *query.Field) bool {
	return slices.ContainsFunc(q.Funcs(), func(fn *query.Func) bool {
		return fn.IsOverloaded && slices.ContainsFunc(fn.Args, func(a *query.Arg) bool {
			return a.Field == f
		})
	})
}
