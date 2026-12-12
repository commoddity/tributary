package clarify

import "testing"

func TestAttributionIssues(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []int
	}{
		{
			name: "a marker opening the answer is flagged",
			in:   `[1] says the collective worker is capital's own product.`,
			want: []int{1},
		},
		{
			name: "a marker opening a later sentence is flagged",
			in:   `Ford argues one thing. [2] argues another.`,
			want: []int{2},
		},
		{
			name: "the named form is not flagged",
			in:   `Derek R. Ford argues that the collective worker is capital's own product [1].`,
			want: nil,
		},
		{
			// A marker after a closing quote cites the quotation; that is the
			// quote-then-marker form, not a sentence opening with a number.
			name: "a marker after a closing quote is a citation, not a leader",
			in:   `He calls it a "free gift." [3] The next point follows.`,
			want: nil,
		},
		{
			name: "a marker closing a quotation is not a leader",
			in:   `Marx wrote that labour has two very different values "and that is the point!" [10] It follows.`,
			want: nil,
		},
		{
			name: "a marker mid-sentence after a semicolon is fine",
			in:   `Ford makes the point; [1] it is not a new one.`,
			want: nil,
		},
		{
			name: "a marker after a colon is fine",
			in:   `The claim is this: [1] the collective worker is capital's product.`,
			want: nil,
		},
		{
			name: "a heading may carry a marker",
			in:   "## What [1] establishes\n\nFord argues it [1].",
			want: nil,
		},
		{
			name: "fenced code is ignored",
			in:   "```\n[1] says this\n```\n\nFord argues it [1].",
			want: nil,
		},
		{
			name: "several offenders on separate lines",
			in:   "[1] says one thing.\n\n[2] says another.",
			want: []int{1, 2},
		},
		{
			name: "two decimal places are not a marker",
			in:   `The ratio was 3. [not a citation] then more.`,
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AttributionIssues(tt.in)
			if len(got) != len(tt.want) {
				t.Fatalf("issues = %+v, want %v", got, tt.want)
			}
			for i, want := range tt.want {
				if got[i].N != want || got[i].Reason != ReasonLeader {
					t.Fatalf("issue %d = %+v, want n=%d reason=%s", i, got[i], want, ReasonLeader)
				}
			}
		})
	}
}

// TestAttributionIssues_vagueSubject covers the other half of the naming rule.
//
// The prompt forbids "the passages" and "the corpus" wherever a name belongs, and
// the model kept writing them, so the count is mechanical. Three exemptions keep it
// from flagging ordinary prose:
//
//   - a closing limitation, where the corpus as a whole is what is being described;
//   - a line that carries a citation marker, because the reader has a link to follow
//     and the sentence is synthesis rather than an unsupported claim. Measured on the
//     stored reports, 32 of 50 flagged lines cited a marker.
//   - a heading, which is a label for what follows rather than a claim.
func TestAttributionIssues_vagueSubject(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{
			name: "an uncited vague subject is the fault",
			in:   `The passages establish that the rate falls.`,
			want: 1,
		},
		{
			name: "a cited vague subject is synthesis, not evasion",
			in:   `Taken together, the passages suggest the rate falls [1][2].`,
			want: 0,
		},
		{
			name: "a named author is clean",
			in:   `Karl Marx, in *Capital - Volume III*, establishes that the rate falls [1].`,
			want: 0,
		},
		{
			name: "the closing limitation is allowed",
			in:   `The corpus does not establish that any observed rise measures socialisation.`,
			want: 0,
		},
		{
			name: "a heading is a label, not a claim",
			in:   "## What the passages show\n\nKarl Marx establishes it [1].",
			want: 0,
		},
		{
			name: "a heading with no marker is still a label",
			in:   "## Mechanisms named across the corpus\n\nKarl Marx establishes it [1].",
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := 0
			for _, issue := range AttributionIssues(tt.in) {
				if issue.Reason == ReasonVagueSubject {
					n++
				}
			}
			if n != tt.want {
				t.Fatalf("vague-subject issues = %d, want %d", n, tt.want)
			}
		})
	}
}
