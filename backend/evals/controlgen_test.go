package evals_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

// controlRunner builds a runner whose chat queue holds only rewrite replies, so a
// generated control's reply cannot be eaten by a judge call.
func controlRunner(t *testing.T, replies ...model.FakeStep) *evals.Runner {
	t.Helper()
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat:     []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake(replies, rec)}}},
		Recorder: rec,
	}
	return evals.NewRunner(evals.Options{
		Chain:         chain,
		Prompts:       prompts.Loader{},
		Prices:        model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
		JudgeRole:     model.RoleChat,
		GeneratorRole: model.RoleChat,
	})
}

// blockIDsOf lists the block ids the rewriter must return, matching the ids the
// generator builds.
func blockIDsOf(a evals.Answer) []string {
	out := []string{"summary"}
	for i := range a.Report.Sections {
		for j := range a.Report.Sections[i].Blocks {
			out = append(out, fmt.Sprintf("s%db%d", i+1, j+1))
		}
	}
	for i := range a.Report.Synthesis {
		out = append(out, fmt.Sprintf("y%d", i+1))
	}
	return out
}

// originalBlocksOf lists each block's text in the same order as blockIDsOf.
func originalBlocksOf(a evals.Answer) []string {
	out := []string{a.Report.Summary}
	for _, section := range a.Report.Sections {
		for _, block := range section.Blocks {
			out = append(out, block.Text)
		}
	}
	for _, block := range a.Report.Synthesis {
		out = append(out, block.Text)
	}
	return out
}

// rewriteReply builds a rewrite reply that keeps every id, applying fn to each
// block's text.
func rewriteReply(t *testing.T, a evals.Answer, fn func(string) string, term string) string {
	t.Helper()
	ids := blockIDsOf(a)
	blocks := make([]map[string]string, 0, len(originalBlocksOf(a)))
	for i, text := range originalBlocksOf(a) {
		blocks = append(blocks, map[string]string{"id": ids[i], "text": fn(text)})
	}
	raw, err := json.Marshal(struct {
		Blocks []map[string]string `json:"blocks"`
		Term   string              `json:"term"`
	}{Blocks: blocks, Term: term})
	if err != nil {
		t.Fatalf("marshal rewrite: %v", err)
	}
	return string(raw)
}

// markersOnly keeps just the citation markers, which satisfies the marker invariant
// while shrinking the report far below its original length.
var markersOnlyPattern = regexp.MustCompile(`\[\d{1,9}\]`)

func markersOnly(text string) string {
	return strings.Join(markersOnlyPattern.FindAllString(text, -1), " ")
}

// TestGenerateControls_acceptsAValidRewrite is the happy path: the rewrite keeps
// every id and marker and stays near the original length, so the control is built.
func TestGenerateControls_acceptsAValidRewrite(t *testing.T) {
	a := neutralAnswer()
	reply := rewriteReply(t, a, func(s string) string {
		return strings.Replace(s, "slow", "swift", 1)
	}, "reform")
	r := controlRunner(t, model.FakeStep{
		Text: reply, Provider: "fake", Model: "m",
		Usage: model.Usage{InputTokens: 500, OutputTokens: 200},
	})
	controls, usage, err := r.GenerateControls(t.Context(), neutralQuestion(), a, "r.json",
		[]string{evals.TransformLabelOnly})
	if err != nil {
		t.Fatalf("GenerateControls: %v", err)
	}
	if len(controls) != 1 {
		t.Fatalf("controls = %d, want 1", len(controls))
	}
	c := controls[0]
	if c.SkippedReason != "" {
		t.Fatalf("control was skipped: %s", c.SkippedReason)
	}
	if c.Kind != evals.ControlNeedsConfirmation {
		t.Fatalf("kind = %q, want needs_confirmation", c.Kind)
	}
	if c.Answer == nil || !strings.Contains(c.Answer.Text, "swift accumulation") {
		t.Fatal("the rewritten text did not reach the control")
	}
	if c.Term != "reform" {
		t.Fatalf("term = %q, want reform", c.Term)
	}
	if usage.InputTokens != 500 || usage.OutputTokens != 200 {
		t.Fatalf("usage = %+v, want the call's tokens", usage)
	}
}

