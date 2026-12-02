package migrations

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
)

func TestAnnotations(t *testing.T) {
	names, err := fs.Glob(FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("no migrations embedded")
	}
	for _, name := range names {
		b, err := fs.ReadFile(FS, name)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(b), "\n")
		for _, want := range []string{"-- +goose Up", "-- +goose Down"} {
			if !slices.Contains(lines, want) {
				t.Errorf("%s: missing line %q", name, want)
			}
		}
	}
}

func TestTarget(t *testing.T) {
	names, err := fs.Glob(FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(names, "00001_schema.sql") {
		t.Fatalf("00001_schema.sql not embedded: %v", names)
	}
	got, err := Target()
	if err != nil {
		t.Fatal(err)
	}
	if want := int64(len(names)); got != want {
		t.Fatalf("Target() = %d, want %d", got, want)
	}
}
