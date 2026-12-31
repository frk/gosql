package generator

import (
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/frk/sg/golang"
)

// importSpec represents a package imported by the generated file.
type importSpec struct {
	// The package's import path.
	path string
	// The name by which the package is referred to.
	name string
	// Indicates that name is not the package's own name.
	isRenamed bool
}

// localVars are the names of the variables that are declared by the
// generated methods, and that would hide a package of the same name.
var localVars = []string{"q", "c", "v", "ctx", "err", "query", "row", "rows", "dest", "args", "i", "start", "end", "rowsSQL", "values", "middle", "where", "orderBy", "pageArgs", "total", "n", "tag", "info", "limit", "offset", "conn", "nulls"}

// qualifier returns the name with which the generated code can
// refer to pkg, to be used with [types.TypeString].
func (g *generator) qualifier(pkg *types.Package) string {
	if pkg == g.pkg {
		return ""
	}
	return g.importName(pkg.Path(), pkg.Name())
}

// qualify returns the identifier with which the generated code can refer to
// the object of the given name that is declared in the given package.
func (g *generator) qualify(path, pkgName, name string) string {
	return g.importName(path, pkgName) + "." + name
}

// importName imports the package, if needed,
// and returns the name by which it's referred to.
func (g *generator) importName(path, name string) string {
	byPath := func(s importSpec) bool { return s.path == path }
	if i := slices.IndexFunc(g.imports, byPath); i > -1 {
		return g.imports[i].name
	}

	// if the name is already taken add a number to it
	spec := importSpec{path: path, name: name}
	isTaken := func() bool {
		byName := func(s importSpec) bool { return s.name == spec.name }
		return slices.Contains(localVars, spec.name) ||
			slices.ContainsFunc(g.imports, byName)
	}
	for i := 1; isTaken(); i++ {
		spec.name = name + strconv.Itoa(i)
		spec.isRenamed = true
	}
	g.imports = append(g.imports, spec)
	return spec.name
}

// importDecl generates the import declaration. The imports are split into
// groups: the standard library, and the rest.
func (g *generator) importDecl(f *golang.Source) {
	var groups [2][]importSpec
	for _, s := range g.imports {
		root, _, _ := strings.Cut(s.path, "/")
		if strings.Contains(root, ".") {
			groups[1] = append(groups[1], s)
		} else {
			groups[0] = append(groups[0], s)
		}
	}

	f.L("import (")
	for _, group := range groups {
		for _, s := range group {
			if s.isRenamed { // the name can't be a parameter
				f.L(s.name+` "$0"`, s.path)
			} else {
				f.L(`"$0"`, s.path)
			}
		}
		f.L("")
	}
	f.L(")")
	f.L("")
}
