// Package config loads the tool's configuration.
package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the configuration of the tool. What's
// set by a flag is not overwritten by the file.
type Config struct {
	// The directory of the package to process.
	WorkDir string `yaml:"-"`
	// Configures the errors returned by the generated code.
	ErrorHandling ErrorHandling `yaml:"error_handling"`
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
	Constructor Func `yaml:"constructor"`
}

// fileName is the name of the config file in the root of a git project.
const fileName = ".gosql.yaml"

// Load reads the config file. If its path is empty then it's the ".gosql.yaml" in
// the root directory of the git project that contains WorkDir, if there is one.
func (c *Config) Load(file string) error {
	if file == "" {
		var err error
		if file, err = findFile(c.WorkDir); err != nil || file == "" {
			return err
		}
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()

	d := yaml.NewDecoder(f)
	d.KnownFields(true)
	if err := d.Decode(c); err != nil && err != io.EOF { // EOF if it's empty
		return fmt.Errorf("%s: %w", file, err)
	}
	return nil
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

// Func identifies a function by the import path of its package
// and by its name, e.g. "github.com/me/mod/pkg.NewError".
type Func struct {
	PkgPath, Name string
}

var rxFunc = regexp.MustCompile(`^\w[\w./-]*\.[A-Za-z_]\w*$`)

// String implements the flag.Value interface.
func (f *Func) String() string {
	return strings.TrimPrefix(f.PkgPath+"."+f.Name, ".")
}

// Set implements the flag.Value interface.
func (f *Func) Set(value string) error {
	if !rxFunc.MatchString(value) {
		return errors.New(`expected an import path and a name, e.g. "github.com/me/mod/pkg.NewError"`)
	}
	i := strings.LastIndex(value, ".")
	f.PkgPath, f.Name = value[:i], value[i+1:]
	return nil
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (f *Func) UnmarshalYAML(n *yaml.Node) error {
	if f.Name != "" {
		return nil // it was set by the flag
	}
	var value string
	if err := n.Decode(&value); err != nil {
		return err
	}
	if err := f.Set(value); err != nil {
		return fmt.Errorf("line %d: %q: %w", n.Line, value, err)
	}
	return nil
}
