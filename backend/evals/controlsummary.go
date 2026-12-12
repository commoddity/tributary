// Scoring the control suite.
package evals

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/model"
)

// Validation thresholds. Every report prints them beside the figures they judge.
const (
	// ValidationMinControls is how many usable controls a dimension needs before its
	// sensitivity means anything. Five is the smallest number that can distinguish
	// "catches most" from "caught one by luck".
	ValidationMinControls = 5
	// ValidationMinSensitivityByConstruction is the share a by-construction control
	// set must reach. Code introduced those defects, so there is no doubt about
	// whether the defect is real.
	ValidationMinSensitivityByConstruction = 0.8
	// ValidationMinSensitivityConfirmed is the share a person-confirmed control set
	// must reach. It is lower because a rewritten control is one person's judgement
	// about a rewrite, and that is a weaker premise than code.
	ValidationMinSensitivityConfirmed = 0.6
	// ValidationMinStability is the Fleiss kappa a dimension needs across repeats.
	// 0.6 is the conventional "substantial" floor.
	ValidationMinStability = 0.6
	// ValidationMaxOffTarget is how often a defect aimed at other dimensions may
	// also fail this one. Above this, the dimension is not measuring its own
	// construct.
	ValidationMaxOffTarget = 0.2
)

// ControlResult is one control, or one original, judged once.
type ControlResult struct {
	ItemID     string      `json:"item_id"`
	Rep        int         `json:"rep"`
	Judgement  Judgement   `json:"judgement"`
	JudgeUsage model.Usage `json:"judge_usage"`
	// CitationAudit is the layered citation score when the run audited citations. It
	// is kept as raw JSON here because the audit's type belongs to the citation work;
	// this file only needs to carry it through to the record.
	CitationAudit json.RawMessage `json:"citation_audit,omitempty"`
	Err           string          `json:"error,omitempty"`
}

// ControlResults is the judged file for one label.
type ControlResults struct {
	Label          string      `json:"label"`
	Judge          JudgeRecord `json:"judge"`
	Reps           int         `json:"reps"`
	ControlsDigest string      `json:"controls_digest,omitempty"`
	// StartedAt and EndedAt are what the run actually took. They exist because a cost
	// estimate was once read as a time estimate: 312 judge calls were approved on a
	// 43s/call figure taken from generation calls, and took 69s each.
	StartedAt string `json:"started_at,omitempty"`
	EndedAt   string `json:"ended_at,omitempty"`
	// SecondsPerCall is the measured cost of one judged item, so the next run can be
	// priced in hours rather than guessed at.
	SecondsPerCall float64               `json:"seconds_per_call,omitempty"`
	SetOverride    []string              `json:"set_override,omitempty"`
	Results        []ControlResult       `json:"results"`
	Validation     []DimensionValidation `json:"validation,omitempty"`
	Thresholds     map[string]float64    `json:"thresholds,omitempty"`
	CostUSD        float64               `json:"cost_usd"`
	Partial        bool                  `json:"partial,omitempty"`
}

// JudgeRecord names what produced the judgements.
type JudgeRecord struct {
	Provider       string            `json:"provider"`
	Model          string            `json:"model"`
	Role           string            `json:"role"`
	PromptVersions map[string]string `json:"prompt_versions,omitempty"`
}

