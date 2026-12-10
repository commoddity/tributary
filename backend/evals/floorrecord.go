// Building a floor from a stored label.
//
// The tracked record is derived from a stored label rather than typed in, because a
// hand-typed figure is a memory and a derived one can be re-checked against the file
// it came from. Targets are the exception: where the work should go is a person's
// judgement, so those are applied afterwards.
package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// FloorFile is the tracked floor record.
const FloorFile = "backend/evals/floor.yaml"

// FloorHeader is the explanation written above a recorded floor.
//
// It lives in code rather than in the file because the file is regenerated from a
// stored label, and a comment in a generated file is lost the first time it is
// rewritten. Measured: one `floor set` dropped the whole header, leaving a record that
// states figures without saying what they measure.
const FloorHeader = `# The recorded state of the four key dimensions.
#
# Updated only when a measured change is accepted, never edited to match a number
# that came out low. ` + "`tributary eval floor check`" + ` compares a stored label against
# this record; ` + "`tributary eval floor gap`" + ` names the controls standing between the
# figure here and its target.
#
# Two figures per dimension, and they are not interchangeable:
#
#   instrument  the judge's own sensitivity — the share of deliberately broken
#               reports it fails. This is what "can we trust the ruler" means.
#   product     the share of real reports that passed. This is what "is the app
#               still good" means, and it only counts where the instrument is
#               validated.
#
# A floor on an unvalidated dimension is refused, because it would claim a
# measurement that cannot be trusted.
`

// FloorFromLabel derives a floor record from one stored controls label.
//
// The figure and the status come from the label's own validation, never from a
// caller's argument. A dimension the label says is unvalidated gets no floor, which
// is the difference between "we measured zero" and "we cannot measure it".
func FloorFromLabel(label string, results ControlResults) (Floor, error) {
	if len(results.Validation) == 0 {
		return Floor{}, fmt.Errorf("evals: label %q carries no validation to record", label)
	}
	out := Floor{
		Version:    1,
		RecordedAt: time.Now().UTC().Format(time.RFC3339),
		Instrument: FloorInstrumentRecord{
			JudgeProvider:  results.Judge.Provider,
			JudgeModel:     results.Judge.Model,
			PromptVersions: copyVersions(results.Judge.PromptVersions),
			ControlsDigest: results.ControlsDigest,
		},
	}
	for _, key := range KeyDimensions {
		var found *DimensionValidation
		for i := range results.Validation {
			if results.Validation[i].Dimension == key {
				found = &results.Validation[i]
				break
			}
		}
		if found == nil {
			return Floor{}, fmt.Errorf(
				"evals: label %q has no figure for %q, and a floor that omits a key dimension reads as no regression",
				label, key)
		}
		record := FloorDimension{
			Dimension: key,
			Label:     label,
			Instrument: FloorInstrument{
				// Rounded to the precision the file speaks in, so a re-record does not
				// write twenty decimal places for a figure that is a ratio of small
				// integers.
				Sensitivity:    round2(bestSensitivity(*found)),
				StabilityKappa: round2(found.Stability.Value),
				OffTarget:      round2(found.OffTarget),
				Status:         found.Status,
			},
		}
		// The floor is the figure just measured, and only on a validated instrument.
		// Setting it lower would accept a future fall on day one; setting it at zero
		// would make it a decorative number.
		if found.Validated() {
			value := round2(bestSensitivity(*found))
			record.Instrument.MinSensitivity = &value
		}
		if found.Originals > 0 {
			record.Product = &FloorProduct{
				PassRate: float64(found.Passed) / float64(found.Originals),
				Answers:  found.Originals,
			}
		}
		out.Dimensions = append(out.Dimensions, record)
	}
	return out, nil
}

