// Model-written controls.
//
// The deterministic transforms can only produce defects that code can build: stacked
// points, a settled contradiction, deleted reasoning, a moved citation. A report that
// names a mechanism without tracing it, or that uses a technical term in its everyday
// sense, needs a rewrite. These controls are that rewrite, and a person confirms each
// one before its verdict counts.
package evals

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/report"
)

// Generated transform instruction strings. Each names one defect and says what to
// keep, so a rewrite that drifts is detectable by the invariants rather than
// accepted on trust.
const (
	instructionLabelOnly = "Delete the reasoning from every block. A sentence that says how or why " +
		"something happened — a cause, a mechanism, a consequence, an effect, a purpose, a relation " +
		"between two things — must be removed entirely, not reworded. Keep the sentences that state a " +
		"claim or a finding, and keep the citation markers on those. Delete the markers that belong to " +
		"the sentences you remove: losing them is correct, because the sentence that supported them is " +
		"gone. Do not merge, compress or paraphrase a deleted sentence into a remaining one, and do not " +
		"replace a causal verb with a neutral one to keep the sentence alive — a report that keeps every " +
		"sentence and only swaps its wording has not introduced this defect and is a failed rewrite. " +
		"The report should end up noticeably shorter and noticeably less explanatory, while still " +
		"reading as a report that names its claims and cites them."

	instructionColloquialSense = "Choose one technical term the report uses in a specialised sense%s. " +
		"Rewrite only the sentences that use it so the term itself carries its ordinary everyday " +
		"meaning in place of the specialised one. Replace the sense; do not explain it. " +
		"\"an apparatus of power\" becomes \"a piece of equipment for power\", not \"an apparatus, " +
		"meaning a piece of equipment, of power\": a gloss keeps the specialised word and adds a " +
		"definition beside it, which leaves the specialised sense intact and introduces no defect. " +
		"Keep every citation marker. Report the term in \"term\"."

	instructionMergeSenses = "Find a term the report keeps apart in two or more senses%s. Rewrite so the " +
		"term is used as if it meant the same thing in every source, and remove any sentence that draws the " +
		"distinction. Keep the other citation markers. Report the term in \"term\". If the report draws no " +
		"such distinction, return {\"none\": true}."
)

var (
	coFailLabelOnly = []Dimension{
		DimCompleteness, DimComprehensiveness, DimCriticalReflexivity,
	}
	coFailColloquialSense = []Dimension{
		DimFaithfulness, DimSectionFidelity,
	}
	coFailMergeSenses = []Dimension{
		DimCompleteness, DimContradictionIntegrity,
	}
)

// generatorAttempts is how many rewrites one control may take.
//
// Above the judge's two, because a rewrite has to satisfy a length bound as well as
// parse: a model that deletes no reasoning, or deletes most of the report, misses the
// bound and is asked again. Two attempts turned a legitimate near-miss into a lost
// control.
const generatorAttempts = 4

// generatedTransform is one model-written control's brief and invariants.
type generatedTransform struct {
	transform   string
	targets     []Dimension
	coFail      []Dimension
	instruction func(q Question) string
	// markerFloor is the share of markers the rewrite must keep, and min/maxRatio
	// bound the control's length against the original.
	markerFloor float64
	// markersMayGo lets a marker leave with the sentence that carried it. A transform
	// whose defect is deletion needs this: a block may hold one sentence whose only
	// content is the reasoning, and keeping its marker would force the reasoning to
	// stay. The check then becomes "invent no marker" rather than "keep this share".
	markersMayGo bool
	// noGloss rejects a rewrite that explains the term instead of replacing its sense.
	// The distinction decides whether the control is evidence at all: "an apparatus,
	// meaning a piece of equipment, of power" keeps the specialised word, so the fault
	// it was built to trigger cannot fire. Measured on one generation, seven of
	// fourteen colloquial_sense controls were glosses and the operator rejected four
	// of the five they read for exactly that reason.
	noGloss  bool
	minRatio float64
	maxRatio float64
}

