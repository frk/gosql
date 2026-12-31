package generator

import (
	"strconv"

	"github.com/frk/gosql/v2/cmd/internal/postgres"
	"github.com/frk/gosql/v2/cmd/internal/query"
)

// errorHandling generates the code that
// handles the error with which the method returns.
func (g *generator) errorHandling(s *postgres.Stmt) {
	pgxdb := func(name string) string {
		return g.qualify("github.com/frk/gosql/v2/pgxdb", "pgxdb", name)
	}
	name := strconv.Quote(s.Query.Name)
	if s.Query.ErrorMap == nil && g.newError == nil {
		g.L("defer ${0:C}(&err, ${1:C})", pgxdb("WrapError"), name)
		g.L("")
		return
	}

	errs, newError := "nil", "nil"
	if m := s.Query.ErrorMap; m != nil {
		errs = "q." + m.Path + ".Errors"
	}
	if fn := g.newError; fn != nil {
		newError = fn.Name()
		if fn.Pkg().Path() != g.pkg.Path() {
			newError = g.qualify(fn.Pkg().Path(), fn.Pkg().Name(), fn.Name())
		}
	}
	g.L("info := &${0:C}{", g.qualify("github.com/frk/gosql/v2", "gosql", "ErrorInfo"))
	g.L("Query: q,")
	g.L("Name: ${0:C},", name)
	g.L("Kind: ${0:C},", strconv.Quote(kindName(s.Query)))
	g.L("Table: ${0:C},", strconv.Quote(s.Query.Table))
	g.L("}")
	g.L("c = ${0:C}(c, info)", pgxdb("Record"))
	g.L("defer ${0:C}(&err, info, ${1:C}, ${2:C})", pgxdb("HandleError"), errs, newError)
	g.L("")
}

// kindName returns the keyword of the query's statement.
func kindName(q *query.Query) string {
	switch {
	case q.Func != nil && q.Func.IsProcedure:
		return "CALL"
	case q.Kind == query.INSERT:
		return "INSERT"
	case q.Kind == query.UPDATE:
		return "UPDATE"
	case q.Kind == query.DELETE:
		return "DELETE"
	case q.Kind == query.MERGE:
		return "MERGE"
	case q.Kind == query.RAW:
		return "RAW"
	}
	return "SELECT"
}
