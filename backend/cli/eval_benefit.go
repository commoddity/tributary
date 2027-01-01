package cli

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/commoddity/tributary/backend/evals"
)

func evalBenefit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval benefit", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", "", "the eval output directory holding coverage/")
	out := fs.String("out", "", "where to write the sheet")
	summary := fs.Bool("summary", false, "print the measured result instead of rewriting the sheet")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *dir == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: eval benefit needs --dir, the eval output directory holding coverage/")
		return 2
	}
	path := *out
	if path == "" {
		path = filepath.Join(*dir, "benefit.json")
	}
	if *summary {
		sheet, err := evals.BuildBenefitSheet(*dir, filepath.Join(*dir, "coverage"))
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, sheet.BenefitReport())
		return 0
	}
	sheet, err := evals.BuildBenefitSheet(*dir, filepath.Join(*dir, "coverage"))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if err := evals.WriteBenefitSheet(path, sheet); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "benefit sheet: %d question(s) written to %s\n", len(sheet.Rows), path)
	_, _ = fmt.Fprintln(stdout, "Fill in verdict (caught/clean/missed) and minutes per row, then run with --summary.")
	return 0
}