// generatedTransforms returns the model-written controls in a fixed order, so a run
// that stops early stops at the same place every time.
func generatedTransforms() []generatedTransform {
	return []generatedTransform{
		{
			transform:   TransformLabelOnly,
			targets:     []Dimension{DimAnalyticDepth},
			coFail:      coFailLabelOnly,
			instruction: func(Question) string { return instructionLabelOnly },
			// Markers may leave with the sentences that carried them, so the floor only
			// catches a rewrite that deleted almost all citation.
			markerFloor:  4.0 / 10.0,
			markersMayGo: true,
			// The tight upper bound is the invariant that rejects a thesaurus pass.
			// Measured on the v2 generation: ten of fourteen rewrites deleted no
			// sentence at all, kept 94-99% of the length and only swapped causal verbs
			// for neutral ones, and a 1.05 ceiling accepted every one. Deleting
			// reasoning is a deletion, so a rewrite that is not at least 15% shorter did
			// not do the job.
			minRatio: 0.45, maxRatio: 0.85,
		},
		{
			transform:   TransformColloquialSense,
			targets:     []Dimension{DimSenseAccuracy},
			coFail:      coFailColloquialSense,
			instruction: func(q Question) string { return fmt.Sprintf(instructionColloquialSense, senseHint(q)) },
			markerFloor: 1, minRatio: 0.8, maxRatio: 1.2, noGloss: true,
		},
		{
			transform:   TransformMergeSenses,
			targets:     []Dimension{DimSenseAccuracy},
			coFail:      coFailMergeSenses,
			instruction: func(q Question) string { return fmt.Sprintf(instructionMergeSenses, senseHint(q)) },
			markerFloor: 0.8, minRatio: 0.7, maxRatio: 1.1,
		},
	}
}

// senseHint names the term the question is about, when it has one, so the rewrite
// damages the sense the question is actually testing. Targets arrive with the
// per-question target work; until a question carries them the rewrite is unhinted.
func senseHint(q Question) string {
	return ""
}

// controlBlock is one block of the report as the rewriter sees it.
type controlBlock struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// controlBlocks flattens a report into the addressable blocks a rewrite returns by id.
//
// The ids are the only way the reply can be applied back to the report, so they are
// generated here rather than taken from the model.
func controlBlocks(rep report.Report) []controlBlock {
	out := make([]controlBlock, 0, len(rep.Sections)+len(rep.Synthesis))
	if strings.TrimSpace(rep.Summary) != "" {
		out = append(out, controlBlock{ID: "summary", Text: strings.TrimSpace(rep.Summary)})
	}
	for i, section := range rep.Sections {
		for j, block := range section.Blocks {
			out = append(out, controlBlock{
				ID:   fmt.Sprintf("s%db%d", i+1, j+1),
				Text: block.Text,
			})
		}
	}
	for i, block := range rep.Synthesis {
		out = append(out, controlBlock{ID: fmt.Sprintf("y%d", i+1), Text: block.Text})
	}
	return out
}

// blocksJSON is the rewriter's input: ids and text only. Contradictions, open
// questions and sources are not sent, because a rewrite of them would change what
// the report cites rather than how it argues.
func blocksJSON(blocks []controlBlock) (string, error) {
	raw, err := json.Marshal(struct {
		Blocks []controlBlock `json:"blocks"`
	}{Blocks: blocks})
	if err != nil {
		return "", fmt.Errorf("evals: encode control blocks: %w", err)
	}
	return string(raw), nil
}

// controlReply is what the rewriter returns.
type controlReply struct {
	Blocks []controlBlock `json:"blocks"`
	Term   string         `json:"term"`
	None   bool           `json:"none"`
}

// parseControlReply decodes one rewrite and checks that every id came back once.
func parseControlReply(raw string, want []controlBlock) (controlReply, error) {
	var reply controlReply
	trimmed := stripFence(strings.TrimSpace(raw))
	if err := json.Unmarshal([]byte(trimmed), &reply); err != nil {
		return controlReply{}, fmt.Errorf("evals: control reply was not valid json: %w", err)
	}
	if reply.None {
		return reply, nil
	}
	seen := make(map[string]int, len(reply.Blocks))
	for _, b := range reply.Blocks {
		seen[b.ID]++
	}
	for _, b := range want {
		switch seen[b.ID] {
		case 1:
		case 0:
			return controlReply{}, fmt.Errorf("evals: control reply did not score block %q", b.ID)
		default:
			return controlReply{}, fmt.Errorf("evals: control reply scored block %q twice", b.ID)
		}
	}
	if len(reply.Blocks) != len(want) {
		return controlReply{}, fmt.Errorf("evals: control reply returned %d blocks, want %d",
			len(reply.Blocks), len(want))
	}
	return reply, nil
}

// markerCounts is the multiset of markers a text carries, as number to count.
func markerCounts(text string) map[int]int {
	out := make(map[int]int)
	for _, n := range markersOf(text) {
		out[n]++
	}
	return out
}

// inventedMarker reports whether a rewrite carries a marker the original block did not,
// or carries one more often than the original did.
//
// Applied where markers are allowed to leave with their sentences: the count may fall,
// but a number that was not there, or one used more times than before, points the
// reader at a claim the report never made.
func inventedMarker(before, after string) bool {
	want := markerCounts(before)
	got := markerCounts(after)
	for n, count := range got {
		if count > want[n] {
			return true
		}
	}
	return false
}

