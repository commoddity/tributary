// The dedicated reading call.
//
// One dimension per call, in a fixed order. The reason is measurable: asking a model
// for one overall verdict on a long report correlates poorly with what a person says,
// while asking a sequence of finer, independent questions does not. The cost is three
// calls where there was one, which is why this step is measured against the baseline
// rather than assumed to help.
package evals

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/commoddity/tributary/backend/model"
)

// readingDimensionDescription says what one reading dimension asks, in the terms the
// checks use rather than as a virtue.
var readingDimensionDescription = map[Dimension]string{
	DimDialecticalStructure: "whether the report builds relations between claims and surfaces the " +
		"tensions in its sources for the reader, without settling them",
	DimAnalyticDepth: "whether the report traces the reasoning its sources give, how and why, rather " +
		"than naming conclusions; any step of its own is marked as its own",
	DimSenseAccuracy: "whether technical or contested terms keep the sense the cited work gives them, " +
		"with different senses kept apart",
}

// JudgeReading scores one reading dimension in its own call.
//
// The reply is validated exactly as the combined call validated it: every check the
// catalogue asks must appear once, a present check must quote the answer, and the
// level is then computed in code. A malformed reply is retried once, and a failure
// after the retry is returned as an error rather than scored as a pass.
func (r *Runner) JudgeReading(ctx context.Context, q Question, a Answer, d Dimension) (Verdict, model.Usage, error) {
	tmpl, err := r.opts.Prompts.Text("eval_reading.prompt")
	if err != nil {
		return Verdict{}, model.Usage{}, err
	}
	checks := ReadingChecksFor(q, d)
	if len(checks) == 0 {
		return Verdict{}, model.Usage{}, fmt.Errorf("evals: no reading checks are defined for %q", d)
	}
	body := strings.ReplaceAll(tmpl, "{{dimension}}", DimensionLabel(d))
	body = strings.ReplaceAll(body, "{{dimension_id}}", string(d))
	body = strings.ReplaceAll(body, "{{dimension_description}}", readingDimensionDescription[d])
	body = strings.ReplaceAll(body, "{{checks}}", ReadingCheckBlock(checks))
	body = strings.ReplaceAll(body, "{{question}}", q.Question)
	body = strings.ReplaceAll(body, "{{targets}}", TargetsBlock(q))
	body = strings.ReplaceAll(body, "{{passages}}", FormatPassages(a.Passages))
	body = strings.ReplaceAll(body, "{{answer}}", a.Text)

	req := model.GenerateRequest{
		Role:     r.judgeRole(),
		Messages: []model.Message{{Role: "user", Content: body}},
		Extra:    map[string]any{"prompt_version": judgeVersion(r.opts.Prompts, "eval_reading.prompt")},
	}

	var usage model.Usage
	var lastErr error
	for attempt := 1; attempt <= maxJudgeAttempts; attempt++ {
		resp, gerr := r.opts.Chain.Generate(ctx, req)
		usage = usageSum(usage, resp.Usage)
		if gerr != nil {
			return Verdict{}, usage, fmt.Errorf("evals: reading judge call for %q: %w", d, gerr)
		}
		v, perr := parseReadingVerdict(resp.Text, d, checks)
		if perr == nil {
			level, verified, unverified, untargeted := ScoreReading(checks, v.Checks, a.Text)
			v.Level = level
			v.Pass = level == 3
			v.Checks = verified
			v.UnverifiedQuotes = unverified
			v.Untargeted = untargeted
			return v, usage, nil
		}
		lastErr = perr
		if !ShouldRetryJudgement(req, perr) {
			break
		}
		r.log().Warn("eval_reading_retry",
			slog.String("question", q.ID), slog.String("dimension", string(d)),
			slog.Int("attempt", attempt), slog.String("error_class", perr.Error()))
	}
	return Verdict{}, usage, lastErr
}

// judgeReadingDimensions runs one call per reading dimension, in AllDimensions order,
// and returns their verdicts for appending after the main call's.
//
// only restricts which dimensions are called, so a run that measures one dimension
// pays for one call rather than three.
//
// A call that fails after its retry returns the error: an answer whose reading
// dimension could not be scored is recorded as a judge error, never silently scored,
// because a missing verdict would read as "no finding" rather than "no measurement".
func (r *Runner) judgeReadingDimensions(
	ctx context.Context, q Question, a Answer, only []Dimension,
) ([]Verdict, model.Usage, error) {
	var verdicts []Verdict
	var usage model.Usage
	for _, d := range readingDimensionsToJudge(q, only) {
		v, u, err := r.JudgeReading(ctx, q, a, d)
		usage = usageSum(usage, u)
		if err != nil {
			return verdicts, usage, err
		}
		verdicts = append(verdicts, v)
	}
	return verdicts, usage, nil
}

// parseReadingVerdict decodes one dimension's reply and enforces its contract.
func parseReadingVerdict(raw string, d Dimension, checks []ReadingCheck) (Verdict, error) {
	var reply struct {
		Dimension string        `json:"dimension"`
		Checks    []CheckResult `json:"checks"`
		Note      string        `json:"note"`
	}
	trimmed := stripFence(strings.TrimSpace(raw))
	if err := json.Unmarshal([]byte(trimmed), &reply); err != nil {
		return Verdict{}, fmt.Errorf("evals: reading judge returned invalid json: %w", err)
	}
	// A reply naming another dimension is a broken call, not a verdict to attribute to
	// this one: attributing it would score the wrong construct.
	if strings.TrimSpace(reply.Dimension) != "" && reply.Dimension != string(d) {
		return Verdict{}, fmt.Errorf("evals: judge scored %q when asked for %q", reply.Dimension, d)
	}
	v := Verdict{Dimension: d, Checks: reply.Checks, Note: strings.TrimSpace(reply.Note)}
	return checkReadingVerdict(v, checks)
}
