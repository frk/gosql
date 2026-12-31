// Package config loads the tool's configuration.
package config

import (
	"errors"
	"fmt"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the configuration of the tool. All of it is optional.
type Config struct {
	// The connection string of the database that checks the queries. What it
	// leaves out is taken from the PG* environment variables.
	Database string `yaml:"database"`
	// The driver for which the code is generated: "pgx", or "database/sql". The
	// latter works with github.com/lib/pq, and with github.com/jackc/pgx/v5/stdlib.
	//
	// If not provided, it's "pgx".
	Driver string `yaml:"driver"`
	// The packages to process: directories, files, or patterns like "./app/...".
	// They're relative to the directory with the config file.
	//
	// If not provided, it's the package in the current directory.
	Packages []string `yaml:"packages"`
	// The directory to which Packages are relative.
	Dir string `yaml:"-"`
	// The names of the generated files. The "%" stands for the name of the
	// source file without ".go". If there's none, then that name comes first.
	//
	// If not provided, it's "%.sql.go".
	OutputFileName string `yaml:"output_file_name"`
	// If true, the names in tags are quoted, i.e. they're case-sensitive and can
	// be reserved words. That doesn't apply to names inside of expressions.
	QuoteNames bool `yaml:"quote_names"`
	// The type of the connection that's passed to the generated Exec methods.
	// It MUST have the methods of Conn from the driver's package.
	//
	// If not provided, it's "github.com/frk/gosql/v2/pgxdb.Conn", or
	// "github.com/frk/gosql/v2/sqldb.Conn" for database/sql.
	ConnType Ident `yaml:"conn_type"`
	// The other methods to be generated for each of the queries.
	Methods Methods `yaml:"methods"`
	// Configures the filters.
	Filter Filter `yaml:"filter"`
	// Configures the errors returned by the generated code.
	ErrorHandling ErrorHandling `yaml:"error_handling"`
}

// Methods has the names of the methods that say whether a query
// writes. They're not generated if the names are empty.
type Methods struct {
	// The name of the method that returns true if the query writes, or if
	// it locks rows, i.e. if it can't be executed by a standby.
	IsWrite string `yaml:"is_write"`
	// The name of the method that returns the opposite.
	IsRead string `yaml:"is_read"`
}

// Filter configures the filters.
type Filter struct {
	// The tag with the name by which end-users know a field. A field without
	// it has the name of the field. If it's empty, then all of them have it.
	//
	// If not provided, it's "json".
	KeyTag string `yaml:"key_tag"`
	// Joins the names of nested fields. It's ".", "_", or empty.
	//
	// If not provided, it's ".".
	KeySeparator string `yaml:"key_separator"`
	// If true, only the last of the names is used, not those of
	// the structs that contain the field.
	KeyBaseOnly bool `yaml:"key_base_only"`
	// The functions that parse the end-user's values. A function is used for
	// all of the fields that have the type of its result. Its signature MUST be
	// the following, the value has to be a JSON value that fits S:
	//
	//     func(value S) (T, error)
	//
	// Types without a function are parsed as JSON.
	Parsers []Ident `yaml:"parsers"`
}

// ErrorHandling configures the errors returned by the generated code.
type ErrorHandling struct {
	// The function to which the generated code passes everything that's known
	// about an error, and that returns the error to be returned by the query.
	//
	// The function's signature MUST be the following:
	//
	//     func(info *gosql.ErrorInfo) error
	//
	Constructor Ident `yaml:"constructor"`
}

// The values of Config.Driver.
const (
	PGX = "pgx"
	SQL = "database/sql"
)

// Default returns the config that's used if there's no file.
func Default() Config {
	return Config{
		Driver:         PGX,
		Packages:       []string{"."},
		Dir:            ".",
		OutputFileName: "%.sql.go",
		Filter:         Filter{KeyTag: "json", KeySeparator: "."},
	}
}

// fileName is the name of the config file in the root of a git project.
const fileName = ".gosql.yaml"

// Load reads the config file. If its path is empty then it's the ".gosql.yaml"
// in the root directory of the git project that contains dir, if there is one.
func Load(dir, file string) (Config, error) {
	c := Default()
	if file == "" {
		var err error
		if file, err = findFile(dir); err != nil || file == "" {
			return c, err
		}
	}
	f, err := os.Open(file)
	if err != nil {
		return c, err
	}
	defer f.Close()

	c.Packages = nil
	d := yaml.NewDecoder(f)
	d.KnownFields(true)
	err = d.Decode(&c)
	if err == nil || err == io.EOF { // EOF if it's empty
		err = c.validate()
	}
	if err != nil {
		return c, fmt.Errorf("%s: %w", file, err)
	}
	if len(c.Packages) > 0 {
		c.Dir = filepath.Dir(file)
	} else {
		c.Packages = Default().Packages
	}
	return c, nil
}

var rxTag = regexp.MustCompile(`^(?:[A-Za-z_]\w*)?$`)

func (c *Config) validate() error {
	name := c.OutputFileName
	switch {
	case c.Driver != PGX && c.Driver != SQL:
		return fmt.Errorf("driver: %q has to be %q or %q", c.Driver, PGX, SQL)
	case !strings.HasSuffix(name, ".go") || name == ".go" || name == "%.go",
		strings.Count(name, "%") > 1, strings.ContainsAny(name, `/\`):
		return fmt.Errorf("output_file_name: %q has to end with \".go\", with one \"%%\" "+
			"at most, and it can't be a path or the source file", name)
	case !rxTag.MatchString(c.Filter.KeyTag):
		return fmt.Errorf("filter.key_tag: %q can't be a tag", c.Filter.KeyTag)
	}
	switch c.Filter.KeySeparator {
	case ".", "_", "":
	default:
		return fmt.Errorf("filter.key_separator: %q has to be \".\", \"_\", or empty", c.Filter.KeySeparator)
	}
	for _, m := range []struct{ key, name string }{
		{"is_write", c.Methods.IsWrite},
		{"is_read", c.Methods.IsRead},
	} {
		if m.name != "" && (!token.IsIdentifier(m.name) || m.name == "Exec") {
			return fmt.Errorf("methods.%s: %q can't be the name of the method", m.key, m.name)
		}
	}
	if c.Methods.IsWrite != "" && c.Methods.IsWrite == c.Methods.IsRead {
		return errors.New("methods: is_write and is_read have the same name")
	}
	return nil
}

// OutputPath returns the path of the generated file for the given source file.
func (c *Config) OutputPath(sourcePath string) string {
	dir, file := filepath.Split(sourcePath)
	format := c.OutputFileName
	if !strings.Contains(format, "%") {
		format = "%" + format
	}
	return dir + strings.Replace(format, "%", strings.TrimSuffix(file, ".go"), 1)
}

// findFile returns the path of the config file of the git project
// that contains the directory, or an empty string if there's none.
func findFile(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		// it's a file, not a directory, in worktrees and submodules
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
	file := filepath.Join(dir, fileName)
	switch _, err := os.Stat(file); {
	case err != nil && !os.IsNotExist(err):
		return "", err
	case err != nil:
		return "", nil
	}
	return file, nil
}

// Ident identifies a function, or a type, by the import path of its
// package and by its name, e.g. "github.com/me/mod/pkg.NewError".
type Ident struct {
	PkgPath, Name string
}

var rxIdent = regexp.MustCompile(`^\w[\w./-]*\.[A-Za-z_]\w*$`)

// String implements the flag.Value interface.
func (id *Ident) String() string {
	return strings.TrimPrefix(id.PkgPath+"."+id.Name, ".")
}

// Set implements the flag.Value interface.
func (id *Ident) Set(value string) error {
	if !rxIdent.MatchString(value) {
		return errors.New(`expected an import path and a name, e.g. "github.com/me/mod/pkg.NewError"`)
	}
	i := strings.LastIndex(value, ".")
	id.PkgPath, id.Name = value[:i], value[i+1:]
	return nil
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (id *Ident) UnmarshalYAML(n *yaml.Node) error {
	var value string
	if err := n.Decode(&value); err != nil {
		return err
	}
	if err := id.Set(value); err != nil {
		return fmt.Errorf("line %d: %q: %w", n.Line, value, err)
	}
	return nil
}
