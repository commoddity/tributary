package evals

import "testing"

func TestContinuationOf_countsTheWorksBothReportsRead(t *testing.T) {
	tests := []struct {
		name     string
		parent   []string
		followUp []string
		want     int
		onTopic  bool
	}{
		{
			name:     "a follow-up that stays inside its parent's literature",
			parent:   []string{"The Social Cancer", "Noli Me Tangere"},
			followUp: []string{"The Social Cancer"},
			want:     1,
			onTopic:  true,
		},
		{
			name:     "a follow-up that read a different field",
			parent:   []string{"The Social Cancer"},
			followUp: []string{"An Unrelated Report"},
			want:     0,
			onTopic:  false,
		},
		{
			name:     "a repeat is one shared work, not two",
			parent:   []string{"The Social Cancer"},
			followUp: []string{"The Social Cancer", "the social cancer"},
			want:     1,
			onTopic:  true,
		},
		{
			name:     "case and spacing do not decide a work's identity",
			parent:   []string{"  The Social   Cancer "},
			followUp: []string{"the social cancer"},
			want:     1,
			onTopic:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ContinuationOf("the parent question", tt.parent, tt.followUp)
			if len(got.SharedWorks) != tt.want {
				t.Fatalf("shared = %v, want %d", got.SharedWorks, tt.want)
			}
			if got.OnSubject != tt.onTopic {
				t.Fatalf("on subject = %v, want %v", got.OnSubject, tt.onTopic)
			}
		})
	}
}

func TestContinuationOf_namesTheParentItCompared(t *testing.T) {
	got := ContinuationOf("What happened to civil liberties?", []string{"A Work"}, []string{"A Work"})
	if got.ParentQuestion != "What happened to civil liberties?" {
		t.Fatalf("parent question = %q", got.ParentQuestion)
	}
	if got.ParentWorks != 1 {
		t.Fatalf("parent works = %d, want 1", got.ParentWorks)
	}
}

// TestContinuationOf_showsAMissingParentQuestion covers the defect a live run
// found: the caller read the question off a stored report, which carries none.
func TestContinuationOf_showsAMissingParentQuestion(t *testing.T) {
	got := ContinuationOf("", []string{"A Work"}, []string{"A Work"})
	if got.ParentQuestion != "" {
		t.Fatalf("parent question = %q, want empty", got.ParentQuestion)
	}
	if !got.OnSubject || len(got.SharedWorks) != 1 {
		t.Fatalf("the rest of the metric must still be computed: %+v", got)
	}
}
