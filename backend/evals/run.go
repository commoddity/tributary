package evals

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/model"
	internprompts "github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

// Answer is one question's result: what the system said, what it was given, and
// what the judge made of it.
type Answer struct {
	QuestionID string    `json:"question_id"`
	Kind       Kind      `json:"kind"`
	Question   string    `json:"question"`
	Text       string    `json:"text"`
	Passages   []Passage `json:"passages"`
	Judgement  Judgement `json:"judgement"`
	// Attribution is the raw count behind the citation-mechanics verdict: markers
	// that open a sentence, and vague subjects standing in for a named work.
	// The verdict is what the report scores; the map is the count a later run
	// can recompute without calling the judge again.
	Attribution map[string]int `json:"attribution_issues,omitempty"`
	// Usage is what the answer cost, so a report can state its own price.
	Usage     model.Usage `json:"usage"`
	Provider  string      `json:"provider"`
	Model     string      `json:"model"`
	JudgeCost model.Usage `json:"judge_usage"`
	// JudgeProvider and JudgeModel name what judged the answer. A research answer
	// has no provider or model of its own, so without these the judge bill prices
	// at nothing and the cap cannot see it.
	JudgeProvider string `json:"judge_provider,omitempty"`
	JudgeModel    string `json:"judge_model,omitempty"`
	// JudgementAttempts is how many judge calls this answer took. A malformed
	// reply is retried once, so two means the judge failed first time.
	JudgementAttempts int `json:"judgement_attempts,omitempty"`
	// Ungrounded lists specifics the answer asserted that none of its supplied passages
	// contain: names, headlines and figures. The failure it catches is reproduction from
	// the model's memory of published text, which is accurate and reads as sourced, so a
	// quote check cannot see it — nothing is quoted.
	Ungrounded []clarify.Ungrounded `json:"ungrounded,omitempty"`
	// Claims is the per-claim check: each claim either has a passage sentence quoted in
	// its support — verified in code — or is reported as unsupported.
	Claims *ClaimReport `json:"claims,omitempty"`
	// Report is the finished research report this answer was judged from, when the answer came
	// from a research job rather than an engine call.
	//
	// It is kept because a score says a report satisfied a rubric and does not say whether a
	// reader would find it useful. Without the report itself the run cannot produce anything a
	// person can read, and the only evidence about usefulness stays a number produced by a model.
	Report *report.Report `json:"report,omitempty"`
	Err    string         `json:"error,omitempty"`
}

// Passage is the evaluation-side view of one supplied passage, keeping only what
// the judge reads. Text is included in full: the judge is asked whether a claim
// matches a passage's argument, which cannot be answered from a quote.
type Passage struct {
	Number int `json:"n"`
	// DocumentID identifies which document this passage came from, so a judged run
	// can also report whether the gold was retrieved. Without it a low judged score
	// cannot be attributed to retrieval or to generation, and those need different
	// fixes.
	DocumentID  int64    `json:"document_id,omitempty"`
	Title       string   `json:"title"`
	Authors     []string `json:"authors,omitempty"`
	Kind        string   `json:"kind,omitempty"`
	SourceName  string   `json:"source_name,omitempty"`
	PublishedAt string   `json:"published_at,omitempty"`
	Section     []string `json:"section,omitempty"`
	Truncated   bool     `json:"truncated,omitempty"`
	// DeepLink is the URL a reader follows to reach this passage in its work. It is counted
	// separately from the section path because a citation can be locatable by link without
	// naming a chapter, and the two failures need different fixes.
	DeepLink string `json:"deep_link,omitempty"`
	Text     string `json:"text"`
}

