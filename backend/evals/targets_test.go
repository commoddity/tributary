package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// targetsQuestion is a question with one sense term, one tension and one mechanism.
func targetsQuestion() evals.Question {
	return evals.Question{
		ID: "q-targets", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "How do the two accounts of the change differ?",
		Notes: "y",
		Targets: &evals.Targets{
			Senses: []evals.SenseTarget{{
				Term:   "nation",
				Senses: []string{"a political machine", "a colonial people", "a spiritual discipline"},
			}},
			Tensions:   []string{"the change is an awakening against a surrender of judgement"},
			Mechanisms: []string{"the movement works through the loss of shame"},
		},
	}
}

// TestParseTargets_acceptsAWellFormedBlock pins the shape a set file may use.
func TestParseTargets_acceptsAWellFormedBlock(t *testing.T) {
	body := `name: with-targets
judging_only: true
questions:
  - id: q1
    question: How do the two accounts differ?
    kind: theory
    class: general
    mode: research
    notes: It must name the disagreement.
    targets:
      senses:
        - term: nation
          senses: ["a political machine", "a colonial people"]
      tensions: ["an awakening against a surrender"]
      mechanisms: ["the movement works through shame"]
`
	set, err := evals.Parse([]byte(body))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := set.Questions[0].Targets
	if got == nil {
		t.Fatal("targets were dropped")
	}
	if len(got.Senses) != 1 || got.Senses[0].Term != "nation" || len(got.Senses[0].Senses) != 2 {
		t.Fatalf("senses = %+v", got.Senses)
	}
	if len(got.Tensions) != 1 || len(got.Mechanisms) != 1 {
		t.Fatalf("tensions = %v, mechanisms = %v", got.Tensions, got.Mechanisms)
	}
}

// TestParseTargets_rejectsASingleSense is the rule that stops a target naming no
// distinction: one sense is a definition, and a judge asked to keep it apart from
// nothing would have to invent the other side.
func TestParseTargets_rejectsASingleSense(t *testing.T) {
	body := `name: bad
judging_only: true
questions:
  - id: q1
    question: q
    kind: theory
    class: general
    mode: research
    notes: n
    targets:
      senses:
        - term: nation
          senses: ["a political machine"]
`
	_, err := evals.Parse([]byte(body))
	if err == nil {
		t.Fatal("a sense target with one sense was accepted")
	}
	if !strings.Contains(err.Error(), "at least two senses") {
		t.Fatalf("error = %v", err)
	}
}

// TestParseTargets_rejectsAnEmptyEntry pins that a blank target is refused: an empty
// string names nothing, and the judge would have to fill it in.
func TestParseTargets_rejectsAnEmptyEntry(t *testing.T) {
	tests := []struct {
		name  string
		block string
		want  string
	}{
		{
			name:  "an empty tension",
			block: "      tensions: [\"\"]\n",
			want:  "tension 1 is empty",
		},
		{
			name:  "an empty mechanism",
			block: "      mechanisms: [\"  \"]\n",
			want:  "mechanism 1 is empty",
		},
		{
			name:  "an empty sense",
			block: "      senses:\n        - term: nation\n          senses: [\"one\", \"\"]\n",
			want:  "empty sense 2",
		},
		{
			name:  "a sense target with no term",
			block: "      senses:\n        - senses: [\"one\", \"two\"]\n",
			want:  "has no term",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `name: bad
judging_only: true
questions:
  - id: q1
    question: q
    kind: theory
    class: general
    mode: research
    notes: n
    targets:
` + tt.block
			_, err := evals.Parse([]byte(body))
			if err == nil {
				t.Fatal("an empty target was accepted")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to name %q", err, tt.want)
			}
		})
	}
}

// TestParseTargets_rejectsAnUnknownKey keeps a typo from silently dropping a target:
// the decoder is strict, so "tension:" for "tensions:" is an error rather than a
// question that quietly tests nothing.
func TestParseTargets_rejectsAnUnknownKey(t *testing.T) {
	body := `name: bad
judging_only: true
questions:
  - id: q1
    question: q
    kind: theory
    class: general
    mode: research
    notes: n
    targets:
      tension: ["a"]
`
	if _, err := evals.Parse([]byte(body)); err == nil {
		t.Fatal("an unknown target key was accepted")
	}
}

