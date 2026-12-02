package search_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestSearchDoesNotImportPolicy(t *testing.T) {
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	saw := false
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		saw = true
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("unquote %s: %v", name, err)
			}
			if path == "github.com/commoddity/tributary/internal/policy" {
				t.Errorf("%s imports policy", name)
			}
		}
	}
	if !saw {
		t.Fatal("no non-test Go files")
	}
}
