// Package command implements the gosql command. It ties together the other
// internal packages: it searches for the query structs, analyzes them,
// checks their SQL with a database, and generates the code for them.
package command

import (
	"context"
	"flag"
	"fmt"
	"go/types"
	"io"
	"os"
	"slices"

	"github.com/frk/gosql/v2/cmd/internal/config"
	"github.com/frk/gosql/v2/cmd/internal/errors"
	"github.com/frk/gosql/v2/cmd/internal/generator"
	"github.com/frk/gosql/v2/cmd/internal/postgres"
	"github.com/frk/gosql/v2/cmd/internal/query"
	"github.com/frk/gosql/v2/cmd/internal/search"

	"github.com/jackc/pgx/v5"
)

const usage = `usage: gosql [flags] [packages]

The packages are directories, files, or patterns like "./...". For a file only its
own code is generated. By default they're the packages from the config file, or
the one in the current directory.

  -db  The connection string of the database that checks the queries. What it
       leaves out is taken from the PG* environment variables, e.g. PGHOST.
  -c   The config file. By default it's the .gosql.yaml in the root directory of
       the git project, if there is one. The flags take precedence over it.

  -error.constructor
       The function that constructs the errors returned by the generated code,
       e.g. "github.com/me/mod/pkg.NewError". Its type has to be:
       func(info *gosql.ErrorInfo) error
`

