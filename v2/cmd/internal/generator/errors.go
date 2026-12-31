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

// errorHandler generates the variable that handles
// the errors, if more than the name of the query is needed.
func (g *generator) errorHandler(s *postgres.Stmt) {
	if !g.needsInfo(s) {
		return
	}
	g.L("info := &${0:C}{", g.qualify("github.com/frk/gosql/v2", "gosql", "ErrorInfo"))
	g.L("Query: q,")
	g.L("Name: ${0:C},", strconv.Quote(s.Query.Name))
	g.L("Kind: ${0:C},", strconv.Quote(kindName(s.Query)))
	g.L("Table: ${0:C},", strconv.Quote(strings.ReplaceAll(s.Query.Table, `"`, "")))
	g.L("}")
	assign, conn := "=", g.connParam(s)
	if conn != "c" {
		assign = ":="
	}
	g.L("c "+assign+" ${0:C}("+conn+", info)", g.db("Record"))
	g.L("h := ${0:C}{", g.db("ErrorHandler"))
	g.L("Info: info,")
	if m := s.Query.ErrorMap; m != nil {
		g.L("Errors: ${0:C},", "q."+m.Path+".Errors")
	}
	if fn := g.ext.NewError; fn != nil {
		name := fn.Name()
		if fn.Pkg().Path() != g.pkg.Path() {
			name = g.qualify(fn.Pkg().Path(), fn.Pkg().Name(), name)
		}
		g.L("New: ${0:C},", name)
	}
	g.L("}")
	g.L("")
}

// returnErr generates the statement that returns the error of the query.
func (g *generator) returnErr(s *postgres.Stmt, err string) {
	if g.needsInfo(s) {
		g.L("return h.Handle(${0:C})", err)
		return
	}
	g.L("return ${0:C}(${1:C}, $2)", g.db("WrapError"), err, s.Query.Name)
}

// checkErr generates the code that returns the error in err, if there is one.
func (g *generator) checkErr(s *postgres.Stmt) {
	g.L("if err != nil {")
	g.returnErr(s, "err")
	g.L("}")
}

// checkCall generates the call of fn, and the code that returns its error. The
// error is the last one of the results. If the call doesn't fit on a line, then
// it's assigned to err, which can already be declared in the same scope.
func (g *generator) checkCall(s *postgres.Stmt, results, fn string, args []string, isDeclared bool) {
	if isShort(args) {
		list, args := argList(args)
		g.L("if "+results+" := "+fn+list+"; err != nil {", args)
		g.returnErr(s, "err")
		g.L("}")
		return
	}
	assign := " := "
	if isDeclared {
		assign = " = "
	}
	g.call(results+assign+fn, args)
	g.checkErr(s)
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
