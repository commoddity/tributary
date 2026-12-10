package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (r *runtime) cmdEmbed() *cobra.Command {
	embed := &cobra.Command{
		Use:   "embed",
		Short: "Embedding tools",
	}
	check := &cobra.Command{
		Use:                "check",
		Short:              "Compare local and bulk embedding endpoints",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			code := embedCmd(append([]string{"check"}, args...), r.opts.Stdout, r.opts.Stderr)
			if code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
	embed.AddCommand(check)
	embed.RunE = func(cmd *cobra.Command, args []string) error {
		_, _ = fmt.Fprintf(r.opts.Stderr, "tributary-cli: embed needs a subcommand\n")
		return &ExitError{Code: 2}
	}
	return embed
}
