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
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/config"
	"github.com/frk/gosql/v2/cmd/internal/errors"
	"github.com/frk/gosql/v2/cmd/internal/generator"
	"github.com/frk/gosql/v2/cmd/internal/postgres"
	"github.com/frk/gosql/v2/cmd/internal/query"
	"github.com/frk/gosql/v2/cmd/internal/search"

	"github.com/jackc/pgx/v5"
)

const usage = `usage: gosql [-db <url>] [-wd <dir>] [-c <file>] [-error.constructor <func>]

  -db  The connection string of the database that checks the queries. What it
       leaves out is taken from the PG* environment variables, e.g. PGHOST.
  -wd  The directory of the package to process. By default the current one.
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
	var cfg config.Config
	fs.StringVar(&cfg.WorkDir, "wd", ".", "")
	fs.Var(&cfg.ErrorHandling.Constructor, "error.constructor", "")
	switch err := fs.Parse(args); {
	case err != nil && err != flag.ErrHelp:
		return fmt.Errorf("%w\nrun \"gosql -h\" for help", err)
	case err == flag.ErrHelp:
		_, err := io.WriteString(os.Stdout, usage)
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument: %q", fs.Arg(0))
	}

	if err := cfg.Load(*file); err != nil {
		return err
	}

	conn, err := pgx.Connect(ctx, *db)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	files, err := generate(ctx, conn, cfg)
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
func generate(ctx context.Context, conn *pgx.Conn, cfg config.Config) (out []outputFile, err error) {
	pkgs, err := search.Search(cfg.WorkDir)
	if err != nil {
		return nil, err
	}
	var newError *types.Func
	if fn := cfg.ErrorHandling.Constructor; fn.Name != "" {
		newError, err = search.FindErrorConstructor(cfg.WorkDir, fn.PkgPath, fn.Name)
		if err != nil {
			return nil, err
		}
	}

	var errs errors.List
	for _, pkg := range pkgs {
		var all []*postgres.Stmt
		stmts := make(map[*search.File][]*postgres.Stmt)
		for _, file := range pkg.Files {
			for _, named := range file.Queries {
				stmt, err := check(ctx, conn, pkg, named)
				if err != nil {
					errs.Add(err)
					continue
				}
				all = append(all, stmt)
				stmts[file] = append(stmts[file], stmt)
			}
		}
		for _, file := range pkg.Files {
			var filters []*generator.Filter
			for _, named := range file.Filters {
				f, err := checkFilter(ctx, conn, pkg, named, all)
				if err != nil {
					errs.Add(err)
					continue
				}
				filters = append(filters, f)
			}
			if len(errs) > 0 {
				continue // check also the rest of the files
			}

			code, err := generator.Generate(pkg.Type, stmts[file], filters, newError)
			if err != nil {
				return nil, fmt.Errorf("generating code for %s: %w", file.Path, err)
			}
			out = append(out, outputFile{outputPath(file.Path), code})
		}
	}
	if err := errs.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// check analyzes the query struct and has its statement checked.
func check(ctx context.Context, conn *pgx.Conn, pkg *search.Package, named *types.Named) (*postgres.Stmt, error) {
	q, err := query.Analyze(pkg.Fset, named)
	if err != nil {
		return nil, err
	}
	stmt, err := postgres.Check(ctx, conn, q)
	if err != nil || q.ErrorMap == nil {
		return stmt, err
	}
	if err := pkg.ReadErrorMap(q.ErrorMap); err != nil {
		return nil, err
	}
	return stmt, postgres.CheckErrorMap(ctx, conn, q.ErrorMap)
}

// checkFilter analyzes the filter struct and has its columns
// checked, if possible with one of the statements that use it.
func checkFilter(ctx context.Context, conn *pgx.Conn, pkg *search.Package, named *types.Named, stmts []*postgres.Stmt) (*generator.Filter, error) {
	f, err := query.AnalyzeFilter(pkg.Fset, named)
	if err != nil {
		return nil, err
	}
	columns, err := postgres.CheckFilter(ctx, conn, f, postgres.FindUser(stmts, f))
	if err != nil {
		return nil, err
	}
	return &generator.Filter{Filter: f, Columns: columns}, nil
}

// outputPath returns the path of the output file for the given source file.
func outputPath(sourcePath string) string {
	return strings.TrimSuffix(sourcePath, ".go") + ".sql.go"
}
