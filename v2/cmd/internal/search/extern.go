package search

import (
	"fmt"
	"go/types"
	"slices"

	"github.com/frk/gosql/v2/cmd/internal/config"

	"golang.org/x/tools/go/packages"
)

// Externals are the functions and types from the
// config that are used by the generated code.
type Externals struct {
	// The function that constructs the errors, or nil.
	NewError *types.Func
	// The type of the connection, or nil if it's the one of the driver's package.
	Conn *types.TypeName
	// The functions that parse the values of filters, by
	// their types as returned by [types.TypeString].
	Parsers map[string]*types.Func
}

// driverPaths are the packages for the drivers.
var driverPaths = map[string]string{
	config.PGX: "github.com/frk/gosql/v2/pgxdb",
	config.SQL: "github.com/frk/gosql/v2/sqldb",
}

// FindExternals finds the functions and types from the config. The
// packages are loaded only once, so their types can be compared.
func FindExternals(cfg *config.Config) (*Externals, error) {
	var paths []string
	add := func(id config.Ident) {
		if id.Name != "" && !slices.Contains(paths, id.PkgPath) {
			paths = append(paths, id.PkgPath)
		}
	}
	add(cfg.ErrorHandling.Constructor)
	add(cfg.ConnType)
	if cfg.ConnType.Name != "" {
		add(config.Ident{PkgPath: driverPaths[cfg.Driver], Name: "Conn"})
	}
	for _, id := range cfg.Filter.Parsers {
		add(id)
	}
	ext := &Externals{Parsers: make(map[string]*types.Func)}
	if len(paths) == 0 {
		return ext, nil
	}

	pkgs, err := packages.Load(&packages.Config{Mode: loadMode, Dir: cfg.Dir}, paths...)
	if err != nil {
		return nil, err
	}
	l := loader(pkgs)
	if id := cfg.ErrorHandling.Constructor; id.Name != "" {
		if ext.NewError, err = l.errorConstructor(id); err != nil {
			return nil, err
		}
	}
	if id := cfg.ConnType; id.Name != "" {
		if ext.Conn, err = l.connType(id, driverPaths[cfg.Driver]); err != nil {
			return nil, err
		}
	}
	for _, id := range cfg.Filter.Parsers {
		fn, err := l.parser(id)
		if err != nil {
			return nil, err
		}
		typ := types.TypeString(fn.Signature().Results().At(0).Type(), nil)
		if ext.Parsers[typ] != nil {
			return nil, failure(id, "a filter parser")("there's already one for %s", typ)
		}
		ext.Parsers[typ] = fn
	}
	return ext, nil
}

// loader finds objects in the loaded packages.
type loader []*packages.Package

// failure returns a function that constructs the
// errors for id, which can't be used for the purpose.
func failure(id config.Ident, purpose string) func(format string, args ...any) error {
	return func(format string, args ...any) error {
		return fmt.Errorf("cannot use "+id.String()+" as "+purpose+": "+format, args...)
	}
}

// find returns the object, or nil if its package doesn't have it.
func (l loader) find(id config.Ident) (types.Object, error) {
	i := slices.IndexFunc(l, func(p *packages.Package) bool { return p.PkgPath == id.PkgPath })
	if i == -1 {
		return nil, fmt.Errorf("there's no such package")
	}
	for _, e := range l[i].Errors {
		if e.Kind != packages.TypeError { // see [Search]
			return nil, e
		}
	}
	obj := l[i].Types.Scope().Lookup(id.Name)
	if obj != nil && !obj.Exported() {
		return nil, fmt.Errorf("it's not exported")
	}
	return obj, nil
}

// function returns the function, which can't be generic or variadic.
func (l loader) function(id config.Ident, purpose string) (*types.Func, error) {
	fail := failure(id, purpose)
	obj, err := l.find(id)
	if err != nil {
		return nil, fail("%w", err)
	}
	fn, ok := obj.(*types.Func)
	switch {
	case !ok:
		return nil, fail("there's no such function")
	case fn.Signature().TypeParams().Len() > 0 || fn.Signature().Variadic():
		return nil, fail("it can't be generic or variadic")
	}
	return fn, nil
}

func (l loader) errorConstructor(id config.Ident) (*types.Func, error) {
	const purpose = "the error constructor"
	fn, err := l.function(id, purpose)
	if err != nil {
		return nil, err
	}
	sig := fn.Signature()
	isValid := sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.TypeString(sig.Params().At(0).Type(), nil) == "*github.com/frk/gosql/v2.ErrorInfo" &&
		types.TypeString(sig.Results().At(0).Type(), nil) == "error"
	if !isValid {
		return nil, failure(id, purpose)("its type is %s\n\tit must be func(*gosql.ErrorInfo) error", sig)
	}
	return fn, nil
}

func (l loader) parser(id config.Ident) (*types.Func, error) {
	const purpose = "a filter parser"
	fn, err := l.function(id, purpose)
	if err != nil {
		return nil, err
	}
	sig := fn.Signature()
	isValid := sig.Params().Len() == 1 && sig.Results().Len() == 2 &&
		types.TypeString(sig.Results().At(1).Type(), nil) == "error"
	if !isValid {
		return nil, failure(id, purpose)("its type is %s\n\tit must be func(S) (T, error)", sig)
	}
	return fn, nil
}

func (l loader) connType(id config.Ident, driverPath string) (*types.TypeName, error) {
	fail := failure(id, "the type of the connection")
	obj, err := l.find(id)
	if err != nil {
		return nil, fail("%w", err)
	}
	tn, ok := obj.(*types.TypeName)
	if !ok {
		return nil, fail("there's no such type")
	}
	conn, err := l.find(config.Ident{PkgPath: driverPath, Name: "Conn"})
	if err != nil {
		return nil, fail("%s: %w", driverPath, err)
	}
	if !types.Implements(tn.Type(), conn.Type().Underlying().(*types.Interface)) {
		return nil, fail("it doesn't have the methods of %s.Conn", conn.Pkg().Name())
	}
	return tn, nil
}