// Options describes one run.
type Options struct {
	Set       Set
	Engine    *clarify.Engine
	Chain     *model.Chain
	Prompts   internprompts.Loader
	Log       *slog.Logger
	Prices    model.PriceTable
	MaxCost   USD
	JudgeRole model.Role
	// OnQuestion is called after each question finishes, with a one-based index.
	// A run over a real corpus takes minutes, so the caller needs progress it can
	// print rather than a silent wait.
	OnQuestion func(done, total int, a Answer)
	// DryRun reports the planned calls and their estimated cost without making
	// any model call.
	DryRun bool
	// Baseline selects what answers a question. Empty means Tributary's grounded
	// chat path. BaselinePlainLLM answers with no retrieval at all and is judged on
	// UngroundedDimensions instead of the sourced rubric.
	Baseline Baseline
	// GeneratorRole selects the role that rewrites reports into known-bad controls.
	// Empty means RoleUtility, which is the judge's role: the writer is a chat role,
	// and a control generated by the writer would share its blind spots.
	GeneratorRole model.Role
}

// USD is a cost in United States dollars.
type USD float64

// Runner executes a question set.
type Runner struct {
	opts Options
	spent
}

// spent tracks cumulative cost so the cap can stop a run part-way rather than
// only before it starts.
type spent struct {
	mu  sync.Mutex
	usd float64
}

// NewRunner returns a runner for one set.
func NewRunner(opts Options) *Runner {
	return &Runner{opts: opts}
}

// Run answers and judges every question, stopping when the cost cap is reached.
//
// The cap is checked before each question, not only at the start: twenty questions at
// eight cents each would overshoot a two-dollar cap by sixty cents, and the point of a
// cap is a predictable bill.
//
// Progress is reported through OnQuestion as each question finishes. A run over
// a real corpus takes minutes per question (retrieval, then a long generation,
// then a judgement), so a command that prints nothing until the end looks hung.
func (r *Runner) Run(ctx context.Context) (Report, error) {
	report := Report{
		Set:         r.opts.Set.Name,
		Description: r.opts.Set.Description,
		Questions:   make([]Answer, 0, len(r.opts.Set.Questions)),
	}
	for i, q := range r.opts.Set.Questions {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if r.overCap() {
			report.Skipped = append(report.Skipped, q.ID)
			r.log().Warn("eval_cap_reached", slog.String("question", q.ID), slog.Int("index", i))
			continue
		}
		r.log().Info("eval_question_start",
			slog.String("question", q.ID), slog.Int("index", i+1), slog.Int("of", len(r.opts.Set.Questions)))
		ans := r.runOne(ctx, q)
		report.Questions = append(report.Questions, ans)
		cost := r.cost(ans)
		report.TotalCostUSD += cost
		r.add(cost)
		if r.opts.OnQuestion != nil {
			r.opts.OnQuestion(i+1, len(r.opts.Set.Questions), ans)
		}
		r.log().Info("eval_question_done",
			slog.String("question", q.ID),
			slog.Int("passed", ans.Judgement.PassCount()),
			slog.Int("dimensions", len(ans.Judgement.Verdicts)),
			slog.Float64("cost_usd", cost),
			slog.String("error_class", ans.Err))
	}
	report.finish()
	return report, nil
}

// addReadingVerdicts judges each reading dimension in its own call and appends the
// verdicts after the main call's.
//
// The level is computed in code from the checks, so a fluent report cannot talk its
// way past a fault it wrote. A call that fails after its retry returns the error: an
// answer whose reading dimension could not be scored is recorded as a judge error,
// never silently scored, because a missing verdict would read as "no finding" rather
// than "no measurement".
func (r *Runner) addReadingVerdicts(
	ctx context.Context, q Question, a Answer, j *Judgement, only []Dimension,
) (model.Usage, error) {
	verdicts, usage, err := r.judgeReadingDimensions(ctx, q, a, only)
	if err != nil {
		return usage, err
	}
	j.Verdicts = append(j.Verdicts, verdicts...)
	return usage, nil
}

