package cli

import (
	"github.com/spf13/cobra"
)

func (r *runtime) cmdPush() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "push <path>",
		Short: "Push contract JSON to the ingest API",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _ := cmd.Flags().GetString("config")
			url, _ := cmd.Flags().GetString("url")
			var pass []string
			if cfg != "" {
				pass = append(pass, "--config", cfg)
			}
			if url != "" {
				pass = append(pass, "--url", url)
			}
			pass = append(pass, args[0])
			code := pushCmd(pass, r.opts.Stdout, r.opts.Stderr)
			if code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
	cmd.Flags().String("config", "", "config file")
	cmd.Flags().String("url", "http://127.0.0.1:8080", "ingest API base URL")
	return cmd
}
