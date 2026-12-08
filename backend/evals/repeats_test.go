package evals

import (
	"strings"
	"testing"
)

func sample(name string, recall float64) RunSample {
	return RunSample{Name: name, Recall: recall, NDCG: recall, MRR: recall, Judged: recall, CostUSD: 0.01}
}

// TestSummarise_ranges covers the arithmetic a comparison depends on.
func TestSummarise_ranges(t *testing.T) {
	s := Summarise("rerank on", []RunSample{
		sample("a", 0.850), sample("b", 0.867), sample("c", 0.850),
	})
	if s.Recall.Min != 0.850 || s.Recall.Max != 0.867 {
		t.Fatalf("range = %v..%v", s.Recall.Min, s.Recall.Max)
	}
	if got := s.Recall.Spread(); got < 0.0169 || got > 0.0171 {
		t.Fatalf("spread = %v, want ~0.017", got)
	}
	if s.Recall.Samples != 3 {
		t.Fatalf("samples = %d", s.Recall.Samples)
	}
}

// TestDistinguishable_rejectsAnEffectInsideTheNoise is the rule the whole file exists for.
//
// A 0.017 recall difference was reported as a finding before the run-to-run spread was
// measured. With a spread of 0.017 in both groups, that difference is not a finding.
func TestDistinguishable_rejectsAnEffectInsideTheNoise(t *testing.T) {
	noisy := Summarise("cap 3", []RunSample{sample("a", 0.850), sample("b", 0.867)})
	other := Summarise("cap 1", []RunSample{sample("c", 0.850), sample("d", 0.867)})
	if Distinguishable(noisy, other, func(s Summary) Range { return s.Recall }) {
		t.Fatal("a difference inside the spread was called distinguishable")
	}
}

// TestDistinguishable_acceptsAnEffectOutsideTheNoise checks the other direction: a gap wider
// than both spreads is reported as real.
func TestDistinguishable_acceptsAnEffectOutsideTheNoise(t *testing.T) {
	// Reranker off is perfectly stable here; reranker on varies by 0.017 and sits well above.
	off := Summarise("rerank off", []RunSample{sample("a", 0.817), sample("b", 0.817), sample("c", 0.817)})
	on := Summarise("rerank on", []RunSample{sample("d", 0.850), sample("e", 0.867)})
	if !Distinguishable(off, on, func(s Summary) Range { return s.Recall }) {
		t.Fatal("a gap of 0.042 with a stable floor was not called distinguishable")
	}
}

// TestCompareMarkdown_statesTheVerdict checks that a rendered comparison names which
// differences survive, because a table of numbers alone invites the reader to make the
// mistake the tool exists to prevent.
func TestCompareMarkdown_statesTheVerdict(t *testing.T) {
	stable := Summarise("stable", []RunSample{sample("a", 0.80), sample("b", 0.80)})
	shifted := Summarise("shifted", []RunSample{sample("c", 0.90), sample("d", 0.90)})
	md := CompareMarkdown([]Summary{stable, shifted}, "recall@5", func(s Summary) Range { return s.Recall })
	if !strings.Contains(md, "distinguishable") {
		t.Errorf("the comparison does not state a verdict:\n%s", md)
	}
	if !strings.Contains(md, "stable") || !strings.Contains(md, "shifted") {
		t.Error("the comparison does not name both groups")
	}
}

// TestCompareMarkdown_saysWhenItCannotTell records the wording for an inconclusive result: a
// reader must not read "no verdict" as "no effect".
func TestCompareMarkdown_saysWhenItCannotTell(t *testing.T) {
	a := Summarise("a", []RunSample{sample("x", 0.80), sample("y", 0.83)})
	b := Summarise("b", []RunSample{sample("z", 0.81), sample("w", 0.84)})
	md := CompareMarkdown([]Summary{a, b}, "recall@5", func(s Summary) Range { return s.Recall })
	if !strings.Contains(md, "not distinguishable") {
		t.Errorf("an inconclusive comparison was not stated as such:\n%s", md)
	}
}

// TestDistinguishable_oneRunCanNeverConclude is a defect this file had in its first form.
//
// A group of one run has no measured spread, so its spread is zero and any difference looked
// "distinguishable". That is the exact error the file exists to prevent, and it would have
// reported a single-run comparison as a finding — the mistake that produced two wrong
// conclusions earlier in this feature.
func TestDistinguishable_oneRunCanNeverConclude(t *testing.T) {
	one := Summarise("one run", []RunSample{sample("a", 0.817)})
	two := Summarise("two runs", []RunSample{sample("b", 0.850), sample("c", 0.867)})
	if Distinguishable(one, two, func(s Summary) Range { return s.Recall }) {
		t.Fatal("a single-run group was compared as though it had a spread")
	}
	if !NeedsRepeat(one, func(s Summary) Range { return s.Recall }) {
		t.Fatal("a single-run group was not reported as needing repeats")
	}
	md := CompareMarkdown([]Summary{one, two}, "recall@5", func(s Summary) Range { return s.Recall })
	if !strings.Contains(md, "ran once") {
		t.Errorf("the comparison does not say the group needs repeats:\n%s", md)
	}
}
