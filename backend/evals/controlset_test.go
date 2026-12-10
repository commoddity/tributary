package evals_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// writeReport writes a stored run to dir and returns its path.
//
// The run is shaped like a research comparison, because that is where the research
// arm stores its answers, and a loader that only read Report.Questions would find
// nothing there.
func writeReport(t *testing.T, dir string) string {
	t.Helper()
	a := neutralAnswer()
	rep := evals.Report{
		Set:         "neutral",
		StartedAt:   "2026-01-01T00:00:00Z",
		QuestionSet: []evals.Question{neutralQuestion()},
		Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{{
			Baseline: evals.BaselineResearch,
			Answers:  []evals.Answer{a},
		}}},
	}
	rep.Finish()
	raw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	path := filepath.Join(dir, "report.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write report: %v", err)
	}
	return path
}

// TestLoadOriginals_readsTheComparisonAnswers checks the loader finds an answer
// where the research arm actually stores it, and pairs it with the question the run
// recorded.
func TestLoadOriginals_readsTheComparisonAnswers(t *testing.T) {
	path := writeReport(t, t.TempDir())
	questions, answers, err := evals.LoadOriginals(path)
	if err != nil {
		t.Fatalf("LoadOriginals: %v", err)
	}
	if len(answers) != 1 || len(questions) != 1 {
		t.Fatalf("got %d questions and %d answers, want 1 and 1", len(questions), len(answers))
	}
	if answers[0].QuestionID != "q-neutral" {
		t.Fatalf("question id = %q", answers[0].QuestionID)
	}
	if answers[0].Report == nil {
		t.Fatal("the answer lost its report")
	}
	if questions[0].Question != "How did the change happen?" {
		t.Fatalf("question = %q", questions[0].Question)
	}
}

// TestLoadOriginals_skipsAnswersWithoutAReport keeps a plain-model answer out of the
// control set: there is no report structure to break.
func TestLoadOriginals_skipsAnswersWithoutAReport(t *testing.T) {
	a := neutralAnswer()
	a.Report = nil
	rep := evals.Report{
		Set:         "neutral",
		QuestionSet: []evals.Question{neutralQuestion()},
		Questions:   []evals.Answer{a},
	}
	raw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "report.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, _, err := evals.LoadOriginals(path); err == nil {
		t.Fatal("expected an error when no answer has a report")
	}
}

// TestWriteControlSet_writesTheThreeFiles pins the file set the judge command reads.
func TestWriteControlSet_writesTheThreeFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "controls")
	set := evals.ControlSet{
		SourceReports: []string{"r.json"},
		CreatedAt:     "2026-01-01T00:00:00Z",
		Questions:     []evals.Question{neutralQuestion()},
		Originals:     []evals.Answer{neutralAnswer()},
		Items:         evals.BuildDeterministicControls(neutralQuestion(), neutralAnswer(), "r.json"),
	}
	if err := evals.WriteControlSet(dir, set); err != nil {
		t.Fatalf("WriteControlSet: %v", err)
	}
	for _, name := range []string{evals.ControlSetFile, evals.SpotCheckFile, evals.ConfirmationsFile} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s was not written: %v", name, err)
		}
	}
	back, err := evals.ReadControlSet(dir)
	if err != nil {
		t.Fatalf("ReadControlSet: %v", err)
	}
	if len(back.Items) != len(set.Items) {
		t.Fatalf("items = %d, want %d", len(back.Items), len(set.Items))
	}
	if len(back.Originals) != 1 {
		t.Fatalf("originals = %d, want 1", len(back.Originals))
	}
}

// TestWriteControlSet_keepsGeneratedControls is the property that makes a before and
// after comparison a measurement: re-running make must not replace the generated text
// with a fresh rewrite, or the second judgement scores different reports.
func TestWriteControlSet_keepsGeneratedControls(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "controls")
	a := neutralAnswer()
	broken, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	kept := evals.Control{
		ID: "q-neutral/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
		Kind:    evals.ControlNeedsConfirmation,
		Targets: []evals.Dimension{evals.DimAnalyticDepth},
		Term:    "kept-from-the-first-build",
		// A model-written control carries the brief that wrote it. The empty version is
		// reserved for code output, which a rebuild must always replace.
		GeneratorVersion: "v4",
		Answer:           &broken,
	}
	first := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items:     []evals.Control{kept},
	}
	if err := evals.WriteControlSet(dir, first); err != nil {
		t.Fatalf("first write: %v", err)
	}

	// A rebuild produces a deterministic control and a fresh, different generated one.
	fresh := evals.Control{
		ID: "q-neutral/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
		Kind:    evals.ControlNeedsConfirmation,
		Targets: []evals.Dimension{evals.DimAnalyticDepth},
		Term:    "second-build",
		// Same brief, so the stored text is kept rather than replaced.
		GeneratorVersion: "v4",
		Answer:           &broken,
	}
	second := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items:     append([]evals.Control{fresh}, evals.BuildDeterministicControls(neutralQuestion(), a, "r.json")...),
	}
	if err := evals.WriteControlSet(dir, second); err != nil {
		t.Fatalf("second write: %v", err)
	}
	back, err := evals.ReadControlSet(dir)
	if err != nil {
		t.Fatalf("ReadControlSet: %v", err)
	}
	var found bool
	for _, c := range back.Items {
		if c.ID != "q-neutral/label_only" {
			continue
		}
		found = true
		if c.Term != "kept-from-the-first-build" {
			t.Fatalf("generated control was replaced: term = %q", c.Term)
		}
	}
	if !found {
		t.Fatal("the generated control disappeared")
	}
}

