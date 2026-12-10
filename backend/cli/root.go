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
				_, _ = fmt.Fprintf(stderr, "tributary-cli: %s\n", exit.Message)
			}
			return exit.Code
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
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
		Use:           "tributary-cli",
		Short:         "Operator commands for Tributary",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(opts.Stdout)
	root.SetErr(opts.Stderr)

	ctx := &runtime{opts: opts}
	root.AddCommand(ctx.cmdVersion())
	root.AddCommand(ctx.cmdMigrate())
	root.AddCommand(ctx.cmdPush())
	root.AddCommand(ctx.cmdEmbed())
	root.AddCommand(ctx.cmdEval())
	root.AddCommand(ctx.cmdErd())
	root.AddCommand(ctx.cmdImport())

	return root
}

type runtime struct {
	opts RootOptions
}
