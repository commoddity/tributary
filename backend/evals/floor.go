// Regression floors for the four key dimensions.
//
// A dimension's number is only worth printing once controls show it can fail, and a
// number that can be printed can also silently rot: a rubric edit, a new judge model
// or a rewritten check moves it, and nothing notices. This file records what the four
// dimensions measured, so a later change that lowers one is caught as a difference
// against a record rather than argued from memory.
//
// Two numbers live here and they are not interchangeable. The instrument floor is the
// judge's own sensitivity — whether it catches a report broken on purpose. The product
// floor is the share of real reports that pass. A high instrument floor measuring a
// saturated pass rate says the measurement works, not that the app is good, and only
// the second number answers whether the app got worse as it grew.
package evals

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"
)

// KeyDimensions are the four the product's argument rests on.
//
// They are named in code rather than in a config file so a later feature cannot
// quietly drop one: a dimension missing from the floor record would read as "no
// regression" rather than "no longer watched".
//
// Citation mechanics is here although a count produces it rather than a judge. It is
// the one dimension that needs no model to be trusted, so it should be the easiest to
// hold at a floor.
var KeyDimensions = []Dimension{
	DimDialecticalStructure,
	DimSenseAccuracy,
	DimAnalyticDepth,
	DimCitationMechanics,
}

// IsKeyDimension reports whether a dimension is one the product's claims rest on.
func IsKeyDimension(d Dimension) bool {
	for _, known := range KeyDimensions {
		if known == d {
			return true
		}
	}
	return false
}

// FloorInstrument is one dimension's measured instrument state.
type FloorInstrument struct {
	// Sensitivity is the recorded figure: the share of controls aimed here that the
	// judge failed. It comes from a stored label; it is never typed in by hand.
	Sensitivity float64 `yaml:"sensitivity"`
	// MinSensitivity is the floor. A pointer because "no floor" is a different state
	// from "a floor of zero": the first means the dimension is unvalidated, the
	// second would mean it is validated and worthless.
	MinSensitivity *float64 `yaml:"min_sensitivity"`
	StabilityKappa float64  `yaml:"stability_kappa"`
	OffTarget      float64  `yaml:"off_target"`
	// Status is the validation status the label reported.
	Status string `yaml:"status"`
}

// Validated reports whether the recorded instrument earned a printed number.
func (f FloorInstrument) Validated() bool { return f.Status == "validated" }

// FloorProduct is one dimension's measured product state: real reports passing.
type FloorProduct struct {
	PassRate float64 `yaml:"pass_rate"`
	Answers  int     `yaml:"answers"`
	// Note says what the figure does not mean. A pass rate measured on a saturated
	// rubric is not a quality claim.
	Note string `yaml:"note,omitempty"`
}

// FloorTarget is the goal and what stands between the record and it.
type FloorTarget struct {
	Sensitivity float64 `yaml:"sensitivity"`
	Note        string  `yaml:"note,omitempty"`
}

// FloorDimension is one dimension's record.
type FloorDimension struct {
	Dimension Dimension `yaml:"dimension"`
	// Label is the stored controls label these figures came from, so a reader can
	// re-derive them.
	Label      string          `yaml:"label"`
	Instrument FloorInstrument `yaml:"instrument"`
	Product    *FloorProduct   `yaml:"product,omitempty"`
	Target     *FloorTarget    `yaml:"target,omitempty"`
}

// FloorInstrumentRecord names what produced the figures in a floor file.
type FloorInstrumentRecord struct {
	JudgeProvider  string            `yaml:"judge_provider"`
	JudgeModel     string            `yaml:"judge_model"`
	PromptVersions map[string]string `yaml:"prompt_versions,omitempty"`
	// ControlsDigest fingerprints the control text the figures were measured on. Without
	// it a change to a transform is invisible: every prompt version still matches while
	// the controls underneath have been rewritten, and the comparison then measures the
	// control as well as the judge.
	ControlsDigest string `yaml:"controls_digest,omitempty"`
}

