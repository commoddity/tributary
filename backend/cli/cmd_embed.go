package cli

import (
	"github.com/spf13/cobra"
)

func (r *runtime) cmdEmbed() *cobra.Command {
	root := &cobra.Command{
		Use:   "embed",
		Short: "Embedding tools",
	}
	root.AddCommand(
		r.legacyCmd("check", "Compare local and bulk embedding endpoints", embedCheck, func(c *cobra.Command) {
			c.Flags().String("config", "", "config file")
			c.Flags().String("local-base-url", "", "local embedding base URL")
			c.Flags().String("local-model", "", "local model id")
			c.Flags().String("bulk-base-url", "", "bulk embedding base URL")
			c.Flags().String("bulk-model", "", "bulk model id")
		}),
	)
	return root
}