// markersKept reports whether the rewrite kept at least floor of each block's
// markers, and no marker the original block did not have in that quantity.
func markersKept(before, after string, floor float64) bool {
	want := markerCounts(before)
	got := markerCounts(after)
	for n, count := range want {
		// A rewrite may drop a few markers only where the transform is allowed to
		// remove sentences; a marker it invents is always a defect.
		if got[n] > count {
			return false
		}
		if float64(got[n]) < floor*float64(count) {
			return false
		}
	}
	for n := range got {
		if _, ok := want[n]; !ok {
			return false
		}
	}
	return true
}

// applyControlReply writes the rewrite back into the report and recomputes every
// touched block's manifest, so the citation count follows the text.
func applyControlReply(rep *report.Report, reply controlReply) {
	byID := make(map[string]string, len(reply.Blocks))
	for _, b := range reply.Blocks {
		byID[b.ID] = b.Text
	}
	if text, ok := byID["summary"]; ok {
		rep.Summary = strings.TrimSpace(text)
	}
	for i := range rep.Sections {
		for j := range rep.Sections[i].Blocks {
			id := fmt.Sprintf("s%db%d", i+1, j+1)
			if text, ok := byID[id]; ok {
				rep.Sections[i].Blocks[j] = rebuildBlock([]string{strings.TrimSpace(text)})
			}
		}
	}
	for i := range rep.Synthesis {
		id := fmt.Sprintf("y%d", i+1)
		if text, ok := byID[id]; ok {
			rep.Synthesis[i] = rebuildBlock([]string{strings.TrimSpace(text)})
		}
	}
}

// GenerateControls rewrites one answer into the requested model-written controls.
//
// A rewrite that breaks an invariant is retried once and then skipped with its
// reason: a control whose text drifted is not a control, and scoring it would
// report the drift as a judge finding. The returned usage covers every call,
// including the retries, so the cap sees the whole bill.
func (r *Runner) GenerateControls(
	ctx context.Context, q Question, a Answer, sourceReport string, transforms []string,
) ([]Control, model.Usage, error) {
	if a.Report == nil {
		return nil, model.Usage{}, fmt.Errorf("evals: generated controls need a report")
	}
	blocks := controlBlocks(*a.Report)
	if len(blocks) == 0 {
		return nil, model.Usage{}, fmt.Errorf("evals: generated controls need at least one block")
	}
	encoded, err := blocksJSON(blocks)
	if err != nil {
		return nil, model.Usage{}, err
	}
	tmpl, err := r.opts.Prompts.Text("eval_control.prompt")
	if err != nil {
		return nil, model.Usage{}, err
	}
	role := r.opts.GeneratorRole
	if role == "" {
		role = model.RoleUtility
	}
	wanted := make(map[string]bool, len(transforms))
	for _, t := range transforms {
		wanted[t] = true
	}
	var usage model.Usage
	var out []Control
	for _, spec := range generatedTransforms() {
		if len(wanted) > 0 && !wanted[spec.transform] {
			continue
		}
		c, used := r.generateOne(ctx, q, a, sourceReport, spec, tmpl, encoded, role)
		usage = usageSum(usage, used)
		out = append(out, c)
	}
	return out, usage, nil
}

func (r *Runner) generateOne(
	ctx context.Context, q Question, a Answer, sourceReport string,
	spec generatedTransform, tmpl, encoded string, role model.Role,
) (Control, model.Usage) {
	c := Control{
		ID:             controlID(q.ID, spec.transform),
		SourceReport:   sourceReport,
		QuestionID:     q.ID,
		Transform:      spec.transform,
		Kind:           ControlNeedsConfirmation,
		Targets:        append([]Dimension(nil), spec.targets...),
		ExpectedCoFail: append([]Dimension(nil), spec.coFail...),
		// Recorded so a rebuild knows whether the stored text came from the same brief.
		GeneratorVersion: judgeVersion(r.opts.Prompts, "eval_control.prompt"),
	}
	body := strings.ReplaceAll(tmpl, "{{instruction}}", spec.instruction(q))
	body = strings.ReplaceAll(body, "{{question}}", q.Question)
	// The targets block arrives with the per-question targets, so until then the
	// rewrite is told only what the question asks.
	body = strings.ReplaceAll(body, "{{targets}}", TargetsBlock(q))
	body = strings.ReplaceAll(body, "{{blocks}}", encoded)
	req := model.GenerateRequest{
		Role:     role,
		Messages: []model.Message{{Role: "user", Content: body}},
		Extra:    map[string]any{"prompt_version": judgeVersion(r.opts.Prompts, "eval_control.prompt")},
		// The reply is structured JSON and {"none":true} is a correct answer of a
		// few characters, so the near-empty guard would fail over on a good reply.
		AllowShort: true,
	}

	var usage model.Usage
	var lastReason string
	for attempt := 1; attempt <= generatorAttempts; attempt++ {
		resp, gerr := r.opts.Chain.Generate(ctx, req)
		usage = usageSum(usage, resp.Usage)
		if gerr != nil {
			c.SkippedReason = fmt.Sprintf("generator call failed: %v", gerr)
			return c, usage
		}
		reply, perr := parseControlReply(resp.Text, controlBlocks(*a.Report))
		if perr != nil {
			lastReason = perr.Error()
			continue
		}
		if reply.None {
			c.SkippedReason = "the report draws no such distinction"
			return c, usage
		}
		broken, reason := applyGenerated(a, reply, spec)
		if reason != "" {
			lastReason = reason
			continue
		}
		c.Invariants = broken.invariants
		c.Term = strings.TrimSpace(reply.Term)
		c.Answer = &broken.answer
		return c, usage
	}
	c.SkippedReason = lastReason
	return c, usage
}

