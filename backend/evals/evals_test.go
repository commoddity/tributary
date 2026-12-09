package evals_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestParse_valid(t *testing.T) {
	set, err := evals.Parse([]byte(`
name: sample
judging_only: true
questions:
  - id: q1
    question: What is X?
    kind: theory
    class: general
    notes: It must contain Y.
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(set.Questions) != 1 || set.Questions[0].ID != "q1" {
		t.Fatalf("questions = %+v", set.Questions)
	}
	if got := set.Kinds(); len(got) != 1 || got[0] != evals.KindTheory {
		t.Fatalf("kinds = %v", got)
	}
}

// TestParse_rejections covers the validation that keeps a run from quietly
// shrinking: every rejection must name the question, because a set is edited by
// hand and the report's denominators depend on it.
func TestParse_rejections(t *testing.T) {
	base := func(body string) []byte {
		return []byte("name: s\njudging_only: true\nquestions:\n" + body)
	}
	tests := []struct {
		name string
		raw  []byte
		want string
	}{
		{
			name: "no name",
			raw:  []byte("judging_only: true\nquestions:\n  - id: q\n    question: x\n    kind: lookup\n    class: general\n    notes: n\n"),
			want: "no name",
		},
		{
			name: "no questions",
			raw:  []byte("name: s\nquestions: []\n"),
			want: "no questions",
		},
		{
			name: "missing id",
			raw:  base("  - question: x\n    kind: lookup\n    class: general\n    notes: n\n"),
			want: "missing id",
		},
		{
			name: "duplicate id",
			raw:  base("  - id: q\n    question: x\n    kind: lookup\n    class: general\n    notes: n\n  - id: q\n    question: y\n    kind: lookup\n    class: general\n    notes: n\n"),
			want: `question "q": duplicate id`,
		},
		{
			name: "missing question",
			raw:  base("  - id: q\n    kind: lookup\n    class: general\n    notes: n\n"),
			want: `question "q": missing question`,
		},
		{
			name: "unknown kind",
			raw:  base("  - id: q\n    question: x\n    kind: vibes\n    class: general\n    notes: n\n"),
			want: `unknown kind "vibes"`,
		},
		{
			name: "missing notes",
			raw:  base("  - id: q\n    question: x\n    kind: lookup\n    class: general\n"),
			want: "missing notes",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := evals.Parse(tt.raw)
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func TestLoad_shippedTheorySet(t *testing.T) {
	set, err := evals.Load(filepath.Join("theory", "questions.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(set.Questions) < 8 {
		t.Fatalf("questions = %d, want at least 8", len(set.Questions))
	}
	// The question this set exists for must be present and must carry notes,
	// since without a standard the judge has nothing to score against.
	found := false
	for _, q := range set.Questions {
		if q.ID == "socialisation-organic-composition" {
			found = true
			if len(q.Notes) < 200 {
				t.Fatal("the socialisation question's notes are too thin to judge against")
			}
		}
	}
	if !found {
		t.Fatal("the socialisation question is missing from the set")
	}
}

// validJudgement is a complete research-mode judgement: the full judged rubric is
// the strictest contract, so a fixture that satisfies it satisfies every question.
//
// A reading dimension is answered with a verdict per named check rather than one
// holistic pass, and each requirement quotes the harness answer so code verifies it.
// Section fidelity is the deliberately failing dimension: it is not a reading
// dimension, so one plain verdict is its whole shape.
func validJudgement() string {
	q := evals.Question{Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch}
	dims := evals.JudgeDimensionsFor(q)
	verdicts := make([]string, 0, len(dims))
	for _, d := range dims {
		if evals.IsReadingDimension(d) {
			verdicts = append(verdicts, readingVerdictForTest(q, d))
			continue
		}
		pass := "true"
		note := "holds"
		if d == evals.DimSectionFidelity {
			pass = "false"
			note = "claim 2 not in passage"
		}
		verdicts = append(verdicts, `{"dimension":"`+string(d)+`","pass":`+pass+`,"note":"`+note+`"}`)
	}
	return `{"verdicts":[` + strings.Join(verdicts, ",") + `],"summary":"mixed"}`
}

func TestParseJudgement(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		q := evals.Question{Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch}
		j, err := evals.ParseJudgement(validJudgement())
		if err != nil {
			t.Fatalf("ParseJudgement: %v", err)
		}
		// The reading dimensions' levels are computed from their checks against the
		// answer, which is what the runner does after parsing.
		j, err = evals.ScoreJudgement(j, q, harnessAnswerQuote)
		if err != nil {
			t.Fatalf("ScoreJudgement: %v", err)
		}
		judged := len(evals.JudgeDimensionsFor(q))
		if j.PassCount() != judged-1 {
			t.Fatalf("pass count = %d, want %d", j.PassCount(), judged-1)
		}
		if j.Passed() {
			t.Fatal("a judgement with failures must not report passed")
		}
		failed := j.Failed()
		want := []evals.Dimension{evals.DimSectionFidelity}
		if len(failed) != len(want) {
			t.Fatalf("failed = %v, want %v", failed, want)
		}
		for i := range want {
			if failed[i] != want[i] {
				t.Fatalf("failed = %v, want %v", failed, want)
			}
		}
	})

	t.Run("fenced json is accepted", func(t *testing.T) {
		if _, err := evals.ParseJudgement("```json\n" + validJudgement() + "\n```"); err != nil {
			t.Fatalf("ParseJudgement: %v", err)
		}
	})

	// A judge that skips the dimension it finds hard would report a better score
	// than the answer earned, so a missing dimension is an error, not a pass.
	t.Run("a missing dimension is an error", func(t *testing.T) {
		raw := `{"verdicts":[{"dimension":"faithfulness","pass":true,"note":"x"}],"summary":"s"}`
		_, err := evals.ParseJudgement(raw)
		if err == nil {
			t.Fatal("expected an error")
		}
		if !strings.Contains(err.Error(), "did not score") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("a verdict without a reason is an error", func(t *testing.T) {
		raw := strings.Replace(validJudgement(), `"note":"holds"`, `"note":"  "`, 1)
		_, err := evals.ParseJudgement(raw)
		if err == nil {
			t.Fatal("expected an error")
		}
		if !strings.Contains(err.Error(), "no reason") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("an unknown dimension is an error", func(t *testing.T) {
		raw := strings.Replace(validJudgement(), `"dimension":"analytic_depth"`, `"dimension":"vibes"`, 1)
		if _, err := evals.ParseJudgement(raw); err == nil {
			t.Fatal("expected an error")
		}
	})

	// citation_form was the conflated dimension. Accepting it would put a
	// surname slip and a leading marker back on the same score.
	t.Run("the old citation_form name is rejected", func(t *testing.T) {
		raw := strings.Replace(validJudgement(), `"dimension":"citation_scholarship"`, `"dimension":"citation_form"`, 1)
		_, err := evals.ParseJudgement(raw)
		if err == nil || !strings.Contains(err.Error(), "unknown dimension") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("the judge may not score citation mechanics", func(t *testing.T) {
		raw := strings.Replace(validJudgement(), `"dimension":"citation_scholarship"`, `"dimension":"citation_mechanics"`, 1)
		_, err := evals.ParseJudgement(raw)
		if err == nil || !strings.Contains(err.Error(), "counted in code") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("a judge result without mechanics does not pass", func(t *testing.T) {
		q := evals.Question{Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch}
		raw := strings.ReplaceAll(validJudgement(), `"pass":false`, `"pass":true`)
		j, err := evals.ParseJudgement(raw)
		if err != nil {
			t.Fatalf("ParseJudgement: %v", err)
		}
		j, err = evals.ScoreJudgement(j, q, harnessAnswerQuote)
		if err != nil {
			t.Fatalf("ScoreJudgement: %v", err)
		}
		judged := evals.JudgeDimensionsFor(q)
		if j.PassCount() != len(judged) {
			t.Fatalf("pass count = %d, want %d (every judged dimension passes here)", j.PassCount(), len(judged))
		}
		if j.Passed() {
			t.Fatal("citation mechanics is attached by the runner, so a judge result alone cannot pass")
		}
	})

	t.Run("a duplicated dimension is an error", func(t *testing.T) {
		raw := strings.Replace(validJudgement(), `"dimension":"analytic_depth"`, `"dimension":"faithfulness"`, 1)
		if _, err := evals.ParseJudgement(raw); err == nil {
			t.Fatal("expected an error")
		}
	})
}

// TestFormatPassages matches the block the answer model was given, because the
// judge is asked whether a claim matches a passage's argument — which needs the
// provenance label and the whole text, not a quote.
func TestFormatPassages(t *testing.T) {
	ps := []evals.Passage{
		{
			Number: 1, Title: "Capital - Volume III", Authors: []string{"Karl Marx"}, Kind: "book",
			SourceName: "An Archive", PublishedAt: "1894-10-01",
			Section: []string{"Chapter 14. Counteracting Influences"}, Text: "The rate of profit does not fall…",
		},
		{
			Number: 2, Title: "A commentary", Authors: []string{"An Interpreter"}, Kind: "article",
			Text: "Marx says…", Truncated: true,
		},
	}
	got := evals.FormatPassages(ps)
	for _, want := range []string{
		"[1] Capital - Volume III", "Karl Marx", "book", "An Archive", "1894-10-01",
		"Chapter 14. Counteracting Influences", "The rate of profit does not fall…",
		"[2] A commentary", "An Interpreter", "extract from a longer section",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("formatted passages missing %q:\n%s", want, got)
		}
	}

	if got := evals.FormatPassages(nil); !strings.Contains(got, "no passages were supplied") {
		t.Fatalf("empty passages = %q", got)
	}
}

func TestMechanicsVerdict(t *testing.T) {
	tests := []struct {
		name    string
		leaders int
		vague   int
		pass    bool
	}{
		{name: "clean", pass: true},
		{name: "leading marker", leaders: 2, pass: false},
		{name: "vague subject", vague: 1, pass: false},
		{name: "both", leaders: 1, vague: 3, pass: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evals.MechanicsVerdict(tt.leaders, tt.vague)
			if got.Dimension != evals.DimCitationMechanics {
				t.Fatalf("dimension = %q", got.Dimension)
			}
			if got.Pass != tt.pass {
				t.Fatalf("pass = %v, want %v (%s)", got.Pass, tt.pass, got.Note)
			}
			if strings.TrimSpace(got.Note) == "" {
				t.Fatal("a mechanics verdict needs a reason, same as a judged one")
			}
			if !tt.pass && !strings.Contains(got.Note, "marker") {
				t.Fatalf("note = %q", got.Note)
			}
		})
	}
}

func TestReport_markdownAndJSON(t *testing.T) {
	report := evals.Report{
		Set: "s", Description: "d", StartedAt: "2026-01-01T00:00:00Z",
		AnswerPrompt: "v4", JudgePrompt: "v1",
		Questions: []evals.Answer{
			{
				QuestionID: "q1", Kind: evals.KindTheory, Question: "What is X?", Text: "The answer.",
				Judgement: evals.Judgement{
					Verdicts: []evals.Verdict{
						{Dimension: evals.DimFaithfulness, Pass: true, Note: "cited"},
						{Dimension: evals.DimSectionFidelity, Pass: false, Note: "says more than the passage"},
					},
					Summary: "ok",
				},
			},
			{QuestionID: "q2", Kind: evals.KindLookup, Question: "Y?", Err: "provider failed"},
		},
		Skipped: []string{"q3"},
	}
	// finish is unexported; the counts are the report writer's job, so call the
	// exported path that computes them.
	report.Finish()
	if report.PassCount != 1 || report.DimCount != 2 || report.Failed != 1 {
		t.Fatalf("totals = pass %d dim %d failed %d, want 1/2/1",
			report.PassCount, report.DimCount, report.Failed)
	}
	md := report.Markdown()
	for _, want := range []string{
		"# Evaluation: s", "q1", "q2", "Cost: $0.0000", "Failures by dimension",
		"Citation mechanics", "Citation scholarship",
		"says more than the passage", "provider failed", "q3",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown missing %q:\n%s", want, md)
		}
	}

	dir := t.TempDir()
	if err := report.Write(dir); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatalf("read report.json: %v", err)
	}
	var decoded evals.Report
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("report.json is not valid json: %v", err)
	}
	if decoded.Set != "s" || len(decoded.Questions) != 2 {
		t.Fatalf("round trip lost data: %+v", decoded)
	}
}
