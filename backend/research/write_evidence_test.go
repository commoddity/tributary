package research

import (
	"testing"
)

// TestParseDraft_acceptsAQuotedEvidenceID is the regression for a question lost in a measured
// run.
//
// The schema says integers. A reasoning model sometimes emits "3887" quoted, and one question in
// a twelve-question run failed outright because a single evidence id arrived as a string: the
// whole report was lost to a JSON error rather than a usable draft. A quoted number is not a
// different claim, so it is accepted.
func TestParseDraft_acceptsAQuotedEvidenceID(t *testing.T) {
	raw := `{"summary":"A claim [3887].","sections":[{"sub_question_id":"sq1","title":"T",
		"paragraphs":["It follows [3887]."],"evidence":[["3887"]]}],"synthesis":{"paragraphs":[],"evidence":[]},
		"contradictions":[],"open_questions":[]}`

	draft, err := parseDraft(raw)
	if err != nil {
		t.Fatalf("a quoted evidence id failed the whole draft: %v", err)
	}
	if len(draft.Sections) != 1 || len(draft.Sections[0].Evidence) != 1 {
		t.Fatalf("draft did not parse into one section with evidence: %+v", draft.Sections)
	}
	if got := draft.Sections[0].Evidence[0]; len(got) != 1 || got[0] != 3887 {
		t.Fatalf("evidence id is %v, want [3887]", got)
	}
}

// TestParseDraft_acceptsAnEvidenceObject covers the other shape a model reaches for: it reads
// "cite the evidence id" and emits the object it was shown instead of the number.
func TestParseDraft_acceptsAnEvidenceObject(t *testing.T) {
	raw := `{"summary":"s","sections":[{"sub_question_id":"sq1","title":"T",
		"paragraphs":["It follows."],"evidence":[[{"chunk_id":3887}]]}],
		"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`

	draft, err := parseDraft(raw)
	if err != nil {
		t.Fatalf("an evidence object failed the whole draft: %v", err)
	}
	if got := draft.Sections[0].Evidence[0]; len(got) != 1 || got[0] != 3887 {
		t.Fatalf("evidence id is %v, want [3887]", got)
	}
}

// TestParseDraft_stillReadsPlainIntegers keeps the ordinary shape working, so the tolerance does
// not become a new path with its own bugs.
func TestParseDraft_stillReadsPlainIntegers(t *testing.T) {
	raw := `{"summary":"s","sections":[{"sub_question_id":"sq1","title":"T",
		"paragraphs":["It follows."],"evidence":[[3887,3901]]}],
		"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`

	draft, err := parseDraft(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got := draft.Sections[0].Evidence[0]
	if len(got) != 2 || got[0] != 3887 || got[1] != 3901 {
		t.Fatalf("evidence ids are %v, want [3887 3901]", got)
	}
}

// TestParseDraft_dropsAnUnparseableID keeps a bad id from being kept as zero, which would attach
// a claim to nothing while looking like a citation.
func TestParseDraft_dropsAnUnparseableID(t *testing.T) {
	raw := `{"summary":"s","sections":[{"sub_question_id":"sq1","title":"T",
		"paragraphs":["It follows."],"evidence":[["not-a-number",3887]]}],
		"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`

	draft, err := parseDraft(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got := draft.Sections[0].Evidence[0]
	if len(got) != 1 || got[0] != 3887 {
		t.Fatalf("evidence ids are %v, want only the readable one", got)
	}
}
