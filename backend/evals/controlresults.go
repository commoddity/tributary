// Judged control results on disk.
//
// A label is one measurement: the same controls, the same judge, judged the same
// number of times. Keeping each label in its own directory is what makes a
// before-and-after comparison a file operation rather than a recollection.
package evals

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/model"
)

// ResultsFile is the judged results file inside a label directory.
const ResultsFile = "controls-judged.json"

// SummaryFile is the rendered human summary inside a label directory.
const SummaryFile = "controls.md"

// labelDir joins a controls directory with a label, refusing a label that would
// escape it. A label is a plain step name, never a path.
func labelDir(dir, label string) (string, error) {
	clean := strings.TrimSpace(label)
	if clean == "" {
		return "", fmt.Errorf("evals: a label is required")
	}
	if strings.ContainsAny(clean, `/\`) || clean == "." || clean == ".." {
		return "", fmt.Errorf("evals: label %q is not a plain name", label)
	}
	return filepath.Join(dir, clean), nil
}

// ControlJudgeRequest describes one judged controls run.
type ControlJudgeRequest struct {
	Set    ControlSet
	Label  string
	Reps   int
	Prices model.PriceTable
	// MaxCost stops the run once spend reaches it. Zero means no cap, which the CLI
	// refuses; the library allows it so a test can run without one.
	MaxCost float64
	// OnItem is called after each item is judged, for progress.
	OnItem func(done, total int, itemID string, cost float64)
	// Log receives one line per item, so a long run is not silent.
	Log *slog.Logger
}

// JudgeControlRun judges every original and control, repeating each `Reps` times.
//
// Repeats run in the outer loop, as `eval judge-agreement` does, so a run the cap
// stops still covers every item at least once. That matters because a partial run's
// sensitivity is still readable, while a run that stopped halfway through the item
// list would silently cover one dimension and not another.
func JudgeControlRun(ctx context.Context, r *Runner, req ControlJudgeRequest) (ControlResults, error) {
	reps := req.Reps
	if reps < 1 {
		reps = 1
	}
	out := ControlResults{
		Label:      req.Label,
		Reps:       reps,
		Thresholds: validationThresholds(),
		StartedAt:  Now().UTC().Format(time.RFC3339),
	}
	out.Judge = JudgeRecord{Role: string(r.judgeRole()), PromptVersions: r.promptVersions()}
	total := reps * (len(req.Set.Originals) + len(req.Set.Items))
	done := 0
	byID := make(map[string]Question, len(req.Set.Questions))
	for _, q := range req.Set.Questions {
		byID[q.ID] = q
	}

	for rep := 1; rep <= reps; rep++ {
		for _, item := range controlItems(req.Set) {
			if err := ctx.Err(); err != nil {
				return out, err
			}
			if req.MaxCost > 0 && out.CostUSD >= req.MaxCost {
				out.Partial = true
				continue
			}
			q, ok := byID[item.QuestionID]
			if !ok {
				out.Results = append(out.Results, ControlResult{
					ItemID: item.ID, Rep: rep,
					Err: fmt.Sprintf("no question %q in the control set", item.QuestionID),
				})
				done++
				continue
			}
			scored := r.JudgeAnswer(ctx, q, item.Answer, false)
			cost := Cost(scored, req.Prices)
			out.CostUSD += cost
			// The judge is named by the answer that was judged, because a failover
			// hop can answer and the record must name the model that billed.
			if out.Judge.Provider == "" && out.Judge.Model == "" {
				out.Judge.Provider, out.Judge.Model = scored.JudgeProvider, scored.JudgeModel
			}
			res := ControlResult{
				ItemID:     item.ID,
				Rep:        rep,
				Judgement:  scored.Judgement,
				JudgeUsage: scored.JudgeCost,
				Err:        scored.Err,
			}
			out.Results = append(out.Results, res)
			done++
			if req.Log != nil {
				req.Log.Info("eval_controls_item_done",
					slog.String("item", item.ID), slog.Int("rep", rep),
					slog.Float64("cost_usd", cost), slog.String("error_class", scored.Err))
			}
			if req.OnItem != nil {
				req.OnItem(done, total, item.ID, cost)
			}
		}
	}
	out.Validation = SummariseControls(req.Set, out.Results, nil)
	out.EndedAt = Now().UTC().Format(time.RFC3339)
	// The measured per-call time, so the next run is priced in hours as well as
	// dollars. A cost estimate is not a time estimate.
	if n := len(out.Results); n > 0 {
		if started, err := time.Parse(time.RFC3339, out.StartedAt); err == nil {
			if ended, err := time.Parse(time.RFC3339, out.EndedAt); err == nil {
				out.SecondsPerCall = ended.Sub(started).Seconds() / float64(n)
			}
		}
	}
	return out, nil
}

// judgedItem is one thing to judge: an original or a control.
type judgedItem struct {
	ID         string
	QuestionID string
	Answer     Answer
}

// controlItems lists the originals then the controls, in id order, so two runs judge
// the same items in the same sequence.
func controlItems(set ControlSet) []judgedItem {
	out := make([]judgedItem, 0, len(set.Originals)+len(set.Items))
	for _, a := range set.Originals {
		out = append(out, judgedItem{ID: a.QuestionID, QuestionID: a.QuestionID, Answer: a})
	}
	ids := make([]string, 0, len(set.Items))
	byID := make(map[string]Control, len(set.Items))
	for _, c := range set.Items {
		if c.Answer == nil || c.SkippedReason != "" {
			continue
		}
		ids = append(ids, c.ID)
		byID[c.ID] = c
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := byID[id]
		out = append(out, judgedItem{ID: c.ID, QuestionID: c.QuestionID, Answer: *c.Answer})
	}
	return out
}

// validationThresholds renders the constants a summary prints, so a stored result
// records what it was judged against.
func validationThresholds() map[string]float64 {
	return map[string]float64{
		"min_controls":                    ValidationMinControls,
		"min_sensitivity_by_construction": ValidationMinSensitivityByConstruction,
		"min_sensitivity_confirmed":       ValidationMinSensitivityConfirmed,
		"min_stability_kappa":             ValidationMinStability,
		"max_off_target":                  ValidationMaxOffTarget,
	}
}

// WriteControlResults writes one label's results and rendered summary.
//
// The summary is written from the same values as the JSON so a reader cannot see a
// table that disagrees with the file beside it.
func WriteControlResults(dir, label string, set ControlSet, results ControlResults) error {
	target, err := labelDir(dir, label)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return fmt.Errorf("evals: create label dir: %w", err)
	}
	raw, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("evals: encode results: %w", err)
	}
	if err := os.WriteFile(filepath.Join(target, ResultsFile), append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("evals: write %s: %w", ResultsFile, err)
	}
	doc := RenderControls(label, set, results)
	if err := os.WriteFile(filepath.Join(target, SummaryFile), []byte(doc), 0o644); err != nil {
		return fmt.Errorf("evals: write %s: %w", SummaryFile, err)
	}
	return nil
}

// ReadControlResults reads one label's results.
func ReadControlResults(dir, label string) (ControlResults, error) {
	target, err := labelDir(dir, label)
	if err != nil {
		return ControlResults{}, err
	}
	raw, err := os.ReadFile(filepath.Join(target, ResultsFile))
	if err != nil {
		return ControlResults{}, fmt.Errorf("evals: read %s: %w", ResultsFile, err)
	}
	var out ControlResults
	if err := json.Unmarshal(raw, &out); err != nil {
		return ControlResults{}, fmt.Errorf("evals: parse %s: %w", ResultsFile, err)
	}
	return out, nil
}

// ApplySetOverride replaces question metadata from the named set files.
//
// Targets and notes are the standard a judge reads, and they change between phases
// while the control files stay put. Overriding at judge time is what lets a later
// phase measure the new standard against the same stored controls. An id the set
// files do not mention keeps what the control set recorded, and a warning names it
// so an operator can see the override was partial.
func ApplySetOverride(set ControlSet, sets []Set) (ControlSet, []string) {
	if len(sets) == 0 {
		return set, nil
	}
	byID := make(map[string]Question, len(set.Questions))
	for _, s := range sets {
		for _, q := range s.Questions {
			byID[q.ID] = q
		}
	}
	out := set
	out.Questions = make([]Question, 0, len(set.Questions))
	var missing []string
	for _, q := range set.Questions {
		if fresh, ok := byID[q.ID]; ok {
			out.Questions = append(out.Questions, fresh)
			continue
		}
		missing = append(missing, q.ID)
		out.Questions = append(out.Questions, q)
	}
	return out, missing
}
