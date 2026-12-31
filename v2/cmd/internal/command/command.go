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

	"github.com/frk/gosql/v2/cmd/internal/errors"
	"github.com/frk/gosql/v2/cmd/internal/generator"
	"github.com/frk/gosql/v2/cmd/internal/postgres"
	"github.com/frk/gosql/v2/cmd/internal/query"
	"github.com/frk/gosql/v2/cmd/internal/search"

	"github.com/jackc/pgx/v5"
)

const usage = `usage: gosql [-db <url>] [-wd <dir>]

  -db  The connection string of the database that checks the queries. What it
       leaves out is taken from the PG* environment variables, e.g. PGHOST.
  -wd  The directory of the package to process. By default the current one.
`

// Run executes the command with the given
// arguments, which should not include the command's name.
//
// If help was requested then only the usage is printed.
func Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("gosql", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // the errors are returned
	db := fs.String("db", "", "")
	wd := fs.String("wd", ".", "")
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

	conn, err := pgx.Connect(ctx, *db)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	files, err := generate(ctx, conn, *wd)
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
func generate(ctx context.Context, conn *pgx.Conn, dir string) (out []outputFile, err error) {
	pkgs, err := search.Search(dir)
	if err != nil {
		return nil, err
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

			code, err := generator.Generate(pkg.Type, stmts[file], filters)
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
	return postgres.Check(ctx, conn, q)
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
