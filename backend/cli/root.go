package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// Execute runs the CLI tree. Help goes to stdout and returns 0.
func Execute(args []string, stdout, stderr io.Writer) int {
	cmd := NewRoot(RootOptions{Stdout: stdout, Stderr: stderr})
	cmd.SetArgs(args)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	if err := cmd.Execute(); err != nil {
		var exit *ExitError
		if errors.As(err, &exit) {
			if exit.Message != "" {
				_, _ = fmt.Fprintf(stderr, "tributary: %s\n", exit.Message)
			}
			return exit.Code
		}
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 2
	}
	return 0
}

// RootOptions configures the root command for tests and production.
type RootOptions struct {
	Stdout io.Writer
	Stderr io.Writer
	// ImportRunner, when set, replaces corpus import execution.
	ImportRunner func(opts ImportOptions) int
}

// NewRoot builds a fresh command tree.
func NewRoot(opts RootOptions) *cobra.Command {
	if opts.Stdout == nil {
		opts.Stdout = io.Discard
	}
	if opts.Stderr == nil {
		opts.Stderr = io.Discard
	}
	root := &cobra.Command{
		Use:           "tributary",
		Short:         "Operator commands for Tributary",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(opts.Stdout)
	root.SetErr(opts.Stderr)
	root.AddGroup(
		&cobra.Group{ID: "corpus", Title: "Corpus and database"},
		&cobra.Group{ID: "eval", Title: "Evaluation"},
		&cobra.Group{ID: "tools", Title: "Tools"},
	)

	ctx := &runtime{opts: opts}
	version := ctx.cmdVersion()
	migrate := ctx.cmdMigrate()
	migrate.GroupID = "corpus"
	push := ctx.cmdPush()
	push.GroupID = "corpus"
	imp := ctx.cmdImport()
	imp.GroupID = "corpus"
	prefix := ctx.cmdBackfill()
	prefix.GroupID = "corpus"
	eval := ctx.cmdEval()
	eval.GroupID = "eval"
	embed := ctx.cmdEmbed()
	embed.GroupID = "tools"
	erd := ctx.cmdErd()
	erd.GroupID = "tools"
	vcb := ctx.cmdVocabulary()
	root.AddCommand(version, migrate, push, imp, prefix, eval, embed, erd, vcb)

	return root
}

type runtime struct {
	opts RootOptions
}