func (a JudgeRecord) Incomparable(b JudgeRecord) string {
	if a.Model != "" && b.Model != "" && a.Model != b.Model {
		return fmt.Sprintf("the labels were judged by different models (%q and %q)", a.Model, b.Model)
	}
	names := make([]string, 0, len(a.PromptVersions)+len(b.PromptVersions))
	seen := make(map[string]bool, len(names))
	for name := range a.PromptVersions {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	for name := range b.PromptVersions {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		before, okA := a.PromptVersions[name]
		after, okB := b.PromptVersions[name]
		if !okA || !okB {
			return fmt.Sprintf("only one label records %s", name)
		}
		if before != after {
			return fmt.Sprintf("%s is %s on one label and %s on the other", name, before, after)
		}
	}
	return ""
}

// ValidationKind is one class of evidence a dimension can be validated from.
type ValidationKind string

const (
	// ValidationByConstruction counts controls code broke.
	ValidationByConstruction ValidationKind = "by_construction"
	// ValidationConfirmed counts controls a person confirmed.
	ValidationConfirmed ValidationKind = "confirmed"
	// ValidationUnreviewed counts controls nobody has confirmed yet. They are
	// printed and excluded, because an unreviewed rewrite is not evidence that the
	// text is worse.
	ValidationUnreviewed ValidationKind = "unreviewed"
)

// Sensitivity is one class of controls and how many of them the dimension failed.
type Sensitivity struct {
	Kind     ValidationKind `json:"kind"`
	Controls int            `json:"controls"`
	Detected int            `json:"detected"`
	Rate     float64        `json:"rate"`
}

// DimensionValidation is one dimension's verdict on its own instrument.
type DimensionValidation struct {
	Dimension Dimension `json:"dimension"`
	// Originals is how many stored reports the dimension was scored on, and Passed
	// how many of them passed. A control set whose originals mostly fail is not a
	// control set: the defects would be indistinguishable from the baseline.
	Originals int `json:"originals"`
	Passed    int `json:"passed"`
	// SensitivityByConstruction, SensitivityConfirmed and SensitivityUnreviewed
	// are the three classes, in that fixed order.
	Sensitivity []Sensitivity `json:"sensitivity"`
	// Stability is the Fleiss kappa over every item's repeated verdicts.
	Stability Kappa `json:"stability"`
	// OffTarget is the share of controls aimed elsewhere that this dimension failed
	// and its original passed, and OffTargetControls how many that was measured over.
	OffTarget         float64 `json:"off_target"`
	OffTargetControls int     `json:"off_target_controls"`
	// Status is "validated" or "unvalidated: <reason>".
	Status string `json:"status"`
}

// Validated reports whether the dimension earned a printed number.
func (v DimensionValidation) Validated() bool { return v.Status == "validated" }

func SummariseControls(set ControlSet, results []ControlResult, confirmations map[string]string) []DimensionValidation {
	verdicts := modalVerdicts(results)
	byID := make(map[string]Control, len(set.Items))
	for _, c := range set.Items {
		byID[c.ID] = c
	}

	out := make([]DimensionValidation, 0, len(AllDimensions))
	for _, d := range AllDimensions {
		v := DimensionValidation{Dimension: d}
		var stability [][]bool
		failed := make(map[string]bool, len(set.Items))

		for _, original := range set.Originals {
			if verdicts[original.QuestionID] == nil {
				continue
			}
			fv, ok := verdicts[original.QuestionID][d]
			if !ok {
				continue
			}
			v.Originals++
			if fv.pass {
				v.Passed++
			}
			if len(fv.sequence) > 1 {
				stability = append(stability, fv.sequence)
			}
		}

		type tally struct {
			controls int
			detected int
		}
		tallies := map[ValidationKind]*tally{
			ValidationByConstruction: {controls: 0, detected: 0},
			ValidationConfirmed:      {controls: 0, detected: 0},
			ValidationUnreviewed:     {controls: 0, detected: 0},
		}
		offTargetTotal, offTargetFailed := 0, 0

		ids := make([]string, 0, len(set.Items))
		for id := range byID {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			c := byID[id]
			reps := verdicts[id]
			if reps == nil {
				continue
			}
			fv, present := reps[d]
			if !present {
				continue
			}
			if confirmedNo(c, confirmations) {
				continue
			}
			failed[id] = !fv.pass
			if len(fv.sequence) > 1 {
				stability = append(stability, fv.sequence)
			}
			if !targetsDimension(c, d) {
				if !expectsCoFail(c, d) {
					if failed[id] && originalPassed(verdicts, c, d) {
						offTargetFailed++
					}
					offTargetTotal++
				}
				continue
			}
			kind := confirmKind(c, confirmations)
			t := tallies[kind]
			t.controls++
			if failed[id] {
				t.detected++
			}
		}

		for _, kind := range []ValidationKind{ValidationByConstruction, ValidationConfirmed, ValidationUnreviewed} {
			t := tallies[kind]
			s := Sensitivity{Kind: kind, Controls: t.controls, Detected: t.detected}
			if t.controls > 0 {
				s.Rate = float64(t.detected) / float64(t.controls)
			}
			v.Sensitivity = append(v.Sensitivity, s)
		}
		v.Stability = FleissKappa(stability)
		if offTargetTotal > 0 {
			v.OffTarget = float64(offTargetFailed) / float64(offTargetTotal)
		}
		v.OffTargetControls = offTargetTotal
		v.Status = validationStatus(v)
		out = append(out, v)
	}
	return out
}

// modalVerdict is one item's verdict across repeats, with the vote sequence.
type modalVerdict struct {
	pass     bool
	sequence []bool
}

// modalVerdicts reduces every result to one verdict per item and dimension.
func modalVerdicts(results []ControlResult) map[string]map[Dimension]modalVerdict {
	sequences := make(map[string]map[Dimension][]bool)
	for _, r := range results {
		if r.Err != "" {
			continue
		}
		for _, verdict := range r.Judgement.Verdicts {
			if sequences[r.ItemID] == nil {
				sequences[r.ItemID] = make(map[Dimension][]bool)
			}
			sequences[r.ItemID][verdict.Dimension] = append(
				sequences[r.ItemID][verdict.Dimension], verdict.Pass)
		}
	}
	out := make(map[string]map[Dimension]modalVerdict, len(sequences))
	for id, byDim := range sequences {
		out[id] = make(map[Dimension]modalVerdict, len(byDim))
		for d, seq := range byDim {
			passes := 0
			for _, p := range seq {
				if p {
					passes++
				}
			}
			out[id][d] = modalVerdict{pass: passes*2 > len(seq), sequence: seq}
		}
	}
	return out
}

// targetsDimension reports whether a control is aimed at a dimension.
func targetsDimension(c Control, d Dimension) bool {
	for _, t := range c.Targets {
		if t == d {
			return true
		}
	}
	return false
}

// expectsCoFail reports whether a dimension is expected to move with the control's
// target. Those verdicts are neither evidence nor off-target noise.
func expectsCoFail(c Control, d Dimension) bool {
	for _, t := range c.ExpectedCoFail {
		if t == d {
			return true
		}
	}
	return false
}

// confirmedNo reports whether a person rejected a generated control.
func confirmedNo(c Control, confirmations map[string]string) bool {
	return c.Kind == ControlNeedsConfirmation && confirmations[c.ID] == "no"
}

// confirmKind classifies a control by what a person said about it.
func confirmKind(c Control, confirmations map[string]string) ValidationKind {
	if c.Kind == ControlByConstruction {
		return ValidationByConstruction
	}
	if confirmations[c.ID] == "yes" {
		return ValidationConfirmed
	}
	return ValidationUnreviewed
}

// originalPassed reports whether a control's source report passed a dimension.
func originalPassed(verdicts map[string]map[Dimension]modalVerdict, c Control, d Dimension) bool {
	reps, ok := verdicts[c.QuestionID]
	if !ok {
		return false
	}
	fv, ok := reps[d]
	if !ok {
		return false
	}
	return fv.pass
}

// validationStatus names the first reason a dimension is unvalidated, or validates it.
//
// The order is fixed so two runs report the same reason for the same numbers, and
// the reason is a sentence an operator can act on rather than a boolean.
func validationStatus(v DimensionValidation) string {
	byConstruction := sensitivityOf(v, ValidationByConstruction)
	confirmed := sensitivityOf(v, ValidationConfirmed)

	sensitivityMet := false
	switch {
	case byConstruction.Controls >= ValidationMinControls && byConstruction.Rate >= ValidationMinSensitivityByConstruction:
		sensitivityMet = true
	case confirmed.Controls >= ValidationMinControls && confirmed.Rate >= ValidationMinSensitivityConfirmed:
		sensitivityMet = true
	}
	if !sensitivityMet {
		if byConstruction.Controls < ValidationMinControls && confirmed.Controls < ValidationMinControls {
			return fmt.Sprintf("unvalidated: %d by-construction and %d confirmed control(s), need %d",
				byConstruction.Controls, confirmed.Controls, ValidationMinControls)
		}
		return fmt.Sprintf("unvalidated: sensitivity %.2f by construction, %.2f confirmed",
			byConstruction.Rate, confirmed.Rate)
	}
	if !v.Stability.Defined {
		return "unvalidated: no variation across repeats, so stability cannot be measured"
	}
	if v.Stability.Value < ValidationMinStability {
		return fmt.Sprintf("unvalidated: stability kappa %.2f is below %.2f", v.Stability.Value, ValidationMinStability)
	}
	if v.OffTarget > ValidationMaxOffTarget {
		return fmt.Sprintf("unvalidated: off-target rate %.2f is above %.2f", v.OffTarget, ValidationMaxOffTarget)
	}
	return "validated"
}

func BestSensitivity(v DimensionValidation) float64 { return bestSensitivity(v) }

func sensitivityOf(v DimensionValidation, kind ValidationKind) Sensitivity {
	for _, s := range v.Sensitivity {
		if s.Kind == kind {
			return s
		}
	}
	return Sensitivity{Kind: kind}
}

// RenderControls writes the human summary of one label's validation.
func RenderControls(label string, set ControlSet, results ControlResults) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Controls: `%s`\n\n", label)
	fmt.Fprintf(&b, "- Judge: `%s` via `%s`, %d repeat(s)\n", results.Judge.Model, results.Judge.Provider, results.Reps)
	fmt.Fprintf(&b, "- Items: %d original(s), %d control(s)\n", len(set.Originals), len(set.Items))
	fmt.Fprintf(&b, "- Spend: $%.4f\n", results.CostUSD)
	if results.Partial {
		b.WriteString("- **Partial run**: the cost cap stopped it, so some items have fewer repeats.\n")
	}
	b.WriteString("\nA dimension's score is printed only when this table says `validated`.\n\n")
	b.WriteString("| Dimension | Originals pass | Sensitivity (by construction) | Sensitivity (confirmed) | Stability kappa | Off-target | Status |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, v := range sortedValidation(results.Validation) {
		byConstruction := sensitivityOf(v, ValidationByConstruction)
		confirmed := sensitivityOf(v, ValidationConfirmed)
		stability := NoVariation
		if v.Stability.Defined {
			stability = fmt.Sprintf("%.2f", v.Stability.Value)
		}
		fmt.Fprintf(&b, "| %s | %d/%d | %s | %s | %s | %.2f (%d) | %s |\n",
			DimensionLabel(v.Dimension), v.Passed, v.Originals,
			rateCell(byConstruction), rateCell(confirmed), stability, v.OffTarget, v.OffTargetControls, v.Status)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "Thresholds: at least %d controls and sensitivity %.2f by construction (or %.2f confirmed), "+
		"stability kappa %.2f, off-target rate at most %.2f. These are provisional until the operator confirms them.\n\n",
		ValidationMinControls, ValidationMinSensitivityByConstruction,
		ValidationMinSensitivityConfirmed, ValidationMinStability, ValidationMaxOffTarget)
	b.WriteString(writeControlOriginals(set, results))
	return b.String()
}

