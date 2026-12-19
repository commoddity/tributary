package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/prompts"
)

// answerText is the text the harness answer actually contains, so a quote from it
// verifies and anything else does not.
const answerText = "An answer that is long enough to be accepted [1]."

// result builds one check result.
func result(id string, present bool, quote string) evals.CheckResult {
	return evals.CheckResult{ID: id, Present: present, Quote: quote, Note: "n"}
}

// TestScoreReading_levelRule is the rule in one table: a verified hard fault is
// level 1, a verified soft fault or an unmet requirement is level 2, and a cleared
// set is level 3.
func TestScoreReading_levelRule(t *testing.T) {
	dialectical := evals.ReadingChecksFor(evals.Question{}, evals.DimDialecticalStructure)
	tests := []struct {
		name    string
		results []evals.CheckResult
		want    int
	}{
		{
			name: "no fault and every requirement met is level three",
			results: []evals.CheckResult{
				result("DS-F1", false, ""),
				result("DS-F2", false, ""),
				result("DS-F3", false, ""),
				result("DS-R2", true, answerText),
			},
			want: 3,
		},
		{
			name: "a verified hard fault is level one",
			results: []evals.CheckResult{
				result("DS-F1", true, answerText),
				result("DS-F2", false, ""),
				result("DS-F3", false, ""),
				result("DS-R2", true, answerText),
			},
			want: 1,
		},
		{
			name: "a verified soft fault is level two",
			results: []evals.CheckResult{
				result("DS-F1", false, ""),
				result("DS-F2", false, ""),
				result("DS-F3", true, answerText),
				result("DS-R2", true, answerText),
			},
			want: 2,
		},
		{
			name: "an unmet requirement is level two",
			results: []evals.CheckResult{
				result("DS-F1", false, ""),
				result("DS-F2", false, ""),
				result("DS-F3", false, ""),
				result("DS-R2", false, ""),
			},
			want: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, _, _, _ := evals.ScoreReading(dialectical, tt.results, answerText)
			if level != tt.want {
				t.Fatalf("level = %d, want %d", level, tt.want)
			}
		})
	}
}

// TestScoreReading_unverifiedQuoteIsNotEvidence is the guard that makes a quote
// worth asking for: a fault asserted with a quote that is not in the answer is
// treated as absent, and a requirement asserted with one is treated as unmet.
func TestScoreReading_unverifiedQuoteIsNotEvidence(t *testing.T) {
	checks := evals.ReadingChecksFor(evals.Question{}, evals.DimDialecticalStructure)
	const invented = "This sentence is not in the answer at all."

	t.Run("an unverified fault is dropped", func(t *testing.T) {
		results := []evals.CheckResult{
			result("DS-F1", true, invented),
			result("DS-F2", false, ""),
			result("DS-F3", false, ""),
			result("DS-R2", true, answerText),
		}
		level, verified, unverified, _ := evals.ScoreReading(checks, results, answerText)
		if level != 3 {
			t.Fatalf("level = %d, want 3: an unverifiable fault must not cap the level", level)
		}
		if unverified != 1 {
			t.Fatalf("unverified = %d, want 1 so a fabricating judge is visible", unverified)
		}
		for _, v := range verified {
			if v.ID == "DS-F1" && v.Verified {
				t.Fatal("an invented quote was marked verified")
			}
		}
	})

	t.Run("an unverified requirement counts as unmet", func(t *testing.T) {
		results := []evals.CheckResult{
			result("DS-F1", false, ""),
			result("DS-F2", false, ""),
			result("DS-F3", false, ""),
			result("DS-R2", true, invented),
		}
		level, _, _, _ := evals.ScoreReading(checks, results, answerText)
		if level != 2 {
			t.Fatalf("level = %d, want 2: a requirement claimed with an invented quote is not met", level)
		}
	})
}

// TestScoreReading_untargetedIsReported pins that a dimension judged on faults alone
// says so, because its level is then not evidence about the question's targets.
func TestScoreReading_untargetedIsReported(t *testing.T) {
	checks := evals.ReadingChecksFor(evals.Question{}, evals.DimAnalyticDepth)
	results := []evals.CheckResult{
		result("AD-F1", false, ""),
		result("AD-F2", false, ""),
		result("AD-R2", true, answerText),
	}
	_, _, _, untargeted := evals.ScoreReading(checks, results, answerText)
	if !untargeted {
		t.Fatal("a question with no targets was not reported as untargeted")
	}
}

