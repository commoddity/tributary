package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (r *runtime) cmdEval() *cobra.Command {
	return &cobra.Command{
		Use:                "eval",
		Short:              "Run evaluation workflows",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				_, _ = fmt.Fprintf(r.opts.Stderr, "tributary-cli: eval needs a subcommand\n\n%s", evalUsage)
				return &ExitError{Code: 2}
			}
			code := evalCmd(args, r.opts.Stdout, r.opts.Stderr)
			if code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
}
