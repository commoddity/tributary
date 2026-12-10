package evals

import (
	"strings"
	"testing"
)

// TestParseClaimReply_verifiesTheQuote is the property that makes per-claim judging
// checkable rather than persuasive. A judge saying "supported" is accepted only when its
// quote is actually in the passage it named.
func TestParseClaimReply_verifiesTheQuote(t *testing.T) {
	passages := map[int]Passage{
		1: {Number: 1, Text: "The agency recommends reforms that raise household prices."},
		2: {Number: 2, Text: "The assembly contested the restructuring for two years."},
	}
	tests := []struct {
		name string
		raw  string
		want ClaimVerdict
	}{
		{
			name: "quote is present",
			raw:  `{"verdict":"supported","passage":1,"quote":"The agency recommends reforms that raise household prices."}`,
			want: ClaimSupported,
		},
		{
			name: "quote present but wrapped differently",
			raw:  `{"verdict":"supported","passage":1,"quote":"The agency recommends reforms\nthat raise household prices."}`,
			want: ClaimSupported,
		},
		{
			name: "quote not in the passage it names",
			raw:  `{"verdict":"supported","passage":2,"quote":"The agency recommends reforms that raise household prices."}`,
			want: ClaimUnverifiable,
		},
		{
			name: "passage never supplied",
			raw:  `{"verdict":"supported","passage":9,"quote":"anything"}`,
			want: ClaimUnverifiable,
		},
		{
			name: "supported with no quote",
			raw:  `{"verdict":"supported","passage":1}`,
			want: ClaimUnverifiable,
		},
		{
			name: "explicitly unsupported",
			raw:  `{"verdict":"unsupported","note":"no passage states this"}`,
			want: ClaimUnsupported,
		},
		{
			name: "a labelled inference",
			raw:  `{"verdict":"inference","note":"reads passages 1 and 2 together"}`,
			want: ClaimInference,
		},
		{
			name: "an unknown verdict is a broken judgement",
			raw:  `{"verdict":"maybe","note":"unsure"}`,
			want: ClaimUnverifiable,
		},
		{
			name: "not json",
			raw:  `I think it is supported.`,
			want: ClaimUnverifiable,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseClaimReply("a claim", tt.raw, passages)
			if got.Verdict != tt.want {
				t.Fatalf("verdict = %q, want %q (%s)", got.Verdict, tt.want, got.Note)
			}
		})
	}
}

// TestClaimReport_cleanRequiresEveryClaimSupported records that a broken judgement is
// not a pass. Treating unverifiable as success would hide the case this exists for.
func TestClaimReport_cleanRequiresEveryClaimSupported(t *testing.T) {
	tests := []struct {
		name string
		r    *ClaimReport
		want bool
	}{
		{"all supported", &ClaimReport{Judged: 3, Supported: 3}, true},
		{"a labelled inference is allowed", &ClaimReport{Judged: 3, Supported: 2, Inference: 1}, true},
		{"one unsupported", &ClaimReport{Judged: 3, Supported: 2, Unsupported: 1}, false},
		{"one unverifiable", &ClaimReport{Judged: 3, Supported: 2, Unverifiable: 1}, false},
		{"nothing judged", &ClaimReport{}, false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Clean(); got != tt.want {
				t.Fatalf("Clean() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestExtractClaims_skipsHeadingsAndFragments checks the extraction keeps prose worth
// checking and drops structure that asserts nothing.
func TestExtractClaims_skipsHeadingsAndFragments(t *testing.T) {
	answer := "## A heading\n\n- A bullet that is a full sentence of prose here.\n\n" +
		"So what.\n\n" +
		"The agency recommends reforms that raise household prices for two years [1].\n\n" +
		"Another complete claim about the assembly and its long contest."
	got := ExtractClaims(answer, 10)
	for _, c := range got {
		if strings.HasPrefix(c, "#") || strings.HasPrefix(c, "-") {
			t.Errorf("structure kept as a claim: %q", c)
		}
		if len(strings.Fields(c)) < 6 {
			t.Errorf("fragment kept as a claim: %q", c)
		}
	}
	if len(got) < 2 {
		t.Fatalf("kept %d claims, want the prose sentences: %v", len(got), got)
	}
}

// TestExtractClaims_ranksTheSpecificFirst records that the cap keeps the claims most
// likely to be a finding, so a long answer does not spend its budget on reasoning.
func TestExtractClaims_ranksTheSpecificFirst(t *testing.T) {
	answer := "The argument develops through several connected stages of reasoning here. " +
		"In 2026 the agency published a figure of 1,430 cases [2]. " +
		"A further sentence of ordinary commentary follows the quotation above."
	got := ExtractClaims(answer, 1)
	if len(got) != 1 {
		t.Fatalf("kept %d, want 1", len(got))
	}
	if !strings.Contains(got[0], "1,430") {
		t.Fatalf("kept %q, want the sentence carrying the figure", got[0])
	}
}
