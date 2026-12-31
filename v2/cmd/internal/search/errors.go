package search

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"golang.org/x/tools/go/packages"
)

// ReadErrorMap finds the names in the literal
// that's returned by the method of the error map.
func (p *Package) ReadErrorMap(m *query.ErrorMap) error {
	r := &errorMapReader{m: m}
	var decl *ast.FuncDecl
	packages.Visit([]*packages.Package{p.pkg}, nil, func(pkg *packages.Package) {
		if pkg.Types != m.Method.Pkg() {
			return
		}
		r.pkg = pkg
		for _, syn := range pkg.Syntax {
			for _, d := range syn.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && pkg.TypesInfo.Defs[fd.Name] == m.Method {
					decl = fd
				}
			}
		}
	})
	if decl == nil || decl.Body == nil || len(decl.Body.List) != 1 {
		return r.error(m.Pos)
	}
	ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return r.error(r.position(decl.Body.List[0]))
	}

	elts, err := r.literal(ret.Results[0])
	if err != nil {
		return err
	}
	for _, elt := range elts {
		switch elt.Key.(*ast.Ident).Name {
		case "Constraints":
			m.Constraints, err = r.names(elt.Value)
		case "NotNull":
			m.NotNull, err = r.names(elt.Value)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// errorMapReader holds the state of ReadErrorMap.
type errorMapReader struct {
	m *query.ErrorMap
	// The package with the method, or nil if it wasn't found.
	pkg *packages.Package
}

// literal returns the elements of the composite literal, all of them have a key.
func (r *errorMapReader) literal(expr ast.Expr) (elts []*ast.KeyValueExpr, err error) {
	lit, ok := ast.Unparen(expr).(*ast.CompositeLit)
	if !ok {
		return nil, r.error(r.position(expr))
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return nil, r.error(r.position(elt))
		}
		elts = append(elts, kv)
	}
	return elts, nil
}

// names returns the keys of the map literal, they have to be constants.
func (r *errorMapReader) names(expr ast.Expr) (names []*query.Field, err error) {
	elts, err := r.literal(expr)
	if err != nil {
		return nil, err
	}
	for _, elt := range elts {
		value := r.pkg.TypesInfo.Types[elt.Key].Value
		if value == nil {
			return nil, r.error(r.position(elt.Key))
		}
		names = append(names, &query.Field{
			Path: r.m.Path,
			Type: r.m.Type,
			Tag:  constant.StringVal(value),
			Pos:  r.position(elt.Key),
		})
	}
	return names, nil
}

func (r *errorMapReader) position(n ast.Node) token.Position {
	return r.pkg.Fset.Position(n.Pos())
}

func (r *errorMapReader) error(pos token.Position) error {
	f := &query.Field{Path: r.m.Path, Type: r.m.Type, Pos: pos}
	return &query.Error{Code: query.ERR_ERRORS_LITERAL, Field: f}
}

// FindErrorConstructor returns the function
// that's used by the generated code to construct errors.
func FindErrorConstructor(dir, pkgPath, name string) (*types.Func, error) {
	fail := func(format string, args ...any) error {
		return fmt.Errorf("cannot use "+pkgPath+"."+name+" as the error constructor: "+format, args...)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: loadMode, Dir: dir}, pkgPath)
	switch {
	case err != nil:
		return nil, fail("%w", err)
	case len(pkgs) != 1:
		return nil, fail("found %d packages", len(pkgs))
	}
	for _, e := range pkgs[0].Errors {
		if e.Kind != packages.TypeError { // see [Search]
			return nil, fail("%w", e)
		}
	}

	fn, ok := pkgs[0].Types.Scope().Lookup(name).(*types.Func)
	if !ok {
		return nil, fail("there's no such function")
	}
	sig := fn.Signature()
	isValid := sig.TypeParams().Len() == 0 && !sig.Variadic() &&
		sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.TypeString(sig.Params().At(0).Type(), nil) == "*github.com/frk/gosql/v2.ErrorInfo" &&
		types.TypeString(sig.Results().At(0).Type(), nil) == "error"
	if !isValid {
		return nil, fail("its type is %s\n\tit must be func(*gosql.ErrorInfo) error", sig)
	}
	return fn, nil
}