// TestReadingChecksFor_numbersTargetedChecks pins the targeted check ids: a
// dialectical question with one tension asks DS-R1-1, an analytic question with one
// mechanism asks AD-R1-1, and a sense question asks SA-R1-1 per term.
func TestReadingChecksFor_numbersTargetedChecks(t *testing.T) {
	q := targetsQuestion()
	tests := []struct {
		dimension evals.Dimension
		want      string
	}{
		{evals.DimDialecticalStructure, "DS-R1-1"},
		{evals.DimAnalyticDepth, "AD-R1-1"},
		{evals.DimSenseAccuracy, "SA-R1-1"},
	}
	for _, tt := range tests {
		t.Run(string(tt.dimension), func(t *testing.T) {
			checks := evals.ReadingChecksFor(q, tt.dimension)
			found := false
			for _, c := range checks {
				if c.ID != tt.want {
					continue
				}
				found = true
				if !c.Targeted {
					t.Fatalf("%s is not marked targeted", c.ID)
				}
				if c.Kind != evals.CheckRequirement {
					t.Fatalf("%s kind = %q, want a requirement", c.ID, c.Kind)
				}
			}
			if !found {
				t.Fatalf("no %s among %v", tt.want, idsOf(checks))
			}
		})
	}
}

// TestReadingChecksFor_targetedChecksComeAfterTheAlwaysOnes keeps the prompt's order
// stable, so two replies to the same question list checks in the same order.
func TestReadingChecksFor_targetedChecksComeAfterTheAlwaysOnes(t *testing.T) {
	checks := evals.ReadingChecksFor(targetsQuestion(), evals.DimDialecticalStructure)
	got := strings.Join(idsOf(checks), ",")
	want := "DS-F1,DS-F2,DS-F3,DS-R2,DS-R1-1"
	if got != want {
		t.Fatalf("checks = %s, want %s", got, want)
	}
}

// TestUntargeted_isFalseWhenATargetApplies pins the opposite direction from the
// earlier test: a question with a target is not reported as untargeted.
func TestUntargeted_isFalseWhenATargetApplies(t *testing.T) {
	q := targetsQuestion()
	checks := evals.ReadingChecksFor(q, evals.DimDialecticalStructure)
	results := make([]evals.CheckResult, 0, len(checks))
	for _, c := range checks {
		present := c.Kind == evals.CheckRequirement
		quote := ""
		if present {
			quote = answerText
		}
		results = append(results, result(c.ID, present, quote))
	}
	level, _, _, untargeted := evals.ScoreReading(checks, results, answerText)
	if untargeted {
		t.Fatal("a question with a tension target was reported untargeted")
	}
	if level != 3 {
		t.Fatalf("level = %d, want 3", level)
	}
}

// TestTargetsBlock_rendersTheRequiredHeadings pins the three headings the plan
// requires, and the sentence used when a question has none.
func TestTargetsBlock_rendersTheRequiredHeadings(t *testing.T) {
	doc := evals.TargetsBlock(targetsQuestion())
	for _, want := range []string{
		"Senses that must stay apart",
		"Tensions the sources leave open (surface them, cite both sides, do not settle them)",
		"Mechanisms the sources give (trace them, do not just name them)",
		"nation: a political machine; a colonial people; a spiritual discipline",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("targets block does not contain %q:\n%s", want, doc)
		}
	}

	plain := evals.TargetsBlock(evals.Question{})
	if !strings.Contains(plain, "names no sense, tension or mechanism") {
		t.Fatalf("a question with no targets got %q", plain)
	}
}

func TestSenseTargetsBlock_excludesTensionsAndMechanisms(t *testing.T) {
	doc := evals.SenseTargetsBlock(targetsQuestion())
	if !strings.Contains(doc, "nation: a political machine; a colonial people; a spiritual discipline") {
		t.Fatalf("sense block does not contain the sense list:\n%s", doc)
	}
	for _, banned := range []string{
		"Tensions", "Tension", "Mechanisms", "Mechanism",
		"the change is an awakening against a surrender of judgement",
		"the movement works through the loss of shame",
	} {
		if strings.Contains(doc, banned) {
			t.Fatalf("sense block leaked other dimensions via %q:\n%s", banned, doc)
		}
	}

	plain := evals.SenseTargetsBlock(evals.Question{})
	if !strings.Contains(plain, "names no sense distinction") {
		t.Fatalf("a question with no sense targets got %q", plain)
	}
}

func idsOf(checks []evals.ReadingCheck) []string {
	out := make([]string, 0, len(checks))
	for _, c := range checks {
		out = append(out, c.ID)
	}
	return out
}