// JudgeOptions controls optional passes over one answer.
type JudgeOptions struct {
	// Claims runs the per-claim quote check, which costs one call per claim.
	Claims bool
	// ReadingDimensions restricts the reading calls. Empty means every reading
	// dimension the question is scored on, which is one call each.
	//
	// A caller that only needs one dimension pays for one: a reading call is now one
	// call per dimension, so this is the difference between four calls per item and
	// two.
	ReadingDimensions []Dimension
}

// readingDimensionsToJudge is the reading dimensions a call should make for one
// question, honouring a caller's restriction.
func readingDimensionsToJudge(q Question, only []Dimension) []Dimension {
	applicable := ReadingDimensionsFor(q)
	if len(only) == 0 {
		return applicable
	}
	wanted := make(map[Dimension]bool, len(only))
	for _, d := range only {
		wanted[d] = true
	}
	out := make([]Dimension, 0, len(applicable))
	for _, d := range applicable {
		if wanted[d] {
			out = append(out, d)
		}
	}
	return out
}

// JudgeAnswer scores an answer that was produced elsewhere.
//
// The research arm needs this: a report is written by a whole job inside the research
// service, so the evaluation never generates it and cannot use Run.
//
// The per-claim pass is optional because it costs one model call per claim. A report has
// far more claims than an answer, and its passages are the report's own sources, so a
// claim check quoting a source the writer never cited would report a defect the evidence
// cannot settle.
func (r *Runner) JudgeAnswer(ctx context.Context, q Question, a Answer, withClaims bool) Answer {
	return r.JudgeAnswerWith(ctx, q, a, JudgeOptions{Claims: withClaims})
}

// JudgeAnswerWith scores an answer with the passes the caller asked for.
//
// A controls run that measures one dimension passes ReadingDimensions and pays for one
// reading call per item rather than three, which is most of the bill.
func (r *Runner) JudgeAnswerWith(ctx context.Context, q Question, a Answer, opts JudgeOptions) Answer {
	out := a
	out.Kind = q.Kind
	out.Question = q.Question

	res, err := r.judge(ctx, q, out.Text, out.Passages)
	out.JudgementAttempts = res.attempts
	out.JudgeCost = res.usage
	out.JudgeProvider, out.JudgeModel = res.provider, res.modelName
	if err != nil {
		out.Err = err.Error()
		return out
	}
	out.Judgement = res.judgement

	// One call per reading dimension, after the main call. Its usage is billed to the
	// judge like everything else the judge did.
	readingUsage, rerr := r.addReadingVerdicts(ctx, q, out, &out.Judgement, opts.ReadingDimensions)
	out.JudgeCost = usageSum(out.JudgeCost, readingUsage)
	if rerr != nil {
		out.Err = rerr.Error()
		return out
	}

	if opts.Claims {
		if claims := ExtractClaims(out.Text, maxClaimsPerAnswer); len(claims) > 0 {
			rep, cu, cerr := r.judgeClaims(ctx, q, claims, out.Passages)
			out.JudgeCost = usageSum(out.JudgeCost, cu)
			if cerr == nil {
				out.Claims = rep
			}
		}
	}

	// Mechanics is counted from the prose rather than asked of the judge, so a report cannot
	// score itself generously on the one dimension a count can settle.
	countAttribution(&out)
	out.Judgement.Verdicts = append(out.Judgement.Verdicts, MechanicsVerdict(
		out.Attribution[clarify.ReasonLeader],
		out.Attribution[clarify.ReasonVagueSubject],
	))
	return out
}

// countAttribution records the counts behind the citation-mechanics verdict.
//
// Run counted these and JudgeAnswerWith did not, so every answer that arrived already
// written — every control, every research report, which is the primary arm — scored the
// dimension with both counts at zero and passed it. Measured on label `baseline`: 307 of
// 312 results passed and none failed, including the controls built to move a citation to
// the wrong work. The count belongs beside the text it reads, not beside the code that
// generated it.
func countAttribution(a *Answer) {
	a.Attribution = nil
	issues := clarify.AttributionIssues(a.Text)
	if len(issues) == 0 {
		return
	}
	a.Attribution = make(map[string]int, len(issues))
	for _, issue := range issues {
		a.Attribution[issue.Reason]++
	}
}

