// Package search loads Go packages and finds
// in them the query structs for which to generate code.
package search

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/query"

	"golang.org/x/tools/go/packages"
)

const loadMode = packages.NeedName |
	packages.NeedFiles |
	packages.NeedImports |
	packages.NeedDeps |
	packages.NeedTypes |
	packages.NeedSyntax |
	packages.NeedTypesInfo

// rxQuery matches the names of query structs, except for calls.
var rxQuery = regexp.MustCompile(`^(?i:select|insert|update|delete|filter)|^(?:[Mm]erge|[Rr]aw)(?:[A-Z0-9_]|$)`)

// Package is a Go package that contains one or more query structs.
type Package struct {
	// The file set with which the package's files are associated.
	Fset *token.FileSet
	// The type information of the package.
	Type *types.Package
	// The files with matches. Files without a match are not included.
	Files []*File

	pkg *packages.Package
}

// File is a Go file that contains one or more query structs.
type File struct {
	// The absolute path of the file.
	Path string
	// The query structs, and the filters,
	// in the order in which they are declared.
	Queries, Filters []*types.Named
}

// Search looks for query structs, i.e. struct types whose name starts with the
// kind of the query, and for filters, in the package located in dir. Types that have the
// "gosql:ignore" directive in their doc comment are skipped.
//
// If the package can't be listed or parsed, e.g. because of a syntax error, an
// error is returned. Type errors are ignored, since the package may be using
// code that is yet to be generated.
func Search(dir string) (out []*Package, err error) {
	cfg := &packages.Config{Mode: loadMode, Dir: dir, Fset: token.NewFileSet()}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, err
	}

	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			if e.Kind != packages.TypeError {
				return nil, e
			}
		}

		p := &Package{Fset: pkg.Fset, Type: pkg.Types, pkg: pkg}
		for _, syn := range pkg.Syntax {
			f := &File{Path: pkg.Fset.Position(syn.Package).Filename}
			for _, dec := range syn.Decls {
				if gd, ok := dec.(*ast.GenDecl); ok && gd.Tok == token.TYPE {
					f.addMatches(gd, pkg.TypesInfo)
				}
			}
			if len(f.Queries) > 0 || len(f.Filters) > 0 {
				p.Files = append(p.Files, f)
			}
		}
		if len(p.Files) > 0 {
			out = append(out, p)
		}
	}
	return out, nil
}

// addMatches adds the query structs, and the filters, declared by gd.
func (f *File) addMatches(gd *ast.GenDecl, info *types.Info) {
	for _, spec := range gd.Specs {
		ts := spec.(*ast.TypeSpec)
		_, isStruct := ts.Type.(*ast.StructType)
		isQuery := rxQuery.MatchString(ts.Name.Name) || query.IsCall(ts.Name.Name)
		if !isStruct || !isQuery ||
			hasIgnoreDirective(gd.Doc) || hasIgnoreDirective(ts.Doc) {
			continue
		}
		obj := info.Defs[ts.Name]
		if obj == nil {
			continue // declared more than once
		}
		named, ok := obj.Type().(*types.Named)
		isFilter := strings.HasPrefix(strings.ToLower(ts.Name.Name), "filter")
		switch {
		case !ok:
			continue
		case query.IsRaw(ts.Name.Name) && !query.HasRaw(named):
			continue // the name alone is too common
		case !isFilter:
			f.Queries = append(f.Queries, named)
		case query.IsFilter(named): // the name alone is too common
			f.Filters = append(f.Filters, named)
		}
	}
}

func hasIgnoreDirective(doc *ast.CommentGroup) bool {
	if doc != nil {
		for _, com := range doc.List {
			if strings.Contains(com.Text, "gosql:ignore") {
				return true
			}
		}
	}
	return false
}