// Run executes the command with the given
// arguments, which should not include the command's name.
//
// If help was requested then only the usage is printed.
func Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("gosql", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // the errors are returned
	db := fs.String("db", "", "")
	file := fs.String("c", "", "")
	var newError config.Ident
	fs.Var(&newError, "error.constructor", "")
	switch err := fs.Parse(args); {
	case err != nil && err != flag.ErrHelp:
		return fmt.Errorf("%w\nrun \"gosql -h\" for help", err)
	case err == flag.ErrHelp:
		_, err := io.WriteString(os.Stdout, usage)
		return err
	}

	cfg, err := config.Load(".", *file)
	if err != nil {
		return err
	}
	if *db != "" {
		cfg.Database = *db
	}
	if newError.Name != "" {
		cfg.ErrorHandling.Constructor = newError
	}
	if fs.NArg() > 0 {
		cfg.Packages, cfg.Dir = fs.Args(), "."
	}

	conn, err := pgx.Connect(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	files, err := generate(ctx, conn, &cfg)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := os.WriteFile(f.path, f.code, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// outputFile is a generated file that is yet to be written.
type outputFile struct {
	path string
	code []byte
}

// generate returns the output files for all of the files that contain query
// structs. Nothing is written until all of them were generated, so that an
// error doesn't leave behind the output of only some of the files. The errors
// in the queries are collected and returned together.
func generate(ctx context.Context, conn *pgx.Conn, cfg *config.Config) (out []outputFile, err error) {
	pkgs, err := search.Search(cfg.Dir, cfg.Packages)
	if err != nil {
		return nil, err
	}
	ext, err := search.FindExternals(cfg)
	if err != nil {
		return nil, err
	}

	var errs errors.List
	g := &packageGenerator{
		ctx:  ctx,
		conn: &postgres.Conn{Conn: conn, ForSQL: cfg.Driver == config.SQL},
		cfg:  cfg,
		ext:  ext,
		errs: &errs,
	}
	for _, pkg := range pkgs {
		files, err := g.generate(pkg)
		if err != nil {
			return nil, err
		}
		out = append(out, files...)
	}
	if err := errs.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// packageGenerator generates the code for packages.
type packageGenerator struct {
	ctx  context.Context
	conn *postgres.Conn
	cfg  *config.Config
	ext  *search.Externals
	// The errors in the queries of all of the packages.
	errs *errors.List
}

// options returns the options for analyzing a query, or a filter.
func (g *packageGenerator) options() *query.Options {
	return &query.Options{
		QuoteNames:   g.cfg.QuoteNames,
		KeyTag:       g.cfg.Filter.KeyTag,
		KeySeparator: g.cfg.Filter.KeySeparator,
		KeyBaseOnly:  g.cfg.Filter.KeyBaseOnly,
	}
}

// generate returns the output files of the package. If there
// are errors in the queries then the files are not complete.
func (g *packageGenerator) generate(pkg *search.Package) (out []outputFile, err error) {
	// a filter can be used by the queries of the other files
	needsAll := slices.ContainsFunc(pkg.Files, func(f *search.File) bool {
		return f.IsSelected && len(f.Filters) > 0
	})
	var all []*postgres.Stmt
	queries := make(map[*search.File][]*generator.Query)
	for _, file := range pkg.Files {
		if !file.IsSelected && !needsAll {
			continue
		}
		for _, named := range file.Queries {
			q, err := g.check(pkg, named)
			switch {
			case err != nil && file.IsSelected:
				g.errs.Add(err)
			case err == nil:
				all = append(all, q.Stmt)
				queries[file] = append(queries[file], q)
			}
		}
	}
	for _, file := range pkg.Files {
		if !file.IsSelected {
			continue
		}
		var filters []*generator.Filter
		for _, named := range file.Filters {
			f, err := g.checkFilter(pkg, named, all)
			if err != nil {
				g.errs.Add(err)
				continue
			}
			filters = append(filters, f)
		}
		if len(*g.errs) > 0 {
			continue // check also the rest of the files
		}

		code, err := generator.Generate(pkg.Type, queries[file], filters, g.ext, g.conn.ForSQL)
		if err != nil {
			return nil, fmt.Errorf("generating code for %s: %w", file.Path, err)
		}
		out = append(out, outputFile{g.cfg.OutputPath(file.Path), code})
	}
	return out, nil
}

// check analyzes the query struct and has its statement checked.
func (g *packageGenerator) check(pkg *search.Package, named *types.Named) (*generator.Query, error) {
	q, err := query.Analyze(pkg.Fset, named, g.options())
	if err != nil {
		return nil, err
	}
	stmt, err := postgres.Check(g.ctx, g.conn, q)
	if err != nil {
		return nil, err
	}
	if q.ErrorMap != nil {
		if err := pkg.ReadErrorMap(q.ErrorMap); err != nil {
			return nil, err
		}
		if err := postgres.CheckErrorMap(g.ctx, g.conn, q.ErrorMap); err != nil {
			return nil, err
		}
	}
	methods, err := g.methods(pkg, named, stmt)
	return &generator.Query{Stmt: stmt, Methods: methods}, err
}

// methods returns the methods from the config that
// say whether the query writes, except for the hand-written ones.
func (g *packageGenerator) methods(pkg *search.Package, named *types.Named, stmt *postgres.Stmt) (list []generator.Method, err error) {
	names := g.cfg.Methods
	if names.IsWrite == "" && names.IsRead == "" {
		return nil, nil
	}
	isWrite, err := postgres.IsWrite(g.ctx, g.conn, stmt)
	if err != nil {
		return nil, err
	}
	for _, m := range []generator.Method{
		{Name: names.IsWrite, Value: isWrite},
		{Name: names.IsRead, Value: !isWrite},
	} {
		if m.Name != "" && !pkg.HasMethod(named, m.Name) {
			list = append(list, m)
		}
	}
	return list, nil
}

// checkFilter analyzes the filter struct and has its columns
// checked, if possible with one of the statements that use it.
func (g *packageGenerator) checkFilter(pkg *search.Package, named *types.Named, stmts []*postgres.Stmt) (*generator.Filter, error) {
	f, err := query.AnalyzeFilter(pkg.Fset, named, g.options())
	if err != nil {
		return nil, err
	}
	columns, err := postgres.CheckFilter(g.ctx, g.conn, f, postgres.FindUser(stmts, f))
	if err != nil {
		return nil, err
	}
	return &generator.Filter{Filter: f, Columns: columns}, nil
}