// judgePricing names the model a judge bill belongs to.
//
// A research answer was written by a job, so its own Provider/Model are empty;
// pricing its judge bill there produced $0 for every stored research run and kept
// the judge spend invisible to the cap. The judge fields win when set, and the
// answer's own model remains the fallback for a grounded answer judged by its
// writer.
func judgePricing(a Answer) (provider, modelName string) {
	if a.JudgeProvider != "" || a.JudgeModel != "" {
		return a.JudgeProvider, a.JudgeModel
	}
	return a.Provider, a.Model
}

// Cost prices one answer's spend, including the judge call, so a caller that
// produces its own answers can report what they cost.
func Cost(a Answer, prices model.PriceTable) float64 {
	jp, jm := judgePricing(a)
	return a.Usage.WithCost(prices, a.Provider, a.Model).USD +
		a.JudgeCost.WithCost(prices, jp, jm).USD
}

// cost prices one answer's spend, including the judge call.
func (r *Runner) cost(a Answer) float64 {
	jp, jm := judgePricing(a)
	total := a.Usage.WithCost(r.opts.Prices, a.Provider, a.Model).USD +
		a.JudgeCost.WithCost(r.opts.Prices, jp, jm).USD
	return total
}

func (r *Runner) runOne(ctx context.Context, q Question) Answer {
	out := Answer{QuestionID: q.ID, Kind: q.Kind, Question: q.Question}

	// The plain-model baseline answers from the model alone. It must not touch the
	// retriever: consulting the corpus would make it a grounded answer with extra
	// steps, and the comparison would measure nothing.
	if r.opts.Baseline.Ungrounded() {
		return r.runUngrounded(ctx, q, out)
	}

	// Capture the passages the engine supplies. It reports them before
	// generation, so a model failure still leaves the retrieved context in the
	// record and the judge can be told what the answer did not use.
	var captured []clarify.Passage
	r.opts.Engine.OnPassages = func(ps []clarify.Passage) {
		captured = ps
	}
	// The answer's markers are renumbered after verification, so the judge must be
	// shown the passages under the numbering the answer uses. Without this it reads
	// "[1]" beside the model's slot 1 and attributes the claim to the wrong source.
	var renumber map[int]int
	r.opts.Engine.OnRenumber = func(m map[int]int) {
		renumber = m
	}

	var text strings.Builder
	sink := func(ev clarify.Event) error {
		switch ev.Type {
		case clarify.EventToken:
			text.WriteString(ev.Text)
		case clarify.EventDone:
			out.Usage = ev.Usage
			out.Provider = ev.Provider
			out.Model = ev.Model
		}
		return nil
	}
	if err := r.opts.Engine.Answer(ctx, q.Question, search.SearchRequest{}, sink); err != nil {
		out.Err = err.Error()
		return out
	}
	out.Text = text.String()
	out.Passages = RenumberPassages(ToPassages(captured), renumber)
	// Run against the passages the answer was actually given, after renumbering, so
	// the check and the judge see the same evidence.
	if specs := clarify.UngroundedSpecifics(out.Text, captured); len(specs) > 0 {
		out.Ungrounded = specs
	}
	if issues := clarify.AttributionIssues(out.Text); len(issues) > 0 {
		out.Attribution = make(map[string]int, len(issues))
		for _, issue := range issues {
			out.Attribution[issue.Reason]++
		}
	}
	res, err := r.judge(ctx, q, out.Text, out.Passages)
	out.JudgementAttempts = res.attempts
	// A failed judge call still billed tokens, so its usage is recorded before the
	// error is returned. Dropping it would hide the spend from the cap, and with a
	// retry that is two unpriced calls per failure.
	out.JudgeCost = res.usage
	out.JudgeProvider, out.JudgeModel = res.provider, res.modelName
	if err != nil {
		out.Err = err.Error()
		return out
	}
	out.Judgement = res.judgement

	// One call per reading dimension, before the per-claim pass, so the call order
	// matches the plan: main call, reading calls, then per-claim calls.
	readingUsage, rerr := r.addReadingVerdicts(ctx, q, out, &out.Judgement, nil)
	out.JudgeCost = usageSum(out.JudgeCost, readingUsage)
	if rerr != nil {
		out.Err = rerr.Error()
		return out
	}

	// The per-claim pass runs after the rubric judgement, on the same passages. It costs
	// one model call per claim, so it is bounded by maxClaimsPerAnswer.
	if claims := ExtractClaims(out.Text, maxClaimsPerAnswer); len(claims) > 0 {
		rep, cu, cerr := r.judgeClaims(ctx, q, claims, out.Passages)
		out.JudgeCost = usageSum(out.JudgeCost, cu)
		if cerr == nil {
			out.Claims = rep
		}
	}
	// Mechanics is attached after a valid judgement, never inside it. A judge
	// that returned this dimension is rejected above, so the count cannot be
	// overwritten by a model.
	out.Judgement.Verdicts = append(out.Judgement.Verdicts, MechanicsVerdict(
		out.Attribution[clarify.ReasonLeader],
		out.Attribution[clarify.ReasonVagueSubject],
	))
	return out
}

