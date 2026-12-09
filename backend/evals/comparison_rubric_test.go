package evals

import (
	"strings"
	"testing"
)

// TestComparison_markdownDoesNotPoolDifferentRubrics is the guard on a headline that was
// wrong in the flattering direction.
//
// A grounded arm is scored on seven dimensions and an ungrounded arm on two, because an
// answer cannot fail to cite what it was never given. Totalling both into one percentage
// compares two different rubrics, and the resulting number ("79% of 140 verdicts vs 78% of
// 40") reads as "the corpus adds nothing" when it is really "the two arms were not scored
// on the same things".
func TestComparison_markdownDoesNotPoolDifferentRubrics(t *testing.T) {
	c := &Comparison{Baselines: []BaselineResult{
		{
			Baseline: BaselineGrounded,
			CostUSD:  0.14,
			Dimensions: map[Dimension]*DimensionAgreement{
				DimFaithfulness:      {Compared: 20, Agreed: 12},
				DimCitationPrecision: {Compared: 20, Agreed: 14},
				DimCompleteness:      {Compared: 20, Agreed: 14},
			},
			Answers: []Answer{{QuestionID: "q1", Question: "Q?", Text: "A.", Passages: []Passage{{Number: 1, Text: "p"}}}},
		},
		{
			Baseline: BaselinePlainLLM,
			CostUSD:  0.007,
			Dimensions: map[Dimension]*DimensionAgreement{
				DimCompleteness: {Compared: 20, Agreed: 11},
			},
			Answers: []Answer{{QuestionID: "q1", Question: "Q?", Text: "A."}},
		},
	}}

	var b strings.Builder
	c.writeMarkdown(&b)
	doc := b.String()

	// The shared-dimension comparison must be present.
	if !strings.Contains(doc, "Comparable on every baseline") {
		t.Fatalf("the comparison does not report the dimensions every arm was scored on:\n%s", doc)
	}
	// It must say completeness is 14/20 for grounded and 11/20 for plain.
	if !strings.Contains(doc, "70%") {
		t.Fatalf("the shared-dimension table is missing the grounded rate:\n%s", doc)
	}
	// And it must name the dimensions that are not comparable rather than burying them.
	if !strings.Contains(doc, "not scored") {
		t.Fatalf("the comparison does not say which dimensions are not comparable:\n%s", doc)
	}
}

// TestComparableDimensions_returnsOnlyTheSharedSet keeps the arithmetic honest: a dimension
// scored by one arm and not another cannot be compared, and including it would let a single
// arm's rubric decide the comparison.
func TestComparableDimensions_returnsOnlyTheSharedSet(t *testing.T) {
	c := &Comparison{Baselines: []BaselineResult{
		{Dimensions: map[Dimension]*DimensionAgreement{
			DimFaithfulness: {Compared: 20, Agreed: 12},
			DimCompleteness: {Compared: 20, Agreed: 14},
		}},
		{Dimensions: map[Dimension]*DimensionAgreement{
			DimCompleteness: {Compared: 20, Agreed: 11},
		}},
	}}
	got := c.comparableDimensions()
	if len(got) != 1 || got[0] != DimCompleteness {
		t.Fatalf("got %v, want [%s]", got, DimCompleteness)
	}
}

// TestComparableDimensions_skipsLeveledDimensions is the guard on pooling two
// different constructs: the research arm scores a reading dimension from quoted
// checks and the plain-model arm scores it as one verdict with no sources, so a
// shared name is not a shared measurement.
func TestComparableDimensions_skipsLeveledDimensions(t *testing.T) {
	c := &Comparison{Baselines: []BaselineResult{
		{Dimensions: map[Dimension]*DimensionAgreement{
			DimAnalyticDepth: {Compared: 20, Agreed: 12},
			DimFaithfulness:  {Compared: 20, Agreed: 12},
		}},
		{Dimensions: map[Dimension]*DimensionAgreement{
			DimAnalyticDepth: {Compared: 20, Agreed: 11},
			DimFaithfulness:  {Compared: 20, Agreed: 11},
		}},
	}}
	got := c.comparableDimensions()
	if len(got) != 1 || got[0] != DimFaithfulness {
		t.Fatalf("got %v, want [%s]: a leveled dimension must not be pooled", got, DimFaithfulness)
	}
}

// TestComparableDimensions_isEmptyWhenNothingIsShared stops a single-arm report from
// claiming a comparison: with one baseline there is no shared dimension to report, and a
// table of one arm's own rubric would look like a verdict.
func TestComparableDimensions_isEmptyWhenNothingIsShared(t *testing.T) {
	c := &Comparison{Baselines: []BaselineResult{
		{Dimensions: map[Dimension]*DimensionAgreement{
			DimFaithfulness: {Compared: 20, Agreed: 12},
		}},
		{Dimensions: map[Dimension]*DimensionAgreement{
			DimCompleteness: {Compared: 20, Agreed: 11},
		}},
	}}
	if got := c.comparableDimensions(); len(got) != 0 {
		t.Fatalf("got %v, want none: the two arms share no dimension", got)
	}
}