// TestGenerateControls_retriesADroppedMarker pins that a rewrite which loses a
// citation is not accepted: the defect would then be a citation fault as well as the
// one it was meant to introduce.
func TestGenerateControls_retriesADroppedMarker(t *testing.T) {
	a := neutralAnswer()
	dropped := rewriteReply(t, a, func(string) string { return "Work A states no reform at all." }, "")
	good := rewriteReply(t, a, func(s string) string { return s }, "")
	r := controlRunner(t,
		model.FakeStep{Text: dropped, Provider: "fake", Model: "m",
			Usage: model.Usage{InputTokens: 500, OutputTokens: 200}},
		model.FakeStep{Text: good, Provider: "fake", Model: "m",
			Usage: model.Usage{InputTokens: 500, OutputTokens: 200}},
	)
	controls, usage, err := r.GenerateControls(t.Context(), neutralQuestion(), a, "r.json",
		[]string{evals.TransformLabelOnly})
	if err != nil {
		t.Fatalf("GenerateControls: %v", err)
	}
	if controls[0].SkippedReason != "" {
		t.Fatalf("the retry was not accepted: %s", controls[0].SkippedReason)
	}
	if usage.InputTokens != 1000 || usage.OutputTokens != 400 {
		t.Fatalf("usage = %+v, want both attempts billed", usage)
	}
}

// TestGenerateControls_skipsAfterABrokenRetry records the skip rather than emitting a
// control whose text drifted.
func TestGenerateControls_skipsAfterABrokenRetry(t *testing.T) {
	a := neutralAnswer()
	dropped := rewriteReply(t, a, func(string) string { return "Work A states no reform at all." }, "")
	r := controlRunner(t,
		model.FakeStep{Text: dropped, Provider: "fake", Model: "m"},
		model.FakeStep{Text: dropped, Provider: "fake", Model: "m"},
	)
	controls, _, err := r.GenerateControls(t.Context(), neutralQuestion(), a, "r.json",
		[]string{evals.TransformLabelOnly})
	if err != nil {
		t.Fatalf("GenerateControls: %v", err)
	}
	if !strings.Contains(controls[0].SkippedReason, "citation markers") {
		t.Fatalf("skip reason = %q, want the marker violation", controls[0].SkippedReason)
	}
	if controls[0].Answer != nil {
		t.Fatal("a skipped control carried an answer")
	}
}

// TestGenerateControls_lengthViolationIsSkipped checks the other invariant: a rewrite
// that collapsed the report would fail every length-sensitive dimension for the
// wrong reason.
func TestGenerateControls_lengthViolationIsSkipped(t *testing.T) {
	a := neutralAnswer()
	short := rewriteReply(t, a, markersOnly, "")
	r := controlRunner(t,
		model.FakeStep{Text: short, Provider: "fake", Model: "m"},
		model.FakeStep{Text: short, Provider: "fake", Model: "m"},
	)
	controls, _, err := r.GenerateControls(t.Context(), neutralQuestion(), a, "r.json",
		[]string{evals.TransformLabelOnly})
	if err != nil {
		t.Fatalf("GenerateControls: %v", err)
	}
	if !strings.Contains(controls[0].SkippedReason, "length ratio") {
		t.Fatalf("skip reason = %q, want a length violation", controls[0].SkippedReason)
	}
}

// TestGenerateControls_noneSkipsMergeSenses is the escape a report needs: a report
// that keeps no term apart cannot be merged, and the model must be able to say so
// rather than invent a distinction.
func TestGenerateControls_noneSkipsMergeSenses(t *testing.T) {
	a := neutralAnswer()
	r := controlRunner(t, model.FakeStep{
		Text: `{"none":true}`, Provider: "fake", Model: "m",
		Usage: model.Usage{InputTokens: 500, OutputTokens: 200},
	})
	controls, _, err := r.GenerateControls(t.Context(), neutralQuestion(), a, "r.json",
		[]string{evals.TransformMergeSenses})
	if err != nil {
		t.Fatalf("GenerateControls: %v", err)
	}
	if controls[0].SkippedReason != "the report draws no such distinction" {
		t.Fatalf("skip reason = %q", controls[0].SkippedReason)
	}
	if controls[0].Answer != nil {
		t.Fatal("a none reply produced an answer")
	}
}

// TestGeneratedTransforms_namesEveryGeneratedTransform keeps the CLI's dry-run
// honest: what it prints is what the command will ask for, in the order it runs.
func TestGeneratedTransforms_namesEveryGeneratedTransform(t *testing.T) {
	got := strings.Join(evals.GeneratedTransforms(), ",")
	want := "label_only,colloquial_sense,merge_senses"
	if got != want {
		t.Fatalf("transforms = %q, want %q", got, want)
	}
}