// runUngrounded answers with no retrieval and judges against the ungrounded rubric.
//
// One model call for the answer and one for the judgement, and no passages: the
// judge is told plainly that the answer had no sources, so it cannot reward one for
// claiming them.
func (r *Runner) runUngrounded(ctx context.Context, q Question, out Answer) Answer {
	resp, err := r.opts.Chain.Generate(ctx, model.GenerateRequest{
		Role:     model.RoleChat,
		Messages: []model.Message{{Role: "user", Content: ungroundedPrompt(q.Question)}},
	})
	if err != nil {
		out.Err = fmt.Errorf("evals: plain baseline answer: %w", err).Error()
		return out
	}
	out.Text = resp.Text
	out.Usage = resp.Usage
	out.Provider = resp.Provider
	out.Model = resp.Model

	res, err := r.judgeUngrounded(ctx, q, out.Text)
	out.JudgementAttempts = res.attempts
	out.JudgeCost = res.usage
	out.JudgeProvider, out.JudgeModel = res.provider, res.modelName
	if err != nil {
		out.Err = err.Error()
		return out
	}
	out.Judgement = res.judgement

	// No per-claim pass. It verifies a quote against a supplied passage, and this arm
	// has none by design, so running it here would mark every claim unsupported for a
	// reason that has nothing to do with the answer. That is not a stricter score, it
	// is a broken one: a measured run turned 209 of 209 claims into "unsupported" in
	// the very arm that exists to be the honest comparison.
	//
	// The ungrounded rubric already covers what can be judged without sources, and
	// abstention correctness is where a fabricated answer actually fails.
	return out
}

// ungroundedPrompt asks the model to answer from what it knows, which is exactly
// the behaviour the baseline measures against a grounded system.
func ungroundedPrompt(question string) string {
	var b strings.Builder
	b.WriteString("Answer the following question from your own knowledge. ")
	b.WriteString("You have no sources and no search tool. Do not cite anything.\n\n")
	b.WriteString(question)
	return b.String()
}

// judgeResult is one judged dimension's outcome plus what produced it. The model
// names come from the response rather than the chain's first hop, because a
// failover hop can answer and the bill follows the model that answered.
type judgeResult struct {
	judgement Judgement
	usage     model.Usage
	attempts  int
	provider  string
	modelName string
}

