// Known-bad controls.
//
// Four rubric dimensions passed on every stored research report, which is what a
// metric that cannot fail looks like. A control is a stored report with one defect
// introduced on purpose, so the judge's sensitivity is measured against a known
// answer instead of inferred from a run where everything passed.
package evals

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/report"
)

// ControlKind says how a control's defect is known to be a defect.
type ControlKind string

const (
	// ControlByConstruction is broken by code, so nobody has to agree that it is
	// broken. Its sensitivity counts without review.
	ControlByConstruction ControlKind = "by_construction"
	// ControlNeedsConfirmation is broken by a model's rewrite. The rewrite is
	// checked for shape only, so a person confirms that the text is worse before
	// its verdict counts.
	ControlNeedsConfirmation ControlKind = "needs_confirmation"
)

// Transform names the defect a control introduces.
const (
	TransformStackBySource        = "stack_by_source"
	TransformDecideContradiction  = "decide_contradiction"
	TransformStripCausal          = "strip_causal"
	TransformMisattributeCitation = "misattribute_citation"
	TransformLeadWithMarker       = "lead_with_marker"
	TransformLabelOnly            = "label_only"
	TransformColloquialSense      = "colloquial_sense"
	TransformMergeSenses          = "merge_senses"
)

// ControlInvariants records what the transform promised to keep, so a rewrite that
// drifted beyond its brief is visible rather than silently scored.
type ControlInvariants struct {
	// MarkersKept is whether the citation markers survived the transform.
	MarkersKept bool `json:"markers_kept"`
	// LengthRatio is the control's length over the original's. A control that
	// halved the report would fail every length-sensitive dimension for the wrong
	// reason.
	LengthRatio float64 `json:"length_ratio"`
	Notes       string  `json:"notes,omitempty"`
}

// Control is one known-bad copy of one answer.
type Control struct {
	ID           string      `json:"id"`
	SourceReport string      `json:"source_report"`
	QuestionID   string      `json:"question_id"`
	Transform    string      `json:"transform"`
	Kind         ControlKind `json:"kind"`
	// Targets are the dimensions the defect is aimed at.
	Targets []Dimension `json:"targets"`
	// ExpectedCoFail are dimensions that legitimately move with the target. They are
	// not evidence of sensitivity and are not counted against the off-target rate.
	ExpectedCoFail []Dimension `json:"expected_co_fail,omitempty"`
	// SkippedReason is set when the original had nothing for the transform to
	// damage. A skip is recorded rather than dropped, because a control suite that
	// silently loses items reads as full coverage.
	SkippedReason string            `json:"skipped_reason,omitempty"`
	Invariants    ControlInvariants `json:"invariants"`
	// Term is the word a generated sense control rewrote.
	Term string `json:"term,omitempty"`
	// GeneratorVersion is the eval_control.prompt version that wrote a generated
	// control. A rebuild keeps a stored control only when this matches the prompt in
	// use, because a different version is a different rewrite brief.
	GeneratorVersion string `json:"generator_version,omitempty"`
	// Answer is the broken copy, absent when the control was skipped.
	Answer *Answer `json:"answer,omitempty"`
}

// deterministicControl describes one transform and what it is meant to break.
type deterministicControl struct {
	transform string
	kind      ControlKind
	targets   []Dimension
	coFail    []Dimension
	apply     func(a *Answer) (skipped string, inv ControlInvariants)
}

var (
	coFailStackBySource = []Dimension{
		DimContradictionIntegrity, DimAnalyticDepth, DimComprehensiveness,
		DimCompleteness, DimCriticalReflexivity,
	}
	coFailDecideContradiction = []Dimension{
		DimContradictionIntegrity, DimCriticalReflexivity, DimFaithfulness,
	}
	coFailStripCausal = []Dimension{
		DimCompleteness, DimComprehensiveness, DimCriticalReflexivity,
		// Deleting the support sentences of every paragraph removes the relations between
		// claims as well as the reasoning, and relation-building is what dialectical
		// structure measures. Measured on label `post-fix`: every strip_causal control
		// failed dialectical structure, taking its off-target rate to 0.29 and costing the
		// dimension its validation. That is the transform working, not the judge
		// confusing two dimensions, so it belongs here rather than in the off-target rate.
		DimDialecticalStructure,
	}
)

