// The eval floor commands.
//
// A floor is a recorded measurement, so nothing here calls a model. Every command is
// a file comparison, which is what makes it cheap enough to run on every local change
// and honest enough to run in a review.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/commoddity/tributary/backend/evals"
	"go.yaml.in/yaml/v4"
)

const floorUsage = `Usage: tributary-cli eval floor show  [--floor FILE]
       tributary-cli eval floor check --controls DIR --label NAME [flags]
       tributary-cli eval floor gap   --controls DIR --label NAME --dimension D [flags]
       tributary-cli eval floor set   --controls DIR --label NAME [flags]

Records what the four key dimensions measured, and compares a fresh label against it.

  show   prints the tracked record: the instrument figure, its floor, and the target.

  check  compares a stored label against the floor. Exit 1 when a dimension is below
         its floor, or when the label was judged by a different model or prompt
         version. No model call.

     --controls DIR   controls directory from 'eval controls make' (required)
     --label NAME     the label to check (required)
     --set PATH       question set, for the confirmations file; repeatable
     --report FILE    a stored run, to compare the product pass rate too
     --floor FILE     the floor file (default ` + evals.FloorFile + `)

  gap    names the controls a dimension passed that it should have failed, and the
         check ids to tighten. No model call.

     --dimension D    the dimension to explain (required)

  set    records a label as the new floor. The only writer, and it needs --yes:
         it changes what 'worse' means.

     --target D=0.95     set a target for one dimension; repeatable
     --allow-lower       permit lowering a floor, which needs a reason in the commit

  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`

// evalFloor dispatches the floor subcommands.
func evalFloor(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval floor needs a subcommand\n\n%s", floorUsage)
		return 2
	}
	switch args[0] {
	case "show":
		return evalFloorShow(args[1:], stdout, stderr)
	case "check":
		return evalFloorCheck(args[1:], stdout, stderr)
	case "gap":
		return evalFloorGap(args[1:], stdout, stderr)
	case "set":
		return evalFloorSet(args[1:], stdout, stderr)
	case "-h", "--help":
		_, _ = fmt.Fprint(stdout, floorUsage)
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "tributary-cli: unknown eval floor command %q\n\n%s", args[0], floorUsage)
		return 2
	}
}

// floorPath resolves the floor file: the flag, else the tracked default.
func floorPath(flagValue string) string {
	if strings.TrimSpace(flagValue) != "" {
		return flagValue
	}
	return evals.FloorFile
}

// currentDigest fingerprints the control set on disk, or returns empty when it cannot be
// read. An unreadable set is not drift: the label's own figures are still checkable, and
// inventing a mismatch would refuse a comparison for a reason the operator cannot see.
func currentDigest(controlsDir string) string {
	set, err := evals.ReadControlSet(controlsDir)
	if err != nil {
		return ""
	}
	return evals.ControlSetDigest(set)
}

// loadFloor reads the floor file, printing the refusal when it does not validate.
func loadFloor(path string, stderr io.Writer) (evals.Floor, bool) {
	floor, err := evals.LoadFloor(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return evals.Floor{}, false
	}
	return floor, true
}

func evalFloorShow(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval floor show", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	floorFlag := fs.String("floor", "", "floor file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, floorUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval floor show flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval floor show does not take arguments")
		return 2
	}
	floor, ok := loadFloor(floorPath(*floorFlag), stderr)
	if !ok {
		return 1
	}
	_, _ = fmt.Fprint(stdout, evals.RenderFloor(floor))
	return 0
}

func evalFloorCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval floor check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	floorFlag := fs.String("floor", "", "floor file")
	controlsDir := fs.String("controls", "", "controls directory")
	label := fs.String("label", "", "label to check")
	reportPath := fs.String("report", "", "stored run, to compare the product pass rate")
	setFlags := multiFlag{}
	fs.Var(&setFlags, "set", "question set for the confirmations file (repeatable)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, floorUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval floor check flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval floor check does not take arguments")
		return 2
	}
	if strings.TrimSpace(*controlsDir) == "" || strings.TrimSpace(*label) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval floor check needs --controls and --label\n\n%s", floorUsage)
		return 2
	}
	floor, ok := loadFloor(floorPath(*floorFlag), stderr)
	if !ok {
		return 1
	}
	results, err := evals.ReadControlResults(*controlsDir, *label)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	// Confirmations are applied before the comparison: a person saying "no" removes a
	// control from the evidence, which changes the figure the floor is checked against.
	confirmations, cerr := readConfirmations(*controlsDir, "")
	if cerr != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", cerr)
		return 1
	}
	if len(confirmations) > 0 {
		if set, serr := evals.ReadControlSet(*controlsDir); serr == nil {
			results.Validation = evals.SummariseControls(set, results.Results, confirmations)
		}
	}
	report := floor.Check(evals.FloorCheckRequest{
		Label:      *label,
		Judge:      results.Judge,
		Validation: results.Validation,
		// The control text as it stands now. A label judged before a transform changed
		// carries no digest of its own, so the current set is what "these figures were
		// measured on" means for this comparison.
		ControlsDigest: currentDigest(*controlsDir),
	})
	_, _ = fmt.Fprint(stdout, evals.RenderFloorReport(report))
	if strings.TrimSpace(*reportPath) != "" {
		printProductFigures(stdout, stderr, *reportPath, floor)
	}
	if report.Fails() {
		return 1
	}
	return 0
}