// judgeUngrounded scores a no-retrieval answer.
func (r *Runner) judgeUngrounded(ctx context.Context, q Question, answer string) (judgeResult, error) {
	tmpl, err := r.opts.Prompts.Text("eval_judge_ungrounded.prompt")
	if err != nil {
		return judgeResult{}, err
	}
	body := strings.ReplaceAll(tmpl, "{{question}}", q.Question)
	body = strings.ReplaceAll(body, "{{class}}", string(q.Class))
	body = strings.ReplaceAll(body, "{{mode}}", string(q.Mode))
	body = strings.ReplaceAll(body, "{{notes}}", q.Notes)
	body = strings.ReplaceAll(body, "{{answer}}", answer)
	body = strings.ReplaceAll(body, "{{dimensions}}", dimensionList(UngroundedJudgeDimensions(q)))

	role := r.opts.JudgeRole
	if role == "" {
		role = model.RoleUtility
	}
	req := model.GenerateRequest{
		Role:     role,
		Messages: []model.Message{{Role: "user", Content: body}},
		Extra:    map[string]any{"prompt_version": judgeVersion(r.opts.Prompts, "eval_judge_ungrounded.prompt")},
	}
	var usage model.Usage
	provider, modelName := "", ""
	for attempt := 1; attempt <= maxJudgeAttempts; attempt++ {
		resp, gerr := r.opts.Chain.Generate(ctx, req)
		usage = usageSum(usage, resp.Usage)
		// The model that answered is recorded even on failure: a failed call is
		// billed too, and a research answer has no model of its own to bill it to.
		provider, modelName = resp.Provider, resp.Model
		if gerr != nil {
			return judgeResult{usage: usage, attempts: attempt, provider: provider, modelName: modelName},
				fmt.Errorf("evals: judge call: %w", gerr)
		}
		j, perr := ParseUngroundedJudgement(resp.Text, q)
		if perr == nil {
			return judgeResult{judgement: j, usage: usage, attempts: attempt, provider: provider, modelName: modelName}, nil
		}
		if !ShouldRetryJudgement(req, perr) || attempt == maxJudgeAttempts {
			return judgeResult{usage: usage, attempts: attempt, provider: provider, modelName: modelName}, perr
		}
	}
	return judgeResult{usage: usage, attempts: maxJudgeAttempts, provider: provider, modelName: modelName},
		fmt.Errorf("evals: judge failed after %d attempts", maxJudgeAttempts)
}

// judgeParseError marks a judge reply that arrived but did not satisfy the
// rubric. Only this class is retried: a provider error is the chain's to fall
// over, and retrying it here would double a delay and hide which layer failed.
type judgeParseError struct{ err error }

func (e judgeParseError) Error() string { return e.err.Error() }
func (e judgeParseError) Unwrap() error { return e.err }

// SumUsage adds two usage snapshots. Exported for a caller that sums the usage of
// several calls it made itself, such as a control generator.
func SumUsage(a, b model.Usage) model.Usage { return usageSum(a, b) }

// usageSum adds two usage snapshots, so a retried call is priced for both
// attempts. Pricing only the successful one would let a run of malformed
// judgements overshoot its cap by the number of retries.
func usageSum(a, b model.Usage) model.Usage {
	return model.Usage{
		InputTokens:       a.InputTokens + b.InputTokens,
		OutputTokens:      a.OutputTokens + b.OutputTokens,
		ReasoningTokens:   a.ReasoningTokens + b.ReasoningTokens,
		CachedInputTokens: a.CachedInputTokens + b.CachedInputTokens,
	}
}

// ShouldRetryJudgement reports whether a judge failure is worth one more call.
//
// A malformed reply is: the model may simply have wrapped its JSON or skipped a
// dimension, and a single retry recovers that without hiding a real problem. A
// provider error is not.
func ShouldRetryJudgement(_ model.GenerateRequest, err error) bool {
	var pe judgeParseError
	if errors.As(err, &pe) {
		return true
	}
	// A raw parse error that never reached the chain is also retryable; it is the
	// same class of fault.
	return isJudgementParseError(err)
}