// Floor is the tracked record of the four key dimensions.
type Floor struct {
	Version    int                   `yaml:"version"`
	RecordedAt string                `yaml:"recorded_at"`
	Instrument FloorInstrumentRecord `yaml:"instrument"`
	Dimensions []FloorDimension      `yaml:"dimensions"`
}

// ParseFloor reads a floor file and checks it for the ways it could lie.
func ParseFloor(raw []byte) (Floor, error) {
	var f Floor
	if err := yaml.Load(raw, &f, yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
		return Floor{}, fmt.Errorf("evals: parse floor: %w", err)
	}
	if err := f.Validate(); err != nil {
		return Floor{}, err
	}
	return f, nil
}

// LoadFloor reads a floor file from disk.
func LoadFloor(path string) (Floor, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Floor{}, fmt.Errorf("evals: read floor: %w", err)
	}
	return ParseFloor(raw)
}

// Validate refuses a floor that would make a false promise.
//
// Every rule here exists because the file is a claim about what has been measured,
// and each mistake below would turn it into a claim about what someone wished:
//
//   - A floor on an unvalidated dimension implies the instrument can be trusted when
//     the status says it cannot. Analytic depth scored 0.00 and has no floor.
//   - A floor above the figure it was derived from would fail on the run that recorded
//     it, which makes the file self-contradictory.
//   - A missing key dimension reads as "no regression" when it means "no longer
//     watched".
//   - A target below its floor is a goal already met.
func (f Floor) Validate() error {
	if f.Version != 1 {
		return fmt.Errorf("evals: floor version %d is not supported", f.Version)
	}
	if strings.TrimSpace(f.RecordedAt) == "" {
		return fmt.Errorf("evals: floor has no recorded_at")
	}
	if len(f.Dimensions) == 0 {
		return fmt.Errorf("evals: floor records no dimensions")
	}
	seen := make(map[Dimension]bool, len(f.Dimensions))
	for _, d := range f.Dimensions {
		if !knownDimension(d.Dimension) {
			return fmt.Errorf("evals: floor names unknown dimension %q", d.Dimension)
		}
		if seen[d.Dimension] {
			return fmt.Errorf("evals: floor records %q twice", d.Dimension)
		}
		seen[d.Dimension] = true
		if strings.TrimSpace(d.Label) == "" {
			return fmt.Errorf("evals: floor for %q names no label, so its figures cannot be re-derived", d.Dimension)
		}
		if d.Instrument.MinSensitivity != nil && !d.Instrument.Validated() {
			return fmt.Errorf(
				"evals: floor for %q is set on an unvalidated instrument (%s); a floor implies the measurement can be trusted",
				d.Dimension, d.Instrument.Status)
		}
		if d.Instrument.MinSensitivity != nil && round2(*d.Instrument.MinSensitivity) > round2(d.Instrument.Sensitivity) {
			return fmt.Errorf(
				"evals: %q has a floor of %.2f above its recorded sensitivity of %.2f, so it would fail on the run that recorded it",
				d.Dimension, *d.Instrument.MinSensitivity, d.Instrument.Sensitivity)
		}
		if d.Target != nil && d.Instrument.MinSensitivity != nil && d.Target.Sensitivity < *d.Instrument.MinSensitivity {
			return fmt.Errorf(
				"evals: %q has a target of %.2f below its floor of %.2f, which is a goal already met",
				d.Dimension, d.Target.Sensitivity, *d.Instrument.MinSensitivity)
		}
	}
	for _, d := range KeyDimensions {
		if !seen[d] {
			return fmt.Errorf("evals: key dimension %q is missing from the floor, which reads as no regression", d)
		}
	}
	return nil
}

// Dimension returns one dimension's record.
func (f Floor) Dimension(d Dimension) (FloorDimension, bool) {
	for _, got := range f.Dimensions {
		if got.Dimension == d {
			return got, true
		}
	}
	return FloorDimension{}, false
}

// FloorState is what a comparison found for one dimension.
type FloorState string

