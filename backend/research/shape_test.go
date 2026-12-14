package research

import (
	"testing"
)

func TestASectionCanDeclareItsWorkOrPeriod(t *testing.T) {
	draft, err := parseDraft(`{
  "summary": "",
  "sections": [
    {"work": "A Study of Uneven Growth", "title": "What it argues", "paragraphs": [], "evidence": []},
    {"period": "after independence", "title": "What changed", "paragraphs": [], "evidence": []},
    {"sub_question_id": "q1", "title": "The survey line", "paragraphs": [], "evidence": []}
  ],
  "open_questions": []
}`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(draft.Sections) != 3 {
		t.Fatalf("sections = %d, want 3", len(draft.Sections))
	}
	if got := sectionIdentity(draft.Sections[0]); got != "A Study of Uneven Growth" {
		t.Fatalf("a declared work is not the section's identity: %q", got)
	}
	if got := sectionIdentity(draft.Sections[1]); got != "after independence" {
		t.Fatalf("a declared period is not the section's identity: %q", got)
	}
	if got := sectionIdentity(draft.Sections[2]); got != "q1" {
		t.Fatalf("a plain section lost its sub-question id: %q", got)
	}
}

func TestATolerantParseKeepsTheDeclaredShape(t *testing.T) {
	draft, err := parseDraft(`{
  "summary": "A claim ['11'].",
  "sections": [
    {"work": "A Study of Uneven Growth", "title": "What it argues", "paragraphs": ["It narrowed ['11']."], "evidence": [["11"]]}
  ],
  "open_questions": []
}`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(draft.Sections) != 1 || draft.Sections[0].Work != "A Study of Uneven Growth" {
		t.Fatalf("the tolerant parse dropped the declared work: %+v", draft.Sections)
	}
}
