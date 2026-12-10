// Command erdgen writes the entity-relationship diagram for the Tributary schema.
//
// It reads the goose migrations rather than a live database. That is deliberate:
// `make sqlc` must work in a sandbox with no Postgres, and a diagram generated from
// a running database would drift from the migrations the moment someone edited one
// without applying it. The migrations are the source of truth for the schema, so
// they are the source for the diagram.
//
// The output is Mermaid `erDiagram` between marker comments, so re-running rewrites
// only that region and leaves the surrounding prose alone. Mermaid is chosen because
// GitHub, the docs site (Starlight) and most editors render it with no plugin.
//
// Usage:
//
//	go -C backend run ./cmd/erdgen            # rewrite the diagram everywhere it is embedded
//	go -C backend run ./cmd/erdgen -check     # exit 1 if any file is out of date
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/commoddity/tributary/backend/erd"
)

func main() {
	check := flag.Bool("check", false, "report whether the embedded diagrams are up to date instead of writing")
	flag.Parse()

	root, err := repoRoot()
	if err != nil {
		fail(err)
	}
	model, err := erd.ParseDir(filepath.Join(root, "database", "migrations"))
	if err != nil {
		fail(err)
	}
	if len(model.Tables) == 0 {
		fail(fmt.Errorf("no tables found in migrations; the parser or the path is wrong"))
	}

	body := fencedMermaid(model.Mermaid())
	for _, target := range targets(root) {
		if *check {
			same, err := erd.BlockMatches(target, body)
			if err != nil {
				fail(fmt.Errorf("%s: %w", target, err))
			}
			if !same {
				fmt.Fprintln(os.Stderr, "ERD is out of date; run 'make erd' and commit the result")
				os.Exit(1)
			}
			continue
		}
		wrote, err := erd.WriteBlock(target, body)
		if err != nil {
			fail(fmt.Errorf("%s: %w", target, err))
		}
		if !wrote {
			// An `ok` here would be a lie: the file has no markers, so nothing
			// embedded the diagram and nothing was updated.
			fail(fmt.Errorf("%s: no %s/%s markers", target, erd.MarkerBegin, erd.MarkerEnd))
		}
	}

	if *check {
		fmt.Println("ERD matches the migrations")
		return
	}
	fmt.Printf("ERD written: %d tables, %d relations\n", len(model.Tables), len(model.Relations))
}

// fencedMermaid wraps the diagram so Markdown hosts render it as Mermaid, not as
// a plain code fence labelled with a language GitHub does not understand as prose.
func fencedMermaid(diagram string) string {
	var b strings.Builder
	b.WriteString("```mermaid\n")
	b.WriteString(strings.TrimRight(diagram, "\n"))
	b.WriteString("\n```\n")
	return b.String()
}

// targets are the files that embed the diagram.
func targets(root string) []string {
	return []string{
		filepath.Join(root, "..", "docs", "src", "content", "docs", "reference", "schema.md"),
	}
}

// repoRoot walks up until it finds go.mod, so the tool works from any directory.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod above %s", dir)
		}
		dir = parent
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "erdgen:", err)
	os.Exit(1)
}
