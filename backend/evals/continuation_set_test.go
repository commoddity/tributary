package evals

import "testing"

// TestTheContinuationSetPairsItsQuestions keeps the tracked continuation set
// loadable and correctly paired: the arm runs the parent first, and a broken
// reference would leave the follow-up with no report to continue.
func TestTheContinuationSetPairsItsQuestions(t *testing.T) {
	set, err := Load("sample/continuation.yaml")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(set.Questions) != 2 {
		t.Fatalf("questions = %d, want the parent and its follow-up", len(set.Questions))
	}
	parent, followUp := set.Questions[0], set.Questions[1]
	if followUp.FollowUpOf != parent.ID {
		t.Fatalf("follow_up_of = %q, want %q", followUp.FollowUpOf, parent.ID)
	}
	if parent.FollowUpOf != "" {
		t.Fatalf("the parent continues %q, so neither question comes first", parent.FollowUpOf)
	}
}

// TestAFollowUpMustNameAnEarlierQuestion refuses a set whose continuation points
// forward or nowhere, because the driver would run it with no parent report.
func TestAFollowUpMustNameAnEarlierQuestion(t *testing.T) {
	tests := []struct {
		name  string
		links []string
		want  bool
	}{
		{name: "names an earlier question", links: []string{"", "q1"}, want: true},
		{name: "names nothing", links: []string{"", ""}, want: true},
		{name: "names a missing question", links: []string{"", "q9"}, want: false},
		{name: "names itself", links: []string{"q1"}, want: false},
		{name: "names a later question", links: []string{"q2", ""}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := Set{Name: "probe"}
			for i, link := range tt.links {
				set.Questions = append(set.Questions, Question{
					ID:         "q" + string(rune('1'+i)),
					Question:   "a question",
					Kind:       KindTheory,
					Class:      ClassGeneral,
					Mode:       ModeResearch,
					Notes:      "notes",
					FollowUpOf: link,
				})
			}
			err := validateFollowUps(set)
			if got := err == nil; got != tt.want {
				t.Fatalf("valid = %v, want %v (err %v)", got, tt.want, err)
			}
		})
	}
}
