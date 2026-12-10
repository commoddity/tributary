package cli

import (
	"fmt"

	"github.com/commoddity/tributary/backend/buildinfo"
	"github.com/spf13/cobra"
)

func (r *runtime) cmdVersion() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, _ = fmt.Fprintln(r.opts.Stdout, buildinfo.Version())
			return nil
		},
	}
}
