package generator

import (
	"strconv"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/postgres"
	"github.com/frk/gosql/v2/cmd/internal/query"
)

// needsInfo reports whether or not more than the
// name of the query is needed for handling its errors.
func (g *generator) needsInfo(s *postgres.Stmt) bool {
	return s.Query.ErrorMap != nil || g.ext.NewError != nil
}

// connParam returns the name of the connection's parameter. It's "c", unless
// that's needed for the one that records the statements, and the types differ.
func (g *generator) connParam(s *postgres.Stmt) string {
	if g.ext.Conn != nil && g.needsInfo(s) {
		return "conn"
	}
	return "c"
}

// errorHandling generates the code that
// handles the error with which the method returns.
func (g *generator) errorHandling(s *postgres.Stmt) {
	pgxdb := func(name string) string {
		return g.qualify("github.com/frk/gosql/v2/pgxdb", "pgxdb", name)
	}
	name := strconv.Quote(s.Query.Name)
	if !g.needsInfo(s) {
		g.L("defer ${0:C}(&err, ${1:C})", pgxdb("WrapError"), name)
		g.L("")
		return
	}

	errs, newError := "nil", "nil"
	if m := s.Query.ErrorMap; m != nil {
		errs = "q." + m.Path + ".Errors"
	}
	if fn := g.ext.NewError; fn != nil {
		newError = fn.Name()
		if fn.Pkg().Path() != g.pkg.Path() {
			newError = g.qualify(fn.Pkg().Path(), fn.Pkg().Name(), fn.Name())
		}
	}
	g.L("info := &${0:C}{", g.qualify("github.com/frk/gosql/v2", "gosql", "ErrorInfo"))
	g.L("Query: q,")
	g.L("Name: ${0:C},", name)
	g.L("Kind: ${0:C},", strconv.Quote(kindName(s.Query)))
	g.L("Table: ${0:C},", strconv.Quote(strings.ReplaceAll(s.Query.Table, `"`, "")))
	g.L("}")
	assign, conn := "=", g.connParam(s)
	if conn != "c" {
		assign = ":="
	}
	g.L("c "+assign+" ${0:C}("+conn+", info)", pgxdb("Record"))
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