const (
	// FloorMet means the measurement is at or above the floor.
	FloorMet FloorState = "met"
	// FloorRegressed means it is below the floor. This is the only state that fails.
	FloorRegressed FloorState = "regressed"
	// FloorInstrumentDrift means the label came from a different judge or prompt
	// version, so the numbers are not comparable. It fails too: a comparison against
	// a different instrument proves nothing either way.
	FloorInstrumentDrift FloorState = "instrument-drift"
	// FloorUnmeasured means the label has no figure for the dimension. A missing
	// measurement must never read as a pass.
	FloorUnmeasured FloorState = "unmeasured"
	// FloorNone means the dimension is unvalidated, so no floor was ever set. It is a
	// blocker rather than a failure: known state, not a new problem.
	FloorNone FloorState = "no-floor"
)

// FloorVerdict is one dimension's comparison against its record.
type FloorVerdict struct {
	Dimension Dimension
	State     FloorState
	// Measured and Floor are nil where the state has no such figure, so a renderer
	// cannot print a zero for "not measured".
	Measured *float64
	Floor    *float64
	// Target is the recorded goal, when the file names one.
	Target *float64
	Detail string
}

// Fails reports whether this verdict should stop a check.
func (v FloorVerdict) Fails() bool {
	return v.State == FloorRegressed || v.State == FloorInstrumentDrift
}

// FloorReport is the result of checking one label against a floor.
type FloorReport struct {
	Label    string
	Drift    string
	Verdicts []FloorVerdict
}

// Fails reports whether any dimension failed.
func (r FloorReport) Fails() bool {
	for _, v := range r.Verdicts {
		if v.Fails() {
			return true
		}
	}
	return false
}

// Regressed lists the dimensions that fell below their floor.
func (r FloorReport) Regressed() []Dimension {
	var out []Dimension
	for _, v := range r.Verdicts {
		if v.State == FloorRegressed {
			out = append(out, v.Dimension)
		}
	}
	return out
}

// Blockers lists the dimensions with no floor, which are the ones nobody is watching.
func (r FloorReport) Blockers() []Dimension {
	var out []Dimension
	for _, v := range r.Verdicts {
		if v.State == FloorNone {
			out = append(out, v.Dimension)
		}
	}
	return out
}

// FloorCheckRequest is one label's measurement, as the comparison needs it.
type FloorCheckRequest struct {
	Label      string
	Judge      JudgeRecord
	Validation []DimensionValidation
	// ControlsDigest is the fingerprint of the control text this label judged. A floor
	// recorded against different control text is not the same measurement, even when
	// every prompt version matches, because the defects themselves were rewritten.
	ControlsDigest string
}

// Check compares a label's measurement against the floor.
//
// The instrument comparison happens before any figure: if the label was judged by a
// different model, a different prompt version, or against rewritten controls, its
// sensitivity is not the same quantity and comparing the two would be a fabricated
// regression or a fabricated pass. That failure is named rather than scored.
func (f Floor) Check(req FloorCheckRequest) FloorReport {
	report := FloorReport{Label: req.Label}
	if drift := instrumentDrift(f.Instrument, req.Judge); drift != "" {
		report.Drift = drift
	}
	if report.Drift == "" && f.Instrument.ControlsDigest != "" &&
		req.ControlsDigest != "" && f.Instrument.ControlsDigest != req.ControlsDigest {
		report.Drift = "the control text changed since the floor was recorded, " +
			"so the same judge is measuring different defects"
	}
	byDim := make(map[Dimension]DimensionValidation, len(req.Validation))
	for _, v := range req.Validation {
		byDim[v.Dimension] = v
	}
	for _, key := range KeyDimensions {
		report.Verdicts = append(report.Verdicts, f.verdict(key, byDim, report.Drift))
	}
	return report
}