// printProductFigures prints the product track beside the instrument track.
//
// It never gates: a pass rate needs a validated instrument and enough answers before a
// floor on it means anything, and the split is what will supply both.
func printProductFigures(stdout, stderr io.Writer, path string, floor evals.Floor) {
	rates, err := evals.ReadReportDimensionRates(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return
	}
	_, _ = fmt.Fprintln(stdout, "## Product figures")
	_, _ = fmt.Fprintln(stdout)
	_, _ = fmt.Fprintln(stdout, "| Dimension | Pass rate | Answers | Recorded |")
	_, _ = fmt.Fprintln(stdout, "| --- | --- | --- | --- |")
	for _, d := range evals.KeyDimensions {
		got, ok := rates[d]
		if !ok {
			_, _ = fmt.Fprintf(stdout, "| %s | — | — | not in this run |\n", evals.DimensionLabel(d))
			continue
		}
		recorded := "none"
		if rec, has := floor.Dimension(d); has && rec.Product != nil {
			recorded = fmt.Sprintf("%.2f of %d", rec.Product.PassRate, rec.Product.Answers)
		}
		_, _ = fmt.Fprintf(stdout, "| %s | %.2f | %d | %s |\n",
			evals.DimensionLabel(d), got.Rate, got.Rated, recorded)
	}
	_, _ = fmt.Fprintln(stdout)
}

func evalFloorGap(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval floor gap", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	floorFlag := fs.String("floor", "", "floor file")
	controlsDir := fs.String("controls", "", "controls directory")
	label := fs.String("label", "", "label to explain")
	dimension := fs.String("dimension", "", "dimension to explain")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, floorUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval floor gap flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval floor gap does not take arguments")
		return 2
	}
	if strings.TrimSpace(*controlsDir) == "" || strings.TrimSpace(*label) == "" || strings.TrimSpace(*dimension) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval floor gap needs --controls, --label and --dimension\n\n%s", floorUsage)
		return 2
	}
	d := evals.Dimension(*dimension)
	if !evals.IsKeyDimension(d) {
		_, _ = fmt.Fprintf(stderr,
			"tributary-cli: --dimension must be one of the four key dimensions, not %q\n", *dimension)
		return 2
	}
	floor, ok := loadFloor(floorPath(*floorFlag), stderr)
	if !ok {
		return 1
	}
	set, err := evals.ReadControlSet(*controlsDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	results, err := evals.ReadControlResults(*controlsDir, *label)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	confirmations, err := readConfirmations(*controlsDir, "")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	got := floor.Gap(set, results, confirmations, d)
	_, _ = fmt.Fprint(stdout, evals.RenderGap(got))
	if got.Measured == 0 && got.Controls == 0 {
		return 1
	}
	return 0
}

func evalFloorSet(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval floor set", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	floorFlag := fs.String("floor", "", "floor file")
	controlsDir := fs.String("controls", "", "controls directory")
	label := fs.String("label", "", "label to record")
	yes := fs.Bool("yes", false, "confirm the record changes")
	allowLower := fs.Bool("allow-lower", false, "permit lowering a floor")
	targetFlags := multiFlag{}
	fs.Var(&targetFlags, "target", "set a target as DIMENSION=0.95 (repeatable)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, floorUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval floor set flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval floor set does not take arguments")
		return 2
	}
	if strings.TrimSpace(*controlsDir) == "" || strings.TrimSpace(*label) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval floor set needs --controls and --label\n\n%s", floorUsage)
		return 2
	}
	if !*yes {
		_, _ = fmt.Fprintln(stderr,
			"tributary-cli: eval floor set changes what \"worse\" means; pass --yes once you have read the figures")
		return 2
	}
	results, err := evals.ReadControlResults(*controlsDir, *label)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	confirmations, err := readConfirmations(*controlsDir, "")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	if len(confirmations) > 0 {
		if set, serr := evals.ReadControlSet(*controlsDir); serr == nil {
			results.Validation = evals.SummariseControls(set, results.Results, confirmations)
		}
	}
	floor, err := evals.FloorFromLabel(*label, results)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	// Targets and product notes are a person's judgement and cannot be derived from a
	// label, so a re-record keeps them rather than deleting the goals it tracks.
	previous, perr := evals.LoadFloor(floorPath(*floorFlag))
	if perr == nil {
		floor = evals.CarryForward(previous, floor)
	}
	// Targets are the one part a person chooses, so they are reapplied rather than
	// derived: the stored validation has no opinion about where the work should go.
	for _, spec := range targetFlags {
		name, value, ok := strings.Cut(spec, "=")
		if !ok {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: --target needs DIMENSION=0.95, got %q\n", spec)
			return 2
		}
		d := evals.Dimension(strings.TrimSpace(name))
		if !evals.IsKeyDimension(d) {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %q is not a key dimension\n", name)
			return 2
		}
		var parsed float64
		if _, serr := fmt.Sscanf(strings.TrimSpace(value), "%f", &parsed); serr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %q is not a number\n", value)
			return 2
		}
		floor = evals.WithTarget(floor, d, parsed)
	}
	// One load serves both the target check and the lower-floor guard, so a record
	// cannot be compared against two different versions of itself.
	if perr == nil && !*allowLower {
		if err := evals.RefuseLoweredFloors(previous, floor); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
			_, _ = fmt.Fprintln(stderr, "tributary-cli: a lower floor is a smaller claim; pass --allow-lower if that is deliberate")
			return 2
		}
	}
	if err := floor.Validate(); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	raw, err := yaml.Marshal(floor)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: encode floor: %v\n", err)
		return 1
	}
	// The header is written from the constant, not kept in the file: this path rebuilds
	// the file from the record, so a comment stored in it would be lost on every write.
	raw = append([]byte(evals.FloorHeader), raw...)
	path := floorPath(*floorFlag)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: create floor dir: %v\n", err)
		return 1
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: write floor: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "recorded %s as the floor in %s\n", *label, path)
	return 0
}