// isJudgementParseError reports whether err came from judgement parsing rather
// than from the provider.
func isJudgementParseError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "judge returned invalid json") ||
		strings.Contains(msg, "judge did not score") ||
		strings.Contains(msg, "judge gave no reason") ||
		strings.Contains(msg, "judge scored") ||
		strings.Contains(msg, "judge returned unknown dimension")
}

func (r *Runner) judge(ctx context.Context, q Question, answer string, passages []Passage) (judgeResult, error) {
	tmpl, err := r.opts.Prompts.Text("eval_judge.prompt")
	if err != nil {
		return judgeResult{}, err
	}
	body := strings.ReplaceAll(tmpl, "{{question}}", q.Question)
	body = strings.ReplaceAll(body, "{{kind}}", string(q.Kind))
	body = strings.ReplaceAll(body, "{{class}}", string(q.Class))
	body = strings.ReplaceAll(body, "{{mode}}", string(q.Mode))
	body = strings.ReplaceAll(body, "{{expected_behaviour}}", string(q.ExpectedBehaviour))
	body = strings.ReplaceAll(body, "{{notes}}", q.Notes)
	body = strings.ReplaceAll(body, "{{targets}}", TargetsBlock(q))
	body = strings.ReplaceAll(body, "{{must_cite}}", mustCiteBlock(q.MustCite))
	body = strings.ReplaceAll(body, "{{passages}}", FormatPassages(passages))
	body = strings.ReplaceAll(body, "{{answer}}", answer)
	body = strings.ReplaceAll(body, "{{dimensions}}", dimensionList(MainJudgeDimensionsFor(q)))
	role := r.opts.JudgeRole
	if role == "" {
		role = model.RoleUtility
	}
	req := model.GenerateRequest{
		Role:     role,
		Messages: []model.Message{{Role: "user", Content: body}},
		Extra:    map[string]any{"prompt_version": judgeVersion(r.opts.Prompts, "eval_judge.prompt")},
	}

	// A malformed judgement costs one retry. The attempt count is recorded either
	// way, so a run where the judge keeps failing is visible rather than merely
	// slow.
	var usage model.Usage
	provider, modelName := "", ""
	for attempt := 1; attempt <= maxJudgeAttempts; attempt++ {
		resp, err := r.opts.Chain.Generate(ctx, req)
		usage = usageSum(usage, resp.Usage)
		// A failed judge call is still billed, and a research answer has no model
		// of its own, so the answering model is recorded here for pricing.
		provider, modelName = resp.Provider, resp.Model
		if err != nil {
			return judgeResult{usage: usage, attempts: attempt, provider: provider, modelName: modelName},
				fmt.Errorf("evals: judge call: %w", err)
		}
		j, perr := ParseMainJudgement(resp.Text, q)
		if perr == nil {
			return judgeResult{judgement: j, usage: usage, attempts: attempt, provider: provider, modelName: modelName}, nil
		}
		if !ShouldRetryJudgement(req, perr) || attempt == maxJudgeAttempts {
			return judgeResult{usage: usage, attempts: attempt, provider: provider, modelName: modelName}, perr
		}
		r.log().Warn("eval_judge_retry",
			slog.String("question", q.ID), slog.Int("attempt", attempt), slog.String("error_class", perr.Error()))
	}
	return judgeResult{usage: usage, attempts: maxJudgeAttempts, provider: provider, modelName: modelName},
		fmt.Errorf("evals: judge failed after %d attempts", maxJudgeAttempts)
}

// maxJudgeAttempts is one call plus one retry.
const maxJudgeAttempts = 2

// dimensionList renders the dimensions a question is scored on, so the judge is
// told the rubric rather than inferring it from the question's mode.
func dimensionList(dims []Dimension) string {
	out := make([]string, 0, len(dims))
	for _, d := range dims {
		out = append(out, string(d))
	}
	return strings.Join(out, ", ")
}

