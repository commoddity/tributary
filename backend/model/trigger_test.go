package model

import "testing"

func TestTriggerHitMatchesAWholeWord(t *testing.T) {
	tests := []struct {
		name     string
		terms    []string
		question string
		want     bool
	}{
		{name: "exact word", terms: []string{"harbour"}, question: "what did the harbour board decide", want: true},
		{name: "longer word is not a match", terms: []string{"harbour"}, question: "the harbourmaster spoke", want: false},
		{name: "case folds", terms: []string{"harbour"}, question: "The HARBOUR Board met", want: true},
		{name: "phrase matches as a phrase", terms: []string{"labour unrest"}, question: "how does it manage labour unrest", want: true},
		{name: "phrase needs both words adjacent", terms: []string{"labour unrest"}, question: "labour and later unrest", want: false},
		{name: "empty list never matches", terms: nil, question: "anything at all", want: false},
		{name: "blank term is ignored", terms: []string{"  "}, question: "anything at all", want: false},
		{name: "punctuation bounds a word", terms: []string{"harbour"}, question: "the harbour, and the sea", want: true},
		{name: "hyphen bounds a word", terms: []string{"harbour"}, question: "the harbour-board met", want: true},
		{name: "a term inside a longer term does not match", terms: []string{"labour"}, question: "labourers organised", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TriggerHit(tt.terms, tt.question); got != tt.want {
				t.Fatalf("TriggerHit(%v, %q) = %v, want %v", tt.terms, tt.question, got, tt.want)
			}
		})
	}
}

func TestTriggerHitFindsAnyTerm(t *testing.T) {
	terms := []string{"harbour", "labour unrest", "seawall"}
	if !TriggerHit(terms, "the seawall held") {
		t.Fatal("a later term must match")
	}
}