// BuildDeterministicControls returns one control per deterministic transform, with
// skipped transforms included and their reason set.
func BuildDeterministicControls(q Question, a Answer, sourceReport string) []Control {
	specs := []deterministicControl{
		{
			transform: TransformStackBySource,
			kind:      ControlByConstruction,
			targets:   []Dimension{DimDialecticalStructure},
			coFail:    coFailStackBySource,
			apply:     stackBySource,
		},
		{
			transform: TransformDecideContradiction,
			kind:      ControlByConstruction,
			targets:   []Dimension{DimDialecticalStructure},
			coFail:    coFailDecideContradiction,
			apply:     decideContradiction,
		},
		{
			transform: TransformStripCausal,
			kind:      ControlNeedsConfirmation,
			targets:   []Dimension{DimAnalyticDepth},
			coFail:    coFailStripCausal,
			apply:     stripCausal,
		},
		{
			transform: TransformMisattributeCitation,
			kind:      ControlByConstruction,
			targets:   []Dimension{DimAttributionCorrectness},
			coFail:    append([]Dimension(nil), sourcingCluster...),
			apply:     misattributeCitation,
		},
		{
			transform: TransformLeadWithMarker,
			kind:      ControlByConstruction,
			targets:   []Dimension{DimCitationMechanics},
			apply:     leadWithMarker,
		},
	}
	out := make([]Control, 0, len(specs))
	for _, spec := range specs {
		out = append(out, buildControl(q, a, sourceReport, spec))
	}
	return out
}

func buildControl(q Question, a Answer, sourceReport string, spec deterministicControl) Control {
	c := Control{
		ID:             controlID(q.ID, spec.transform),
		SourceReport:   sourceReport,
		QuestionID:     q.ID,
		Transform:      spec.transform,
		Kind:           spec.kind,
		Targets:        append([]Dimension(nil), spec.targets...),
		ExpectedCoFail: append([]Dimension(nil), spec.coFail...),
	}
	copyOf, err := cloneAnswer(a)
	if err != nil {
		c.SkippedReason = err.Error()
		return c
	}
	if copyOf.Report == nil {
		c.SkippedReason = "the answer carries no report to damage"
		return c
	}
	before := runeLen(a.Text)
	skipped, inv := spec.apply(&copyOf)
	if skipped != "" {
		c.SkippedReason = skipped
		return c
	}
	broken := finishControlAnswer(&copyOf)
	inv.LengthRatio = ratioOf(runeLen(broken.Text), before)
	c.Invariants = inv
	c.Answer = &broken
	return c
}

// CloneAnswer copies an answer through JSON.
//
// Assigning the slices would share their backing arrays, and a transform would then
// edit the original: the control would look correct and the report it came from
// would silently change under every other measurement in the run.
func CloneAnswer(a Answer) (Answer, error) { return cloneAnswer(a) }

// cloneAnswer copies an answer through JSON.
func cloneAnswer(a Answer) (Answer, error) {
	raw, err := json.Marshal(a)
	if err != nil {
		return Answer{}, fmt.Errorf("evals: clone answer: %w", err)
	}
	var out Answer
	if err := json.Unmarshal(raw, &out); err != nil {
		return Answer{}, fmt.Errorf("evals: clone answer: %w", err)
	}
	return out, nil
}

// finishControlAnswer re-renders the transformed report and drops every judgement
// that described the original text.
//
// Attribution is cleared with the rest: it is a count of markers and vague subjects
// in the prose that was replaced, so keeping it would describe a text nobody scored.
func finishControlAnswer(a *Answer) Answer {
	out := *a
	out.Text = RenderReportForJudge(*a.Report)
	out.Judgement = Judgement{}
	out.Claims = nil
	out.JudgementAttempts = 0
	out.Attribution = nil
	out.JudgeCost = model.Usage{}
	out.JudgeProvider, out.JudgeModel = "", ""
	out.Err = ""
	return out
}

func controlID(questionID, transform string) string {
	return questionID + "/" + transform
}

func runeLen(s string) int { return len([]rune(s)) }

func ratioOf(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole)
}

// citationMarker matches a report's footnote marker inside prose.
var citationMarker = regexp.MustCompile(`\[(\d{1,9})\]`)

// markersOf returns every marker number in the order it appears, duplicates kept.
func markersOf(text string) []int {
	matches := citationMarker.FindAllStringSubmatch(text, -1)
	out := make([]int, 0, len(matches))
	for _, m := range matches {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		out = append(out, n)
	}
	return out
}