// verdict builds one dimension's comparison.
func (f Floor) verdict(d Dimension, measured map[Dimension]DimensionValidation, drift string) FloorVerdict {
	record, ok := f.Dimension(d)
	if !ok {
		return FloorVerdict{
			Dimension: d, State: FloorNone,
			Detail: "the floor file does not record this dimension",
		}
	}
	out := FloorVerdict{Dimension: d, Floor: record.Instrument.MinSensitivity}
	if record.Target != nil {
		target := record.Target.Sensitivity
		out.Target = &target
	}
	if record.Instrument.MinSensitivity == nil {
		out.State = FloorNone
		out.Detail = fmt.Sprintf("no floor: %s", record.Instrument.Status)
		return out
	}
	if drift != "" {
		out.State = FloorInstrumentDrift
		out.Detail = drift
		return out
	}
	got, ok := measured[d]
	if !ok {
		out.State = FloorUnmeasured
		out.Detail = "the label recorded no figure for this dimension"
		return out
	}
	value := bestSensitivity(got)
	out.Measured = &value
	// Compared at the precision the file records, not on the raw float: a figure of
	// 20/23 is 0.8695, and a floor typed as 0.87 would otherwise report the run that
	// recorded it as a regression.
	if round2(value) < round2(*record.Instrument.MinSensitivity) {
		out.State = FloorRegressed
		out.Detail = fmt.Sprintf("%.2f is below the floor of %.2f", value, *record.Instrument.MinSensitivity)
		return out
	}
	out.State = FloorMet
	out.Detail = fmt.Sprintf("%.2f at or above the floor of %.2f", value, *record.Instrument.MinSensitivity)
	return out
}

// round2 rounds to the precision a floor file records.
//
// Two decimal places is the unit the file speaks in, and a comparison that used more
// precision than the file could express would call a run a regression against the
// figure it produced.
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// instrumentDrift names the first difference between the floor's recorded instrument
// and the label's, or empty when they match.
//
// Only the judge model and the prompt versions matter. The provider is recorded for a
// reader, but two providers serving the same model id are not a different instrument.
func instrumentDrift(record FloorInstrumentRecord, judge JudgeRecord) string {
	if record.JudgeModel != "" && judge.Model != "" && record.JudgeModel != judge.Model {
		return fmt.Sprintf("the label was judged by %q and the floor records %q", judge.Model, record.JudgeModel)
	}
	names := make([]string, 0, len(record.PromptVersions))
	for name := range record.PromptVersions {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		want := record.PromptVersions[name]
		got, ok := judge.PromptVersions[name]
		if !ok {
			return fmt.Sprintf("the label does not record %s, and the floor was measured with %s", name, want)
		}
		if got != want {
			return fmt.Sprintf("%s is %s on the label and %s in the floor", name, got, want)
		}
	}
	return ""
}

