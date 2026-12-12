// Building a floor from a stored label.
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
				Sensitivity:    round2(bestSensitivity(*found)),
				StabilityKappa: round2(found.Stability.Value),
				OffTarget:      round2(found.OffTarget),
				Status:         found.Status,
			},
		}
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