// copyVersions copies a version map so a later edit to the source cannot change a
// recorded instrument.
func copyVersions(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// WithTarget sets one dimension's target and leaves the rest of the record alone.
//
// It replaces an existing target rather than appending, because two targets for one
// dimension is a record that argues with itself.
func WithTarget(f Floor, d Dimension, sensitivity float64) Floor {
	out := f
	out.Dimensions = append([]FloorDimension(nil), f.Dimensions...)
	for i := range out.Dimensions {
		if out.Dimensions[i].Dimension != d {
			continue
		}
		note := ""
		if out.Dimensions[i].Target != nil {
			note = out.Dimensions[i].Target.Note
		}
		out.Dimensions[i].Target = &FloorTarget{Sensitivity: sensitivity, Note: note}
	}
	return out
}

// CarryForward keeps the parts of a record that are a person's judgement.
//
// A target and its note say where the work should go, and a product note says what a
// pass rate does not mean. None of those can be derived from a label, so re-recording
// the figures must not erase them — the alternative is that a routine `floor set`
// quietly deletes the goals it was meant to track.
func CarryForward(previous, next Floor) Floor {
	out := next
	out.Dimensions = append([]FloorDimension(nil), next.Dimensions...)
	for i := range out.Dimensions {
		before, ok := previous.Dimension(out.Dimensions[i].Dimension)
		if !ok {
			continue
		}
		if out.Dimensions[i].Target == nil && before.Target != nil {
			target := *before.Target
			out.Dimensions[i].Target = &target
		}
		if out.Dimensions[i].Product == nil && before.Product != nil {
			product := *before.Product
			out.Dimensions[i].Product = &product
		}
		if out.Dimensions[i].Product != nil && before.Product != nil &&
			strings.TrimSpace(out.Dimensions[i].Product.Note) == "" {
			out.Dimensions[i].Product.Note = before.Product.Note
		}
	}
	return out
}

// RefuseLoweredFloors reports a dimension whose floor would fall.
//
// A floor moving down is a smaller claim than the one already published, and the
// difference between noticing that and quietly accepting it is the whole point of
// having a record. The caller must opt in and say why in the commit.
func RefuseLoweredFloors(previous, next Floor) error {
	var lowered []string
	for _, before := range previous.Dimensions {
		if before.Instrument.MinSensitivity == nil {
			continue
		}
		after, ok := next.Dimension(before.Dimension)
		if !ok {
			lowered = append(lowered, fmt.Sprintf("%s (removed)", before.Dimension))
			continue
		}
		if after.Instrument.MinSensitivity == nil {
			lowered = append(lowered, fmt.Sprintf("%s (%.2f to none)",
				before.Dimension, *before.Instrument.MinSensitivity))
			continue
		}
		if round2(*after.Instrument.MinSensitivity) < round2(*before.Instrument.MinSensitivity) {
			lowered = append(lowered, fmt.Sprintf("%s (%.2f to %.2f)",
				before.Dimension, *before.Instrument.MinSensitivity, *after.Instrument.MinSensitivity))
		}
	}
	if len(lowered) == 0 {
		return nil
	}
	sort.Strings(lowered)
	return fmt.Errorf("evals: this record lowers the floor for %s", strings.Join(lowered, ", "))
}

// DimensionRate is one dimension's pass rate over real answers.
type DimensionRate struct {
	Rate float64
	// Rated is how many answers carried a verdict for this dimension, so a rate from
	// two answers is not read as a rate from fourteen.
	Rated int
}

// ReadReportDimensionRates reads a stored run and returns each dimension's pass rate.
//
// The rates come from the answers rather than from a per-dimension summary, because a
// stored comparison aggregates agreement with a person while this needs the share of
// answers that passed. Both shapes exist and only one answers "is the app still good".
func ReadReportDimensionRates(path string) (map[Dimension]DimensionRate, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("evals: read report: %w", err)
	}
	var rep Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		return nil, fmt.Errorf("evals: parse report %s: %w", path, err)
	}
	passed := make(map[Dimension]int)
	total := make(map[Dimension]int)
	answers := 0
	for _, a := range rep.allAnswers() {
		if a.Err != "" {
			continue
		}
		answers++
		for _, v := range a.Judgement.Verdicts {
			total[v.Dimension]++
			if v.Pass {
				passed[v.Dimension]++
			}
		}
	}
	if answers == 0 {
		return nil, fmt.Errorf("evals: %s holds no judged answers", path)
	}
	out := make(map[Dimension]DimensionRate, len(total))
	for d, n := range total {
		out[d] = DimensionRate{Rate: float64(passed[d]) / float64(n), Rated: n}
	}
	return out, nil
}