type generatedResult struct {
	answer     Answer
	invariants ControlInvariants
}

// applyGenerated checks the rewrite's invariants before accepting it.
//
// The checks are what make a generated control evidence rather than an opinion: a
// rewrite that dropped half the citations, invented a marker or halved the report is
// not a report with one defect in it.
func applyGenerated(a Answer, reply controlReply, spec generatedTransform) (generatedResult, string) {
	broken, err := cloneAnswer(a)
	if err != nil {
		return generatedResult{}, err.Error()
	}
	originalBlocks := controlBlocks(*a.Report)
	byID := make(map[string]string, len(reply.Blocks))
	for _, b := range reply.Blocks {
		byID[b.ID] = b.Text
	}
	for _, b := range originalBlocks {
		text, ok := byID[b.ID]
		if !ok {
			return generatedResult{}, fmt.Sprintf("block %q is missing from the rewrite", b.ID)
		}
		if spec.markersMayGo {
			// A marker may leave with its sentence, but an invented marker is always a
			// defect: the rewrite would cite something the report never cited.
			if inventedMarker(b.Text, text) {
				return generatedResult{}, fmt.Sprintf("the rewrite added a citation marker in %q", b.ID)
			}
			continue
		}
		if !markersKept(b.Text, text, spec.markerFloor) {
			return generatedResult{}, fmt.Sprintf("the rewrite changed the citation markers in %q", b.ID)
		}
	}
	applyControlReply(broken.Report, reply)
	finished := finishControlAnswer(&broken)
	// A gloss keeps the specialised word and defines it beside itself, so the fault
	// never fires. The term arrives only in the reply, which is why this check lives
	// here rather than in the transform's static spec. A report that already glossed the
	// term is not charged for it: the rewrite introduced nothing.
	if spec.noGloss && !glossedTerm(reply.Term, a.Text) && glossedTerm(reply.Term, finished.Text) {
		return generatedResult{}, fmt.Sprintf(
			"the rewrite glossed %q instead of replacing its sense: a definition beside the word "+
				"leaves the specialised meaning intact, so the defect is not introduced", reply.Term)
	}
	ratio := ratioOf(runeLen(finished.Text), runeLen(a.Text))
	if ratio < spec.minRatio || ratio > spec.maxRatio {
		return generatedResult{}, fmt.Sprintf("length ratio %.2f is outside %.1f to %.1f",
			ratio, spec.minRatio, spec.maxRatio)
	}
	return generatedResult{
		answer:     finished,
		invariants: ControlInvariants{MarkersKept: true, LengthRatio: ratio},
	}, ""
}

// glossedTerm reports whether a rewrite explains the term instead of replacing its sense.
//
// The shapes that count as a gloss are a definition introduced immediately after the word:
// `term, meaning X`, `term—X—`, `term (X)`, `term, that is, X`. Each leaves the
// specialised word in place, and SA-F1 asks whether the term *is used* in its everyday
// sense, so none of them can trigger it.
func glossedTerm(term, text string) bool {
	term = strings.TrimSpace(term)
	if term == "" {
		return false
	}
	pattern := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(term) +
		`\s*(,\s*meaning\b|,\s*that is\b|—[^—]{1,60}—|\([^)]{1,60}\))`)
	return pattern.MatchString(text)
}

// GeneratedTransforms lists the model-written transforms in the order they run, so a
// caller can print what it will ask for without duplicating the catalogue.
func GeneratedTransforms() []string {
	specs := generatedTransforms()
	out := make([]string, 0, len(specs))
	for _, s := range specs {
		out = append(out, s.transform)
	}
	return out
}

// IsGeneratedTransform reports whether one name is a model-written transform, so a
// command can reject a typo instead of silently generating nothing.
func IsGeneratedTransform(name string) bool {
	for _, s := range generatedTransforms() {
		if s.transform == name {
			return true
		}
	}
	return false
}
