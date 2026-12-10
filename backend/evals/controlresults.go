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
	"sync"
	"time"

	"github.com/commoddity/tributary/backend/model"
	"golang.org/x/sync/errgroup"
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
	// Dimensions restricts the reading calls to these dimensions. Empty means every
	// reading dimension the question is scored on.
	//
	// It exists because a reading call is now one call per dimension: judging all three
	// costs four calls per item, and a run that only needs to know whether analytic
	// depth can fail should pay for one. The main call is unavoidable — it answers the
	// other dimensions at once — so this halves the bill at best.
	Dimensions []Dimension
	// SamplePerDimension keeps at most this many usable controls for each dimension a
	// control targets, in id order, so a run can measure a dimension without judging
	// every control built for it.
	//
	// The validation threshold is five controls, and a corpus can produce dozens: the
	// stored set has 28 for analytic depth alone. Seven is enough for a stable figure
	// and a quarter of the bill. Zero keeps every control.
	SamplePerDimension int
	// MaxCost stops the run once spend reaches it. Zero means no cap, which the CLI
	// refuses; the library allows it so a test can run without one.
	MaxCost float64
	// Concurrency is how many items are judged at once. One means sequential.
	//
	// The provider limit already permits several in flight, and a measured run took
	// 69s per call with everything serialised: 312 calls spent six hours fifty
	// minutes waiting. Judging is I/O-bound, so a handful of calls at once is nearly
	// free in tokens and cuts the wall clock nearly proportionally.
	Concurrency int
	// PerCallEstimate is what one call is expected to cost, used only to hold the cap
	// while calls are in flight. Without it a cap of $2 with four slots launches all
	// four before any settles and spends $5: the check can only see work that has
	// already finished. Zero falls back to checking settled spend alone, which is
	// correct for a serial run.
	PerCallEstimate float64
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
//
// Items within one repeat are judged concurrently, and the results are sorted by
// (rep, item id) before returning. Two runs of the same controls therefore produce
// byte-identical files whatever order the calls complete in, which is what makes a
// stored label a measurement rather than a transcript.
func JudgeControlRun(ctx context.Context, r *Runner, req ControlJudgeRequest) (ControlResults, error) {
	reps := req.Reps
	if reps < 1 {
		reps = 1
	}
	// Timed from a monotonic instant, because RFC3339 timestamps are second-precision
	// and a fast run would then measure zero seconds per call.
	began := Now()
	out := ControlResults{
		Label:      req.Label,
		Reps:       reps,
		Thresholds: validationThresholds(),
		StartedAt:  began.UTC().Format(time.RFC3339),
	}
	out.Judge = JudgeRecord{Role: string(r.judgeRole()), PromptVersions: r.promptVersions()}
	out.ControlsDigest = ControlSetDigest(req.Set)
	items := controlItems(req.Set)
	items = filterToDimensions(req.Set, items, req.Dimensions)
	if req.SamplePerDimension > 0 {
		items = sampleItems(req.Set, items, req.SamplePerDimension)
	}
	total := reps * len(items)
	byID := make(map[string]Question, len(req.Set.Questions))
	for _, q := range req.Set.Questions {
		byID[q.ID] = q
	}

	var (
		mu      sync.Mutex
		results []ControlResult
		spent   float64
		// inFlight is how many calls have been launched and not yet settled. The cap
		// counts them at the per-call estimate, because a check that could only see
		// finished work would admit a whole slate of concurrent calls past the cap.
		inFlight int
		done     int
		skipped  int
	)
	concurrency := req.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}
	for rep := 1; rep <= reps; rep++ {
		g, gctx := errgroup.WithContext(ctx)
		// One repeat at a time, so the partial-run property holds: a cap that stops
		// the run still leaves every item covered in the repeats that ran.
		g.SetLimit(concurrency)
		for _, item := range items {
			if ctx.Err() != nil {
				break
			}
			mu.Lock()
			projected := spent + float64(inFlight)*req.PerCallEstimate
			overCap := req.MaxCost > 0 && projected >= req.MaxCost
			if !overCap {
				inFlight++
			} else {
				// Partial means an item was not judged at all.
				skipped++
			}
			mu.Unlock()
			if overCap {
				continue
			}
			g.Go(func() error {
				defer func() {
					mu.Lock()
					inFlight--
					mu.Unlock()
				}()
				if gctx.Err() != nil {
					return nil
				}
				q, ok := byID[item.QuestionID]
				if !ok {
					mu.Lock()
					results = append(results, ControlResult{
						ItemID: item.ID, Rep: rep,
						Err: fmt.Sprintf("no question %q in the control set", item.QuestionID),
					})
					done++
					mu.Unlock()
					return nil
				}
				scored := r.JudgeAnswerWith(gctx, q, item.Answer, JudgeOptions{
					ReadingDimensions: req.Dimensions,
				})
				cost := Cost(scored, req.Prices)
				res := ControlResult{
					ItemID:     item.ID,
					Rep:        rep,
					Judgement:  scored.Judgement,
					JudgeUsage: scored.JudgeCost,
					Err:        scored.Err,
				}
				mu.Lock()
				spent += cost
				results = append(results, res)
				if out.Judge.Provider == "" && out.Judge.Model == "" {
					out.Judge.Provider, out.Judge.Model = scored.JudgeProvider, scored.JudgeModel
				}
				done++
				n := done
				mu.Unlock()
				if req.Log != nil {
					req.Log.Info("eval_controls_item_done",
						slog.String("item", item.ID), slog.Int("rep", rep),
						slog.Float64("cost_usd", cost), slog.String("error_class", scored.Err))
				}
				if req.OnItem != nil {
					req.OnItem(n, total, item.ID, cost)
				}
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return out, err
		}
	}
	out.Results = results
	// Sorted so two runs of the same controls marshal identically, whatever order the
	// concurrent calls finished in.
	sort.SliceStable(out.Results, func(i, j int) bool {
		if out.Results[i].Rep != out.Results[j].Rep {
			return out.Results[i].Rep < out.Results[j].Rep
		}
		return out.Results[i].ItemID < out.Results[j].ItemID
	})
	out.CostUSD = spent
	// Partial means an item was not judged at all, so a reader knows the file covers
	// less than the set did.
	out.Partial = skipped > 0
	out.Validation = SummariseControls(req.Set, out.Results, nil)
	out.EndedAt = Now().UTC().Format(time.RFC3339)
	// The measured per-call time, so the next run is priced in hours as well as
	// dollars. A cost estimate is not a time estimate.
	if n := len(out.Results); n > 0 {
		out.SecondsPerCall = Now().Sub(began).Seconds() / float64(n)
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

// SampledItemCount is how many items a run will judge with the given sampling, so the
// estimate and the run agree about the bill. A discrepancy between them would be the
// same class of mistake as reading a cost estimate as a time estimate.
func SampledItemCount(set ControlSet, samplePerDimension int, only []Dimension) int {
	items := controlItems(set)
	items = filterToDimensions(set, items, only)
	if samplePerDimension > 0 {
		items = sampleItems(set, items, samplePerDimension)
	}
	return len(items)
}

// filterToDimensions drops controls aimed at dimensions this run is not measuring.
//
// Judging a sense-accuracy control while measuring only analytic depth does produce an
// analytic-depth verdict on it, but that is off-target evidence for a dimension already
// covered by its own controls: it triples the item count to learn nothing new.
func filterToDimensions(set ControlSet, items []judgedItem, only []Dimension) []judgedItem {
	if len(only) == 0 {
		return items
	}
	wanted := make(map[Dimension]bool, len(only))
	for _, d := range only {
		wanted[d] = true
	}
	byID := make(map[string]Control, len(set.Items))
	for _, c := range set.Items {
		byID[c.ID] = c
	}
	out := make([]judgedItem, 0, len(items))
	for _, item := range items {
		c, isControl := byID[item.ID]
		if !isControl {
			// An original is always judged: it is the baseline the controls are read
			// against.
			out = append(out, item)
			continue
		}
		for _, d := range c.Targets {
			if wanted[d] {
				out = append(out, item)
				break
			}
		}
	}
	return out
}

// sampleItems keeps the originals and at most n controls per dimension, in id order.
//
// The validation threshold is five controls and a corpus can produce dozens: the stored
// set has 28 for analytic depth alone. Seven is enough for a stable figure and a quarter
// of the bill. Id order rather than a random sample, so two runs of the same controls
// judge the same items and the label stays reproducible.
func sampleItems(set ControlSet, items []judgedItem, n int) []judgedItem {
	byID := make(map[string]Control, len(set.Items))
	for _, c := range set.Items {
		byID[c.ID] = c
	}
	kept := make(map[Dimension]int, len(readingDimensions)+4)
	out := make([]judgedItem, 0, len(items))
	for _, item := range items {
		c, isControl := byID[item.ID]
		if !isControl {
			// An original is always judged: it is the baseline the controls are read
			// against, and dropping one would make an item's verdict uninterpretable.
			out = append(out, item)
			continue
		}
		if len(c.Targets) == 0 {
			out = append(out, item)
			continue
		}
		// A control counts against every dimension it targets, so the cap is per
		// dimension rather than per control.
		over := false
		for _, d := range c.Targets {
			if kept[d] >= n {
				over = true
				break
			}
		}
		if over {
			continue
		}
		for _, d := range c.Targets {
			kept[d]++
		}
		out = append(out, item)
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

// UntargetedReadingDimensions lists the reading dimensions this run would measure
// with no question-specific target behind them.
//
// It exists because a control set built from a stored report carries the questions
// that report recorded, and a report written before targets existed records none. The
// run then measures the untargeted half of each dimension — the faults, not the
// requirements — and reports it as a figure. That is the same class of error as a
// stale prompt version: the measurement looks valid and answers a smaller question
// than the operator asked.
func (c ControlSet) UntargetedReadingDimensions(dims []Dimension) []Dimension {
	if len(dims) == 0 {
		dims = readingDimensions
	}
	hasTarget := make(map[Dimension]bool, len(dims))
	for _, q := range c.Questions {
		if q.Targets == nil {
			continue
		}
		for _, d := range dims {
			switch d {
			case DimDialecticalStructure:
				if len(q.Targets.Tensions) > 0 {
					hasTarget[d] = true
				}
			case DimAnalyticDepth:
				if len(q.Targets.Mechanisms) > 0 {
					hasTarget[d] = true
				}
			case DimSenseAccuracy:
				if len(q.Targets.Senses) > 0 {
					hasTarget[d] = true
				}
			}
		}
	}
	var out []Dimension
	for _, d := range dims {
		if !hasTarget[d] {
			out = append(out, d)
		}
	}
	return out
}