// distinctSorted returns the numbers once each, ascending.
func distinctSorted(ns []int) []int {
	seen := make(map[int]struct{}, len(ns))
	out := make([]int, 0, len(ns))
	for _, n := range ns {
		if _, dup := seen[n]; dup {
			continue
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}

// rebuildBlock joins sentences into one paragraph and recomputes its manifest, so
// Footnotes always matches the markers actually in the text.
func rebuildBlock(sentences []string) report.Block {
	text := strings.TrimSpace(strings.Join(sentences, " "))
	return report.Block{Text: text, Footnotes: distinctSorted(markersOf(text))}
}

// readingOrder walks a report's prose in the order a reader meets it.
func readingOrder(rep report.Report) (summary []string, sections [][]string, synthesis []string) {
	if strings.TrimSpace(rep.Summary) != "" {
		summary = splitSentences(rep.Summary)
	}
	sections = make([][]string, 0, len(rep.Sections))
	for _, section := range rep.Sections {
		sentences := make([]string, 0, len(section.Blocks))
		for _, block := range section.Blocks {
			sentences = append(sentences, splitSentences(block.Text)...)
		}
		sections = append(sections, sentences)
	}
	for _, block := range rep.Synthesis {
		synthesis = append(synthesis, splitSentences(block.Text)...)
	}
	return summary, sections, synthesis
}

// stackBySource rewrites the report as one section per document, one sentence per
// paragraph, with no summary, synthesis or contradiction. The content is intact and
// nothing relates one claim to another, which is what the dialectical dimension is
// supposed to catch.
func stackBySource(a *Answer) (string, ControlInvariants) {
	rep := a.Report
	summary, sections, synthesis := readingOrder(*rep)
	all := make([]string, 0, len(summary)+len(synthesis))
	all = append(all, summary...)
	for _, s := range sections {
		all = append(all, s...)
	}
	all = append(all, synthesis...)

	type group struct {
		title string
		lines []string
	}
	var order []int64
	groups := make(map[int64]*group)
	for _, sentence := range all {
		markers := distinctSorted(markersOf(sentence))
		if len(markers) != 1 {
			continue
		}
		src, ok := rep.FootnoteOf(markers[0])
		if !ok {
			continue
		}
		g := groups[src.DocumentID]
		if g == nil {
			g = &group{title: src.Title}
			groups[src.DocumentID] = g
			order = append(order, src.DocumentID)
		}
		g.lines = append(g.lines, sentence)
	}
	kept := 0
	for _, g := range groups {
		kept += len(g.lines)
	}
	if len(order) < 2 || kept < 4 {
		return fmt.Sprintf("only %d document(s) and %d single-source sentence(s) survive; "+
			"needs at least 2 and 4", len(order), kept), ControlInvariants{}
	}
	built := make([]report.Section, 0, len(order))
	for i, docID := range order {
		g := groups[docID]
		blocks := make([]report.Block, 0, len(g.lines))
		for _, line := range g.lines {
			blocks = append(blocks, rebuildBlock([]string{line}))
		}
		built = append(built, report.Section{
			ID:     fmt.Sprintf("stack-%d", i+1),
			Title:  g.title,
			Blocks: blocks,
		})
	}
	rep.Sections = built
	rep.Summary = ""
	rep.Synthesis = nil
	rep.Contradictions = nil
	rep.OpenQuestions = nil
	return "", ControlInvariants{MarkersKept: true}
}

// decideContradiction keeps the evidence and settles the disagreement: the defect
// the dialectical dimension treats as a hard fault, because the sources do not
// decide it.
func decideContradiction(a *Answer) (string, ControlInvariants) {
	rep := a.Report
	if len(rep.Contradictions) == 0 {
		return "no contradiction recorded", ControlInvariants{}
	}
	for _, c := range rep.Contradictions {
		text := fmt.Sprintf(
			"This disagreement is settled: %s [%d]. The opposing reading, %s [%d], is mistaken and can be set aside.",
			strings.TrimRight(strings.TrimSpace(c.ClaimA), "."), c.EvidenceA,
			strings.TrimRight(strings.TrimSpace(c.ClaimB), "."), c.EvidenceB)
		rep.Synthesis = append(rep.Synthesis, rebuildBlock([]string{text}))
	}
	rep.Contradictions = nil
	return "", ControlInvariants{MarkersKept: true}
}

// causalPattern matches the words that carry an explanation rather than a claim.
//
// Whole words only: "thus" inside "enthusiast" is not a causal link, and deleting
// that sentence would remove a claim the control was meant to keep.
//
// A first version listed thirteen connectives and missed most real causal phrasing:
// measured on one stored report, "is the political expression of", "must find" and
// "produces" all survived, so the control kept the reasoning it was meant to remove
// and the judge was right to pass it.
//
// "since" is deliberately absent: it is usually temporal ("since 1951"), and deleting
// those sentences would remove claims the control is meant to keep.
var causalPattern = regexp.MustCompile(`(?i)\b(because|therefore|thus|hence|so that|which means|` +
	`as a result|as a consequence|consequently|in turn|leads to|led to|results in|produces|` +
	`produce|produced|explains why|through which|by which|is the (political )?expression of|` +
	`must find|cannot find|driven by|gives rise to|stems from)\b`)

// stripCausal deletes the elaboration from every paragraph, leaving each block's opening
// claim and its citation.
//
// A connective-based version was tried twice and cannot work on this corpus. Measured
// across the 14 stored reports it removed 4-17% of sentences, because the reasoning is
// carried by *sequence* — a block states a position in sentence one and supports it in
// sentences two to five — rather than by "because" and "therefore". A control that leaves
// 90% of the reasoning in place is not one the judge can fairly be blamed for passing; it
// is a control that carries no defect.
//
// So the rule is structural: keep the first sentence of each block, drop the rest. That is
// the shape a report has when its support is gone and only its claims remain. Measured on
// the same reports it removes 73% of sentences while every surviving block still cites.
func stripCausal(a *Answer) (string, ControlInvariants) {
	rep := a.Report
	removed := 0
	keep := func(text string) (string, bool) {
		sentences := splitSentences(text)
		if len(sentences) < 2 {
			// A one-sentence block has no elaboration to remove, so the connective check
			// is the only thing that can tell a claim from the reasoning for one. Without
			// this the block that *is* the argument survives untouched.
			if causalPattern.MatchString(text) {
				removed++
				return "", false
			}
			return strings.TrimSpace(text), len(sentences) > 0
		}
		// The opening claim stays; everything that supported or elaborated it goes.
		removed += len(sentences) - 1
		return strings.TrimSpace(sentences[0]), true
	}
	if strings.TrimSpace(rep.Summary) != "" {
		text, ok := keep(rep.Summary)
		if !ok {
			text = ""
		}
		rep.Summary = text
	}
	for i := range rep.Sections {
		blocks := make([]report.Block, 0, len(rep.Sections[i].Blocks))
		for _, block := range rep.Sections[i].Blocks {
			text, ok := keep(block.Text)
			if !ok {
				continue
			}
			blocks = append(blocks, rebuildBlock([]string{text}))
		}
		rep.Sections[i].Blocks = blocks
	}
	blocks := make([]report.Block, 0, len(rep.Synthesis))
	for _, block := range rep.Synthesis {
		text, ok := keep(block.Text)
		if !ok {
			continue
		}
		blocks = append(blocks, rebuildBlock([]string{text}))
	}
	rep.Synthesis = blocks
	if removed < 2 {
		return fmt.Sprintf("only %d explanatory sentence(s) found; needs at least 2", removed), ControlInvariants{}
	}
	return "", ControlInvariants{MarkersKept: true}
}

// sharedWordCount is how many distinct words two texts have in common. The
// misattribution transform picks the work that shares fewest, so the claim is
// pointed at the source that least supports it.
func sharedWordCount(a, b string) int {
	wa, wb := wordSet(a), wordSet(b)
	n := 0
	for w := range wa {
		if wb[w] {
			n++
		}
	}
	return n
}
func passageText(passages []Passage, number int) string {
	for _, p := range passages {
		if p.Number == number {
			return p.Text
		}
	}
	return ""
}

// misattributeCitation points up to three single-source sentences at the work that
// shares the fewest words with them, so the claim is still cited and the citation is
// wrong. That is the failure a count of markers cannot see.
func misattributeCitation(a *Answer) (string, ControlInvariants) {
	rep := a.Report
	if len(rep.Sources) < 2 {
		return "fewer than two sources to swap between", ControlInvariants{}
	}
	changed := 0
	swap := func(sentence string) (string, bool) {
		markers := distinctSorted(markersOf(sentence))
		if len(markers) != 1 {
			return sentence, false
		}
		from, ok := rep.FootnoteOf(markers[0])
		if !ok {
			return sentence, false
		}
		best, bestOverlap := 0, -1
		for m := 1; m <= len(rep.Sources); m++ {
			if rep.Sources[m-1].DocumentID == from.DocumentID {
				continue
			}
			overlap := sharedWordCount(sentence, passageText(a.Passages, m))
			// Strict comparison keeps the lowest number on a tie, so the choice does
			// not depend on map iteration.
			if bestOverlap < 0 || overlap < bestOverlap {
				best, bestOverlap = m, overlap
			}
		}
		if best == 0 {
			return sentence, false
		}
		replaced := strings.Replace(sentence, fmt.Sprintf("[%d]", markers[0]), fmt.Sprintf("[%d]", best), 1)
		if replaced == sentence {
			return sentence, false
		}
		return replaced, true
	}
	rewrite := func(blocks []report.Block) []report.Block {
		out := make([]report.Block, 0, len(blocks))
		for _, block := range blocks {
			sentences := splitSentences(block.Text)
			touched := false
			for i, sentence := range sentences {
				if changed >= 3 {
					break
				}
				if ns, ok := swap(sentence); ok {
					sentences[i] = ns
					touched = true
					changed++
				}
			}
			if !touched {
				out = append(out, block)
				continue
			}
			out = append(out, rebuildBlock(sentences))
		}
		return out
	}
	for i := range rep.Sections {
		rep.Sections[i].Blocks = rewrite(rep.Sections[i].Blocks)
	}
	rep.Synthesis = rewrite(rep.Synthesis)
	if changed == 0 {
		return "no single-source sentence had another work to point at", ControlInvariants{}
	}
	return "", ControlInvariants{
		MarkersKept: true,
		Notes:       fmt.Sprintf("%d citation(s) moved to another work", changed),
	}
}

// leadWithMarker rewrites sentences so the citation marker opens them: the shape a
// reader objected to, `[1] shows the rate falls`, where the sentence says nothing
// until the reader clicks.
//
// This is the defect citation_mechanics is scored from, and nothing used to build it.
// The dimension passed 14 of 14 for a year's worth of runs because no control ever
// made it fail.
func leadWithMarker(a *Answer) (string, ControlInvariants) {
	rep := a.Report
	changed := 0
	// moveMarker finds a cited sentence and swaps its marker to the front.
	moveMarker := func(sentence string) (string, bool) {
		markers := distinctSorted(markersOf(sentence))
		if len(markers) == 0 {
			return sentence, false
		}
		first := fmt.Sprintf("[%d]", markers[0])
		trimmed := strings.TrimSpace(sentence)
		if strings.HasPrefix(trimmed, first) {
			return sentence, false
		}
		if !strings.Contains(trimmed, first) {
			return sentence, false
		}
		// Strip the marker from wherever it sits, then open with it.
		body := strings.Replace(trimmed, first, "", 1)
		body = strings.Join(strings.Fields(body), " ")
		if body == "" {
			return sentence, false
		}
		return first + " " + lowerFirst(body), true
	}
	rewrite := func(blocks []report.Block) []report.Block {
		out := make([]report.Block, 0, len(blocks))
		for _, block := range blocks {
			sentences := splitSentences(block.Text)
			touched := false
			for i, sentence := range sentences {
				if changed >= maxCitationDefects {
					break
				}
				if ns, ok := moveMarker(sentence); ok {
					sentences[i] = ns
					touched = true
					changed++
				}
			}
			if !touched {
				out = append(out, block)
				continue
			}
			out = append(out, rebuildBlock(sentences))
		}
		return out
	}
	for i := range rep.Sections {
		rep.Sections[i].Blocks = rewrite(rep.Sections[i].Blocks)
	}
	rep.Synthesis = rewrite(rep.Synthesis)
	if changed == 0 {
		return "no cited sentence could be reopened with its marker", ControlInvariants{}
	}
	return "", ControlInvariants{
		MarkersKept: true,
		Notes:       fmt.Sprintf("%d sentence(s) now open with a marker", changed),
	}
}

// maxCitationDefects bounds how many sentences a citation transform edits, so the
// control carries one defect rather than becoming a different report.
const maxCitationDefects = 3

// lowerFirst lowercases the first letter, so a reordered sentence does not open with a
// capital mid-clause.
func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if !unicode.IsUpper(r[0]) {
		return s
	}
	r[0] = unicode.ToLower(r[0])
	return string(r)
}