// RenderFloor writes the tracked record for a reader.
func RenderFloor(f Floor) string {
	var b strings.Builder
	b.WriteString("# Floors: the four key dimensions\n\n")
	fmt.Fprintf(&b, "- Recorded: %s\n", f.RecordedAt)
	fmt.Fprintf(&b, "- Judge: `%s` via `%s`\n", f.Instrument.JudgeModel, f.Instrument.JudgeProvider)
	if len(f.Instrument.PromptVersions) > 0 {
		b.WriteString("- Prompts: ")
		names := make([]string, 0, len(f.Instrument.PromptVersions))
		for name := range f.Instrument.PromptVersions {
			names = append(names, name)
		}
		sort.Strings(names)
		parts := make([]string, 0, len(names))
		for _, name := range names {
			parts = append(parts, fmt.Sprintf("%s %s", name, f.Instrument.PromptVersions[name]))
		}
		b.WriteString(strings.Join(parts, ", "))
		b.WriteString("\n")
	}
	b.WriteString("\nA floor is the figure the instrument had when it was last accepted. It moves only through\n")
	b.WriteString("`eval floor set --yes`, because a floor that follows the measurement measures nothing.\n\n")
	b.WriteString("| Dimension | Instrument | Floor | Stability kappa | Off-target | Product | Target | Status |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, d := range sortedFloor(f.Dimensions) {
		floor := "none"
		if d.Instrument.MinSensitivity != nil {
			floor = fmt.Sprintf("%.2f", *d.Instrument.MinSensitivity)
		}
		product := "not measured"
		if d.Product != nil {
			// The record stores a rate, not a count, so the count is recovered for the
			// table. Printing the rate as "0.79 of 14" reads as a fraction of fourteen
			// rather than eleven of them.
			passed := int(math.Round(d.Product.PassRate * float64(d.Product.Answers)))
			product = fmt.Sprintf("%d of %d", passed, d.Product.Answers)
		}
		target := "none"
		if d.Target != nil {
			target = fmt.Sprintf("%.2f", d.Target.Sensitivity)
		}
		fmt.Fprintf(&b, "| %s | %.2f | %s | %.2f | %.2f | %s | %s | %s |\n",
			DimensionLabel(d.Dimension), d.Instrument.Sensitivity, floor,
			d.Instrument.StabilityKappa, d.Instrument.OffTarget, product, target, d.Instrument.Status)
	}
	b.WriteString("\n")
	for _, d := range sortedFloor(f.Dimensions) {
		if d.Target != nil && strings.TrimSpace(d.Target.Note) != "" {
			fmt.Fprintf(&b, "- **%s** → %.2f: %s\n", DimensionLabel(d.Dimension), d.Target.Sensitivity, d.Target.Note)
		}
		if d.Product != nil && strings.TrimSpace(d.Product.Note) != "" {
			fmt.Fprintf(&b, "- **%s** product figure: %s\n", DimensionLabel(d.Dimension), d.Product.Note)
		}
	}
	return b.String()
}

// RenderFloorReport writes one check's outcome.
func RenderFloorReport(r FloorReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Floor check: `%s`\n\n", r.Label)
	if r.Drift != "" {
		fmt.Fprintf(&b, "**Instrument drift: %s.** The figures are not comparable, so this is neither a pass nor a regression.\n\n", r.Drift)
	}
	b.WriteString("| Dimension | State | Measured | Floor | Target | Detail |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
	for _, v := range r.Verdicts {
		fmt.Fprintf(&b, "| %s | **%s** | %s | %s | %s | %s |\n",
			DimensionLabel(v.Dimension), v.State,
			optionalFigure(v.Measured), optionalFigure(v.Floor), optionalFigure(v.Target), v.Detail)
	}
	b.WriteString("\n")
	if regressed := r.Regressed(); len(regressed) > 0 {
		labels := make([]string, 0, len(regressed))
		for _, d := range regressed {
			labels = append(labels, DimensionLabel(d))
		}
		fmt.Fprintf(&b, "**Regressed: %s.** Either the change did this, or the rubric it was measured with moved.\n",
			strings.Join(labels, ", "))
	}
	if blockers := r.Blockers(); len(blockers) > 0 {
		labels := make([]string, 0, len(blockers))
		for _, d := range blockers {
			labels = append(labels, DimensionLabel(d))
		}
		fmt.Fprintf(&b, "**No floor: %s.** These are unvalidated, so nothing is watching them.\n",
			strings.Join(labels, ", "))
	}
	if !r.Fails() && len(r.Regressed()) == 0 {
		if len(r.Blockers()) > 0 {
			b.WriteString("No dimension fell below its floor. The dimensions with no floor are not being watched.\n")
		} else {
			b.WriteString("No dimension fell below its floor.\n")
		}
	}
	return b.String()
}

// optionalFigure prints a figure or "—" so an absent measurement never reads as zero.
func optionalFigure(v *float64) string {
	if v == nil {
		return "—"
	}
	return fmt.Sprintf("%.2f", *v)
}

// sortedFloor orders dimensions in report order, so two renders agree.
func sortedFloor(ds []FloorDimension) []FloorDimension {
	out := append([]FloorDimension(nil), ds...)
	sort.Slice(out, func(i, j int) bool {
		ri, rj := dimensionRank(out[i].Dimension), dimensionRank(out[j].Dimension)
		if ri != rj {
			return ri < rj
		}
		return out[i].Dimension < out[j].Dimension
	})
	return out
}