func mustCiteBlock(works []string) string {
	if len(works) == 0 {
		return ""
	}
	return "## Voices that must stay apart\n\nThe answer must not merge these with commentary on them: " +
		strings.Join(works, "; ") + "."
}

// judgeVersion is recorded with every run so a score can be traced to the rubric
// that produced it.
func judgeVersion(p internprompts.Loader, name string) string {
	v, err := p.Version(name)
	if err != nil {
		return "unknown"
	}
	return v
}

// ToPassages converts engine passages to the judge's view.
func ToPassages(ps []clarify.Passage) []Passage {
	out := make([]Passage, 0, len(ps))
	for _, p := range ps {
		pub := ""
		if !p.PublishedAt.IsZero() {
			pub = p.PublishedAt.UTC().Format("2006-01-02")
		}
		out = append(out, Passage{
			Number: p.Number, DocumentID: p.DocumentID, Title: p.Title, Authors: p.Authors, Kind: string(p.Kind),
			SourceName: p.SourceName, PublishedAt: pub, Section: p.Locator.SectionPath,
			Truncated: p.Truncated, Text: p.Text,
			// DeepLink was dropped here, so the citation-resolvability check reported
			// "0/4 carried a link" on every run while the product had supplied one.
			// A check that always reports zero is the same class of defect as a
			// dimension that always passes.
			DeepLink: p.DeepLink,
		})
	}
	return out
}

// FormatPassages renders passages for the judge in the same shape the answer
// model saw, so the judge reads what the model read.
func FormatPassages(ps []Passage) string {
	var b strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&b, "[%d] %s\n", p.Number, p.Title)
		if label := p.label(); label != "" {
			b.WriteString(label)
			b.WriteString("\n")
		}
		b.WriteString(p.Text)
		b.WriteString("\n\n")
	}
	if b.Len() == 0 {
		return "(no passages were supplied)"
	}
	return b.String()
}

func (p Passage) label() string {
	var parts []string
	if len(p.Authors) > 0 {
		parts = append(parts, strings.Join(p.Authors, ", "))
	}
	if p.Kind != "" {
		parts = append(parts, p.Kind)
	}
	if p.SourceName != "" {
		parts = append(parts, p.SourceName)
	}
	if p.PublishedAt != "" {
		parts = append(parts, p.PublishedAt)
	}
	if len(p.Section) > 0 {
		parts = append(parts, strings.Join(p.Section, " > "))
	}
	if len(parts) == 0 {
		return ""
	}
	out := strings.Join(parts, " · ")
	if p.Truncated {
		out += " · extract from a longer section, not the whole of it"
	}
	return out
}

func (r *Runner) overCap() bool {
	if r.opts.MaxCost <= 0 {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.usd >= float64(r.opts.MaxCost)
}

func (r *Runner) add(usd float64) {
	if usd == 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.usd += usd
}

func (r *Runner) log() *slog.Logger {
	if r.opts.Log != nil {
		return r.opts.Log
	}
	return slog.Default()
}

// judgeRole is the role a judgement is requested under, defaulting as judge does.
func (r *Runner) judgeRole() model.Role {
	if r.opts.JudgeRole == "" {
		return model.RoleUtility
	}
	return r.opts.JudgeRole
}

// promptVersions records the version of every prompt a judged answer reads, so a
// stored result can be told apart from one produced by another rubric.
//
// eval_reading.prompt belongs here even though the main call does not read it: since
// the reading dimensions moved to their own calls, that prompt is where the depth
// verdict comes from, and a comparison that ignored it would call two different
// instruments comparable.
func (r *Runner) promptVersions() map[string]string {
	names := []string{"eval_judge.prompt", "eval_reading.prompt", "eval_claim.prompt"}
	out := make(map[string]string, len(names))
	for _, name := range names {
		if v := judgeVersion(r.opts.Prompts, name); v != "" {
			out[name] = v
		}
	}
	return out
}

// Now is the run's timestamp source, replaceable in tests.
var Now = time.Now