// TestWriteControlSet_keepsTransformsItDidNotRegenerate is the regression for a rebuild
// that silently deleted the rest of the set.
//
// Changing one transform's brief regenerates that transform only. The old code kept a
// previous control only when the fresh build contained one with the same id, so every
// control of an unregenerated transform vanished — along with any measurement built on
// it, and any confirmation a person had written.
func TestWriteControlSet_keepsTransformsItDidNotRegenerate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "controls")
	a := neutralAnswer()
	broken, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	kept := evals.Control{
		ID: "q-neutral/merge_senses", QuestionID: "q-neutral", Transform: evals.TransformMergeSenses,
		Kind:    evals.ControlNeedsConfirmation,
		Targets: []evals.Dimension{evals.DimSenseAccuracy},
		Term:    "kept-sense-control",
		Answer:  &broken,
	}
	first := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items:     []evals.Control{kept},
	}
	if err := evals.WriteControlSet(dir, first); err != nil {
		t.Fatalf("first write: %v", err)
	}

	// The rebuild regenerates label_only only, which is what a brief change to one
	// transform requires.
	fresh := evals.Control{
		ID: "q-neutral/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
		Kind:    evals.ControlNeedsConfirmation,
		Targets: []evals.Dimension{evals.DimAnalyticDepth},
		Term:    "regenerated",
		Answer:  &broken,
	}
	second := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items:     []evals.Control{fresh},
	}
	if err := evals.WriteControlSet(dir, second); err != nil {
		t.Fatalf("second write: %v", err)
	}
	back, err := evals.ReadControlSet(dir)
	if err != nil {
		t.Fatalf("ReadControlSet: %v", err)
	}
	var foundKept, foundFresh bool
	for _, c := range back.Items {
		switch c.ID {
		case "q-neutral/merge_senses":
			foundKept = true
			if c.Term != "kept-sense-control" {
				t.Fatalf("an unregenerated control was replaced: term = %q", c.Term)
			}
		case "q-neutral/label_only":
			foundFresh = true
		}
	}
	if !foundKept {
		t.Fatal("a control of a transform that was not regenerated disappeared")
	}
	if !foundFresh {
		t.Fatal("the regenerated control did not land")
	}
}

// TestWriteControlSet_keepsAnswersAlreadyWritten is the regression for a rebuild that
// blanked a person's review.
//
// `make` rewrites confirmations.yaml from the template on every run. It used to do so
// unconditionally, so rebuilding the set — which a new transform requires — silently
// discarded every yes and no. The confirmations are the only human judgement in the
// measurement, and there is no way to recover them from the file once blanked.
func TestWriteControlSet_keepsAnswersAlreadyWritten(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "controls")
	a := neutralAnswer()
	broken, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	item := evals.Control{
		ID: "q-neutral/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
		Kind:    evals.ControlNeedsConfirmation,
		Targets: []evals.Dimension{evals.DimAnalyticDepth},
		Answer:  &broken,
	}
	set := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items:     []evals.Control{item},
	}
	if err := evals.WriteControlSet(dir, set); err != nil {
		t.Fatalf("first write: %v", err)
	}
	doc := "controls:\n  q-neutral/label_only: \"yes\"\n"
	if err := os.WriteFile(filepath.Join(dir, evals.ConfirmationsFile), []byte(doc), 0o644); err != nil {
		t.Fatalf("write confirmations: %v", err)
	}
	if err := evals.WriteControlSet(dir, set); err != nil {
		t.Fatalf("second write: %v", err)
	}
	got, err := evals.ReadConfirmations(dir)
	if err != nil {
		t.Fatalf("ReadConfirmations: %v", err)
	}
	if got["q-neutral/label_only"] != "yes" {
		t.Fatalf("a rebuild blanked the review: %v", got)
	}
}

// TestRenderSpotCheck_statesNoVerdict keeps the review honest: a sheet that says
// which answer is worse would be confirming itself rather than asking a person.
func TestRenderSpotCheck_statesNoVerdict(t *testing.T) {
	a := neutralAnswer()
	broken, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	broken.Report.Summary = "A rewritten summary with no explanation at all."
	broken.Text = evals.RenderReportForJudge(*broken.Report)
	set := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{{
			ID: "q-neutral/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
			Kind:    evals.ControlNeedsConfirmation,
			Targets: []evals.Dimension{evals.DimAnalyticDepth},
			Answer:  &broken,
		}},
	}
	sheet := evals.RenderSpotCheck(set)
	for _, want := range []string{"label_only", "Analytic depth", "before", "after", "yes or no"} {
		if !strings.Contains(sheet, want) {
			t.Fatalf("sheet does not contain %q:\n%s", want, sheet)
		}
	}
	for _, forbidden := range []string{"PASS", "FAIL", "score:", "the judge said"} {
		if strings.Contains(sheet, forbidden) {
			t.Fatalf("sheet contains the verdict word %q:\n%s", forbidden, sheet)
		}
	}
}

