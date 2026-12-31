package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test_Load(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	load := func(text string, c Config) (Config, error) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, fileName), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		c.WorkDir = dir
		err := c.Load("")
		return c, err
	}
	const text = "error_handling:\n  constructor: example.com/app/apperr.New\n"

	// the file belongs to the root of the git project
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	c, err := load(text, Config{})
	if want := (Func{"example.com/app/apperr", "New"}); err != nil || c.ErrorHandling.Constructor != want {
		t.Errorf("unexpected result: %v, %+v", err, c)
	}
	flag := Config{ErrorHandling: ErrorHandling{Constructor: Func{"x", "Y"}}}
	if c, err := load(text, flag); err != nil || c.ErrorHandling.Constructor.Name != "Y" {
		t.Errorf("unexpected result: %v, %+v", err, c)
	}
	if c, err := load("", Config{}); err != nil || c.ErrorHandling.Constructor.Name != "" {
		t.Errorf("unexpected result: %v, %+v", err, c)
	}

	for text, want := range map[string]string{
		"error_handling:\n  constructor: New\n": "line 2",
		"errors: x\n":                           "errors",
	} {
		if _, err := load(text, Config{}); err == nil || !strings.Contains(err.Error(), want) ||
			!strings.Contains(err.Error(), fileName) {
			t.Errorf("%q: unexpected error: %v", text, err)
		}
	}
	if err := new(Config).Load(filepath.Join(root, "none.yaml")); err == nil {
		t.Error("expected an error")
	}
}
