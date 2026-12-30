// Package errors renders the error messages of the tool.
package errors

import (
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// NoColor turns off the coloring of error messages.
var NoColor bool

// ParseTemplate parses the text and adds the
// templates that it defines to those known by [String].
func ParseTemplate(text string) { t = template.Must(t.Parse(text)) }

// String returns the text of the template with the given name.
func String(name string, data any) string {
	sb := new(strings.Builder)
	if err := t.ExecuteTemplate(sb, name, data); err != nil {
		panic(err)
	}
	return sb.String()
}

var t = template.New("t").Funcs(template.FuncMap{
	// the part of the message that is wrong
	"bad": func(s string) string { return color("\033[1;31m", s) },
	// the part of the message that says what is expected
	"good": func(s string) string { return color("\033[1;32m", s) },
	// the source position, or file, to which the error belongs
	"pos": func(s string) string { return color("\033[1m", relPath(s)) },
})

func color(code, s string) string {
	if NoColor {
		return s
	}
	return code + s + "\033[0m"
}

// relPath returns the path, which can be followed by a line number, relative
// to the current directory. A path outside of that directory is left as is.
func relPath(path string) string {
	wd, err := os.Getwd()
	if err != nil {
		return path
	}
	if rel, err := filepath.Rel(wd, path); err == nil && filepath.IsLocal(rel) {
		return rel
	}
	return path
}
