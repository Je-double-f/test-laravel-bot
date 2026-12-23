package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestLayers(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != strings.ToLower(path) {
			t.Errorf("uppercase path %s", path)
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		path = filepath.ToSlash(path)
		for _, imp := range f.Imports {
			dep := strings.Trim(imp.Path.Value, "\"")
			if !strings.HasPrefix(dep, "monitor-bot/internal/") {
				continue
			}
			target := strings.TrimPrefix(dep, "monitor-bot/internal/")
			if strings.HasPrefix(path, "domain/") && !strings.HasPrefix(target, "domain/") {
				t.Errorf("%s imports %s", path, dep)
			}
			if strings.HasPrefix(path, "application/") && (strings.HasPrefix(target, "infrastructure/") || strings.HasPrefix(target, "delivery/")) {
				t.Errorf("%s imports %s", path, dep)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
