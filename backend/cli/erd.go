package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/commoddity/tributary/backend/erd"
	"github.com/spf13/cobra"
)

func (r *runtime) cmdErd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "erd",
		Short: "Regenerate the schema ER diagram from migrations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			check, _ := cmd.Flags().GetBool("check")
			code := erdRun(check, r.opts.Stdout, r.opts.Stderr)
			if code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
	cmd.Flags().Bool("check", false, "exit 1 if embedded diagrams are out of date")
	return cmd
}

func erdRun(check bool, stdout, stderr io.Writer) int {
	root, err := repoRoot()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	model, err := erd.ParseDir(filepath.Join(root, "database", "migrations"))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	if len(model.Tables) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: no tables found in migrations\n")
		return 1
	}

	body := fencedMermaid(model.Mermaid())
	for _, target := range erdTargets(root) {
		if check {
			same, err := erd.BlockMatches(target, body)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "tributary-cli: %s: %v\n", target, err)
				return 1
			}
			if !same {
				_, _ = fmt.Fprintln(stderr, "ERD is out of date; run 'make erd' and commit the result")
				return 1
			}
			continue
		}
		wrote, err := erd.WriteBlock(target, body)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %s: %v\n", target, err)
			return 1
		}
		if !wrote {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %s: no %s/%s markers\n", target, erd.MarkerBegin, erd.MarkerEnd)
			return 1
		}
	}

	if check {
		_, _ = fmt.Fprintln(stdout, "ERD matches the migrations")
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ERD written: %d tables, %d relations\n", len(model.Tables), len(model.Relations))
	return 0
}

func fencedMermaid(diagram string) string {
	var b strings.Builder
	b.WriteString("```mermaid\n")
	b.WriteString(strings.TrimRight(diagram, "\n"))
	b.WriteString("\n```\n")
	return b.String()
}

func erdTargets(root string) []string {
	return []string{
		filepath.Join(root, "..", "docs", "src", "content", "docs", "reference", "schema.md"),
	}
}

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
