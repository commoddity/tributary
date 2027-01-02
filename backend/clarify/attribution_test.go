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
			name: "a limitation about what the passages do not examine is allowed",
			in:   `One claim reports a defence of colonialism and the other a general account; the passages do not examine the same colonies.`,
			want: 0,
		},
		{
			name: "the closing limitation is allowed",
			in:   `The corpus does not establish that any observed rise measures socialisation.`,
			want: 0,
		},
		{
			name: "a disagreement the corpus reports without adjudicating is a limitation",
			in:   `Iqbal places Bourdieu on the side of the working class. The corpus reports this colonial-Algeria disagreement without adjudicating it.`,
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
		{
			name: "a closing limitation about what a passage never mentions is allowed",
			in:   `This is the strongest evidentiary base in the corpus for the verdict, though it rests on reform dynamics, which the passage never mentions.`,
			want: 0,
		},
		{
			name: "a parenthesis noting a passage does not elaborate is allowed",
			in:   `The fascist people thus functions by erasing division within the nation — which implies, though the passage does not elaborate, exclusion of whoever is outside that harmony.`,
			want: 0,
		},
		{
			name: "an open question needs no citation and is not a vague subject",
			in:   "## Open questions\n\n- How do the sources distinguish the two periods?\n\n## Findings\n\nThe passages establish the rate [1].",
			want: 0,
		},
		{
			name: "the next section after the open questions is checked again",
			in:   "## Open questions\n\n- Which sources disagree?\n\n## Findings\n\nThe passages establish the rate.",
			want: 1,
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

func TestVagueSubjectIgnoresLeadInsAndEvidenceFraming(t *testing.T) {
	tests := []struct {
		name   string
		answer string
		want   int
	}{
		{
			name:   "a bold lead-in naming the passages is a label, not a subject",
			answer: "**What is attributed to Amin in these passages.** The dossier cites Amin on two points.",
			want:   0,
		},
		{
			name:   "an explicit evidence frame is honest, not evasive",
			answer: "So, in the evidence given: Rodney supplies the mechanism; Amin supplies the diagnosis.",
			want:   0,
		},
		{
			name:   "a bold lead-in that names a work is still fine",
			answer: "**What Rodney's book establishes.** Rodney argues that underdevelopment is not original.",
			want:   0,
		},
		{
			name:   "a bare sentence using the corpus as a subject is still evasion",
			answer: "The passages establish that underdevelopment is a relation of capture.",
			want:   1,
		},
		{
			name:   "these sources standing in for a name is still evasion",
			answer: "These sources show the mechanism at work across the period.",
			want:   1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := 0
			for _, issue := range AttributionIssues(tt.answer) {
				if issue.Reason == ReasonVagueSubject {
					got++
				}
			}
			if got != tt.want {
				t.Fatalf("vague subjects = %d, want %d", got, tt.want)
			}
		})
	}
}
