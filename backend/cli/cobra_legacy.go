package cli

import (
	"io"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// legacyRun wraps a stdlib-flag command implementation.
func (r *runtime) legacyRun(run func([]string, io.Writer, io.Writer) int, argv []string) error {
	code := run(argv, r.opts.Stdout, r.opts.Stderr)
	if code == 0 {
		return nil
	}
	return &ExitError{Code: code}
}

// legacyCmd builds a leaf Cobra command whose flags are forwarded to a stdlib parser.
func (r *runtime) legacyCmd(use, short string, run func([]string, io.Writer, io.Writer) int, register func(*cobra.Command)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.legacyRun(run, changedArgv(cmd))
		},
	}
	if register != nil {
		register(cmd)
	}
	return cmd
}

// changedArgv serializes only flags the user set, for legacy flag.FlagSet parsers.
func changedArgv(cmd *cobra.Command) []string {
	var out []string
	cmd.Flags().Visit(func(f *pflag.Flag) {
		if !f.Changed {
			return
		}
		switch f.Value.Type() {
		case "bool":
			v, _ := cmd.Flags().GetBool(f.Name)
			if v {
				out = append(out, "--"+f.Name)
			} else {
				out = append(out, "--"+f.Name+"=false")
			}
		case "stringArray":
			vals, _ := cmd.Flags().GetStringArray(f.Name)
			for _, v := range vals {
				out = append(out, "--"+f.Name, v)
			}
		case "stringSlice":
			vals, _ := cmd.Flags().GetStringSlice(f.Name)
			for _, v := range vals {
				out = append(out, "--"+f.Name, v)
			}
		default:
			out = append(out, "--"+f.Name, f.Value.String())
		}
	})
	return out
}