// rateCell renders one sensitivity row, saying "none" rather than 0.00 when the
// dimension had no controls of that class: a zero rate with no controls is the
// absence of evidence, not a failed detection.
func rateCell(s Sensitivity) string {
	if s.Controls == 0 {
		return "none"
	}
	return fmt.Sprintf("%.2f (%d/%d)", s.Rate, s.Detected, s.Controls)
}

// writeControlOriginals breaks the originals down by source report, because a
// control set whose originals fail is measuring the reports rather than the judge.
func writeControlOriginals(set ControlSet, results ControlResults) string {
	if len(set.Originals) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Originals by report\n\n")
	b.WriteString("| Report | Originals | Failing dimensions |\n| --- | --- | --- |\n")
	perReport := make(map[string][]Answer, len(set.SourceReports))
	for _, a := range set.Originals {
		perReport[a.QuestionID] = append(perReport[a.QuestionID], a)
	}
	ids := make([]string, 0, len(perReport))
	for id := range perReport {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		failing := make([]string, 0, 4)
		seen := make(map[Dimension]bool, 4)
		for _, r := range results.Results {
			if r.ItemID != id {
				continue
			}
			for _, v := range r.Judgement.Verdicts {
				if v.Pass || seen[v.Dimension] {
					continue
				}
				seen[v.Dimension] = true
				failing = append(failing, DimensionLabel(v.Dimension))
			}
		}
		cell := "none"
		if len(failing) > 0 {
			cell = strings.Join(failing, ", ")
		}
		fmt.Fprintf(&b, "| %s | %d | %s |\n", id, len(perReport[id]), cell)
	}
	return b.String()
}