// TestRenderSpotCheck_groupsByMechanism puts every control of one rewrite type
// together, because a person decides what a fault means once and then applies that
// decision to the whole group. Interleaving types made every entry a context switch.
func TestRenderSpotCheck_groupsByMechanism(t *testing.T) {
	a := neutralAnswer()
	broken := a
	set := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{
			{ID: "a/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
				Kind: evals.ControlNeedsConfirmation, Targets: []evals.Dimension{evals.DimAnalyticDepth}, Answer: &broken},
			{ID: "b/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
				Kind: evals.ControlNeedsConfirmation, Targets: []evals.Dimension{evals.DimAnalyticDepth}, Answer: &broken},
			{ID: "a/merge_senses", QuestionID: "q-neutral", Transform: evals.TransformMergeSenses,
				Kind: evals.ControlNeedsConfirmation, Targets: []evals.Dimension{evals.DimSenseAccuracy}, Answer: &broken},
		},
	}
	sheet := evals.RenderSpotCheck(set)
	// Analytic depth comes first because it is the dimension with no by-construction
	// controls behind it, so it is the one blocking a measurement.
	firstDepth := strings.Index(sheet, "`label_only` on")
	firstSense := strings.Index(sheet, "`merge_senses` on")
	if firstDepth < 0 || firstSense < 0 {
		t.Fatalf("expected both mechanisms in the sheet:\n%s", sheet)
	}
	if firstDepth > firstSense {
		t.Fatal("label_only should come before merge_senses")
	}
	// Both label_only entries precede the merge_senses entry.
	lastDepth := strings.LastIndex(sheet, "`label_only` on")
	if lastDepth > firstSense {
		t.Fatalf("a label_only entry came after merge_senses:\n%s", sheet)
	}
}

// TestRenderControlSheet_keepsAnswersAlreadyWritten pins that re-ordering the sheet
// never costs a reviewer the work they had done.
func TestRenderControlSheet_keepsAnswersAlreadyWritten(t *testing.T) {
	dir := t.TempDir()
	a := neutralAnswer()
	broken := a
	set := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{
			{ID: "a/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
				Kind: evals.ControlNeedsConfirmation, Targets: []evals.Dimension{evals.DimAnalyticDepth}, Answer: &broken},
			{ID: "b/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
				Kind: evals.ControlNeedsConfirmation, Targets: []evals.Dimension{evals.DimAnalyticDepth}, Answer: &broken},
		},
	}
	if err := evals.WriteControlSet(dir, set); err != nil {
		t.Fatalf("WriteControlSet: %v", err)
	}
	doc := "controls:\n  a/label_only: \"yes\"\n  b/label_only: \"\"\n"
	if err := os.WriteFile(filepath.Join(dir, evals.ConfirmationsFile), []byte(doc), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := evals.RenderControlSheet(dir); err != nil {
		t.Fatalf("RenderControlSheet: %v", err)
	}
	got, err := evals.ReadConfirmations(dir)
	if err != nil {
		t.Fatalf("ReadConfirmations: %v", err)
	}
	if got["a/label_only"] != "yes" {
		t.Fatalf("a written answer was lost: %v", got)
	}
	if got["b/label_only"] != "" {
		t.Fatalf("a blank was filled in: %v", got)
	}
}

// TestReadConfirmations_treatsAnEmptyAnswerAsUnreviewed stops a blank line in the
// file from counting as an approval.
func TestReadConfirmations_treatsAnEmptyAnswerAsUnreviewed(t *testing.T) {
	dir := t.TempDir()
	doc := "controls:\n  a/one: \"\"\n  b/two: \"yes\"\n  c/three: NO\n"
	if err := os.WriteFile(filepath.Join(dir, evals.ConfirmationsFile), []byte(doc), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := evals.ReadConfirmations(dir)
	if err != nil {
		t.Fatalf("ReadConfirmations: %v", err)
	}
	if got["a/one"] != "" {
		t.Fatalf("empty answer = %q, want empty", got["a/one"])
	}
	if got["b/two"] != "yes" {
		t.Fatalf("yes = %q", got["b/two"])
	}
	if got["c/three"] != "no" {
		t.Fatalf("uppercase NO = %q, want no", got["c/three"])
	}
}

// TestWithinPrivateOut pins the path rule the commands share.
func TestWithinPrivateOut(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{evals.PrivateOutDir + "/controls/x", true},
		{evals.PrivateOutDir, true},
		{"docs", false},
		{"", false},
		{evals.PrivateOutDir + "/../..", false},
	}
	for _, tt := range tests {
		if got := evals.WithinPrivateOut(tt.path); got != tt.want {
			t.Fatalf("WithinPrivateOut(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

// itoa renders a small positive integer, so a test can find "## 2." without fmt.
func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
