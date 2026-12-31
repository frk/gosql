// Package search loads Go packages and finds
// in them the query structs for which to generate code.
package search

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/packages"
)

const loadMode = packages.NeedName |
	packages.NeedFiles |
	packages.NeedImports |
	packages.NeedDeps |
	packages.NeedTypes |
	packages.NeedSyntax |
	packages.NeedTypesInfo

// rxQuery matches the names of query structs.
var rxQuery = regexp.MustCompile(`^(?i:select|insert|update|delete)`)

// Package is a Go package that contains one or more query structs.
type Package struct {
	// The file set with which the package's files are associated.
	Fset *token.FileSet
	// The type information of the package.
	Type *types.Package
	// The files with matches. Files without a match are not included.
	Files []*File
}

// File is a Go file that contains one or more query structs.
type File struct {
	// The absolute path of the file.
	Path string
	// The matched types, in the order in which they are declared.
	Matches []*types.Named
}

// Search looks for query structs, i.e. struct types whose name starts with the
// kind of the query, in the package located in dir. Types that have the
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

		p := &Package{Fset: pkg.Fset, Type: pkg.Types}
		for _, syn := range pkg.Syntax {
			f := &File{Path: pkg.Fset.Position(syn.Package).Filename}
			for _, dec := range syn.Decls {
				if gd, ok := dec.(*ast.GenDecl); ok && gd.Tok == token.TYPE {
					f.Matches = append(f.Matches, matches(gd, pkg.TypesInfo)...)
				}
			}
			if len(f.Matches) > 0 {
				p.Files = append(p.Files, f)
			}
		}
		if len(p.Files) > 0 {
			out = append(out, p)
		}
	}
	return out, nil
}

// matches returns the query structs declared by gd.
func matches(gd *ast.GenDecl, info *types.Info) (out []*types.Named) {
	for _, spec := range gd.Specs {
		ts := spec.(*ast.TypeSpec)
		_, isStruct := ts.Type.(*ast.StructType)
		if !isStruct || !rxQuery.MatchString(ts.Name.Name) ||
			hasIgnoreDirective(gd.Doc) || hasIgnoreDirective(ts.Doc) {
			continue
		}
		obj := info.Defs[ts.Name]
		if obj == nil {
			continue // declared more than once
		}
		if named, ok := obj.Type().(*types.Named); ok {
			out = append(out, named)
		}
	}
	return out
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