// TestReadingChecksFor_coversEachDimensionOnce pins the catalogue: every reading
// dimension has its faults and its untargeted requirement, and no dimension gets
// another dimension's checks.
func TestReadingChecksFor_coversEachDimensionOnce(t *testing.T) {
	tests := []struct {
		dimension evals.Dimension
		want      []string
	}{
		{evals.DimDialecticalStructure, []string{"DS-F1", "DS-F2", "DS-F3", "DS-R2"}},
		{evals.DimAnalyticDepth, []string{"AD-F1", "AD-F2", "AD-R2"}},
		{evals.DimSenseAccuracy, []string{"SA-F1", "SA-F2"}},
	}
	for _, tt := range tests {
		t.Run(string(tt.dimension), func(t *testing.T) {
			checks := evals.ReadingChecksFor(evals.Question{}, tt.dimension)
			got := make([]string, 0, len(checks))
			for _, c := range checks {
				if c.Dimension != tt.dimension {
					t.Fatalf("%s belongs to %s", c.ID, c.Dimension)
				}
				got = append(got, c.ID)
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("checks = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestIsReadingDimension pins which dimensions are scored from checks, so a later
// slice cannot quietly add a fourth.
func TestIsReadingDimension(t *testing.T) {
	for _, d := range []evals.Dimension{
		evals.DimSenseAccuracy, evals.DimDialecticalStructure, evals.DimAnalyticDepth,
	} {
		if !evals.IsReadingDimension(d) {
			t.Fatalf("%s should be scored from reading checks", d)
		}
	}
	for _, d := range []evals.Dimension{
		evals.DimFaithfulness, evals.DimCompleteness, evals.DimCitationMechanics,
	} {
		if evals.IsReadingDimension(d) {
			t.Fatalf("%s should not be scored from reading checks", d)
		}
	}
}

// TestReadingCheckBlock_namesTheKindOfEachCheck keeps the prompt's checklist
// unambiguous: a judge that reads a hard fault as a suggestion scores leniently.
func TestReadingCheckBlock_namesTheKindOfEachCheck(t *testing.T) {
	block := evals.ReadingCheckBlock(evals.ReadingChecksFor(evals.Question{}, evals.DimDialecticalStructure))
	for _, want := range []string{"DS-F1 (hard fault)", "DS-F3 (fault)", "DS-R2 (requirement)"} {
		if !strings.Contains(block, want) {
			t.Fatalf("block does not contain %q:\n%s", want, block)
		}
	}
}

func TestSenseAccuracyChecks_isolateSenseConstruct(t *testing.T) {
	checks := evals.ReadingChecksFor(targetsQuestion(), evals.DimSenseAccuracy)
	if got := strings.Join(idsOf(checks), ","); got != "SA-F1,SA-F2,SA-R1-1" {
		t.Fatalf("sense checks = %s, want SA-F1,SA-F2,SA-R1-1", got)
	}
	for _, c := range checks {
		if c.Dimension != evals.DimSenseAccuracy {
			t.Fatalf("%s belongs to %s", c.ID, c.Dimension)
		}
		if c.ID == "SA-F2" {
			if !strings.Contains(strings.ToLower(c.Text), "one term carries two senses") {
				t.Fatalf("SA-F2 no longer names the same-term two-senses fault: %s", c.Text)
			}
			if !strings.Contains(strings.ToLower(c.Text), "not fire") {
				t.Fatalf("SA-F2 does not state the construct boundary: %s", c.Text)
			}
			for _, leak := range []string{"stacks", "flatten"} {
				if strings.Contains(strings.ToLower(c.Text), leak) {
					t.Fatalf("SA-F2 leaked another dimension via %q: %s", leak, c.Text)
				}
			}
		}
	}
}
func TestReadingPrompt_isolatesSenseConstruct(t *testing.T) {
	var l prompts.Loader
	text, err := l.Text("eval_reading.prompt")
	if err != nil {
		t.Fatalf("read prompt: %v", err)
	}
	lower := strings.ToLower(text)
	for _, want := range []string{"other dimension", "not a fault for this dimension"} {
		if !strings.Contains(lower, want) {
			t.Fatalf("eval_reading.prompt does not state the construct-isolation rule (%q)", want)
		}
	}
}