func RenderControlComparison(aLabel string, a ControlResults, bLabel string, b ControlResults) string {
	var out strings.Builder
	fmt.Fprintf(&out, "# Controls comparison: `%s` → `%s`\n\n", aLabel, bLabel)
	if drift := a.Judge.Incomparable(b.Judge); drift != "" {
		fmt.Fprintf(&out, "**Instrument differs: %s.** These two labels are not a before-and-after: "+
			"each figure below is a different measurement, so a rise or fall between them is not "+
			"evidence about the rubric. Re-measure one of them with the other's instrument before "+
			"drawing a conclusion.\n\n", drift)
	}
	out.WriteString("| Dimension | Sensitivity | Stability | Off-target | Status |\n")
	out.WriteString("| --- | --- | --- | --- | --- |\n")
	byDim := make(map[Dimension]DimensionValidation, len(b.Validation))
	for _, v := range b.Validation {
		byDim[v.Dimension] = v
	}
	for _, before := range sortedValidation(a.Validation) {
		after, ok := byDim[before.Dimension]
		if !ok {
			fmt.Fprintf(&out, "| %s | %.2f → (absent) | — | — | — |\n",
				DimensionLabel(before.Dimension), bestSensitivity(before))
			continue
		}
		fmt.Fprintf(&out, "| %s | %.2f → %.2f | %s → %s | %.2f → %.2f | %s |\n",
			DimensionLabel(before.Dimension),
			bestSensitivity(before), bestSensitivity(after),
			kappaText(before.Stability), kappaText(after.Stability),
			before.OffTarget, after.OffTarget, after.Status)
	}
	out.WriteString("\nSensitivity is the by-construction rate where the dimension has such controls, " +
		"and the confirmed rate otherwise: the two are not interchangeable, so this column reads " +
		"the available evidence in that order.\n")
	out.WriteString("\n**Originals that newly fail are not a reason to revert.** Each is a candidate real " +
		"fault and needs a person to read the quote and the note before it is called one.\n")
	return out.String()
}

// bestSensitivity reads by-construction evidence first, then confirmed.
func bestSensitivity(v DimensionValidation) float64 {
	if s := sensitivityOf(v, ValidationByConstruction); s.Controls > 0 {
		return s.Rate
	}
	return sensitivityOf(v, ValidationConfirmed).Rate
}

func kappaText(k Kappa) string {
	if !k.Defined {
		return "n/a"
	}
	return fmt.Sprintf("%.2f", k.Value)
}

// sortedValidation orders dimensions in report order, so two renders agree.
func sortedValidation(vs []DimensionValidation) []DimensionValidation {
	out := append([]DimensionValidation(nil), vs...)
	sort.Slice(out, func(i, j int) bool {
		ri, rj := dimensionRank(out[i].Dimension), dimensionRank(out[j].Dimension)
		if ri != rj {
			return ri < rj
		}
		return out[i].Dimension < out[j].Dimension
	})
	return out
}
