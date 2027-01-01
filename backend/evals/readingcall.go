// The dedicated reading call.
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
func (r *Runner) JudgeReading(ctx context.Context, q Question, a Answer, d Dimension) (Verdict, model.Usage, error) {
	return r.JudgeReadingWithSeed(ctx, q, a, d, judgeSeed)
}

// JudgeReadingWithSeed scores one reading dimension with an explicit judge seed.
func (r *Runner) JudgeReadingWithSeed(ctx context.Context, q Question, a Answer, d Dimension, seed int64) (Verdict, model.Usage, error) {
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
	targets := TargetsBlock(q)
	if d == DimSenseAccuracy {
		targets = SenseTargetsBlock(q)
	}
	body = strings.ReplaceAll(body, "{{targets}}", targets)
	body = strings.ReplaceAll(body, "{{passages}}", FormatPassages(a.Passages))
	body = strings.ReplaceAll(body, "{{answer}}", a.Text)

	req := judgeRequestWithSeed(r.judgeRole(), body, judgeVersion(r.opts.Prompts, "eval_reading.prompt"), seed)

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
			slog.Int("attempt", attempt), slog.String("error_class", perr.Error()),
			slog.String("reply", truncateForLog(resp.Text)))
	}
	return Verdict{}, usage, lastErr
}

func (r *Runner) judgeReadingDimensions(
	ctx context.Context, q Question, a Answer, only []Dimension,
) ([]Verdict, model.Usage, error) {
	var verdicts []Verdict
	var usage model.Usage
	for _, d := range readingDimensionsToJudge(q, only) {
		v, u, err := r.judgeReadingVotes(ctx, q, a, d, r.votes())
		usage = usageSum(usage, u)
		if err != nil {
			verdicts = append(verdicts, Verdict{
				Dimension: d,
				Pass:      false,
				Note:      "not scored: " + err.Error(),
			})
			continue
		}
		verdicts = append(verdicts, v)
	}
	return verdicts, usage, nil
}

func (r *Runner) votes() int {
	if r.opts.JudgeVotes <= 1 {
		return 1
	}
	return r.opts.JudgeVotes
}

func (r *Runner) judgeReadingVotes(
	ctx context.Context, q Question, a Answer, d Dimension, votes int,
) (Verdict, model.Usage, error) {
	if votes <= 1 {
		return r.JudgeReading(ctx, q, a, d)
	}
	var all []Verdict
	var usage model.Usage
	var errs []string
	for i := 0; i < votes; i++ {
		v, u, err := r.JudgeReadingWithSeed(ctx, q, a, d, voteSeed(i))
		usage = usageSum(usage, u)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		all = append(all, v)
	}
	if len(all) == 0 {
		return Verdict{}, usage, fmt.Errorf("evals: reading judge failed on all %d votes for %q: %s",
			votes, d, strings.Join(errs, "; "))
	}
	return majorityVerdict(all), usage, nil
}

func majorityVerdict(votes []Verdict) Verdict {
	if len(votes) == 1 {
		return votes[0]
	}
	passed := 0
	for _, v := range votes {
		if v.Pass {
			passed++
		}
	}
	if passed*2 == len(votes) {
		return votes[0]
	}
	wantPass := passed*2 > len(votes)
	for _, v := range votes {
		if v.Pass == wantPass {
			return v
		}
	}
	return votes[0]
}

// ParseReadingVerdictFor decodes one reading dimension's reply, for a caller that
// supplies the checks itself.
func ParseReadingVerdictFor(raw string, d Dimension, checks []ReadingCheck) (Verdict, error) {
	return parseReadingVerdict(raw, d, checks)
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
	if strings.TrimSpace(reply.Dimension) != "" && reply.Dimension != string(d) {
		return Verdict{}, fmt.Errorf("evals: judge scored %q when asked for %q", reply.Dimension, d)
	}
	v := Verdict{Dimension: d, Checks: reply.Checks, Note: strings.TrimSpace(reply.Note)}
	if v.Note == "" {
		v.Note = reasonsFromChecks(reply.Checks)
	}
	v, err := checkReadingVerdict(v, checks)
	if err != nil {
		return Verdict{}, err
	}
	if !hasQuotedEvidence(v.Note) {
		var quoted bool
		for _, c := range v.Checks {
			if hasQuotedEvidence(c.Note) {
				quoted = true
				break
			}
		}
		if !quoted {
			return Verdict{}, fmt.Errorf("evals: reading judge note for %q quotes no evidence: %q",
				d, v.Note)
		}
	}
	return v, nil
}

func hasQuotedEvidence(note string) bool {
	for _, pair := range [][2]string{{"\"", "\""}, {"“", "”"}} {
		rest := note
		for {
			i := strings.Index(rest, pair[0])
			if i < 0 {
				break
			}
			after := rest[i+len(pair[0]):]
			j := strings.Index(after, pair[1])
			if j > 0 {
				return true
			}
			rest = after
		}
	}
	return false
}

func reasonsFromChecks(checks []CheckResult) string {
	var parts []string
	for _, c := range checks {
		note := strings.TrimSpace(c.Note)
		if note == "" {
			continue
		}
		parts = append(parts, c.ID+": "+note)
	}
	return strings.Join(parts, "; ")
}

func truncateForLog(s string) string {
	const limit = 600
	s = strings.TrimSpace(s)
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "…"
}
