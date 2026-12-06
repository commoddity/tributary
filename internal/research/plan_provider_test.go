package research

import (
	"strings"
	"testing"
)

// A real provider does not answer with the struct's own field names. This body
// is what a live model returned for the planner prompt, trimmed: it uses
// `question` and `search_queries` for a sub-question and `type` for a concept.
// Scripted fakes used the canonical names, so every real plan decoded to empty
// sub-questions and failed with "sub-question is invalid".
const providerPlanJSON = `{
  "version": "v1",
  "method": "literature-review",
  "sub_questions": [
    {"id": "sq1", "question": "How does Rodney define underdevelopment?", "search_queries": ["Rodney underdevelopment definition"], "rationale": "Fixes the definition the rest of the book argues from."},
    {"id": "sq2", "question": "What does independence change?", "search_queries": ["independence dependent economy"], "rationale": "Locates the passage on what independence did to the colonial structure."},
    {"id": "sq3", "question": "Is one mechanism or two at work?", "search_queries": ["colonial extraction mechanism"], "rationale": "Tests whether the two passages argue one point or describe different mechanisms."}
  ],
  "concepts": [
    {"id": "c1", "term": "Walter Rodney", "type": "actor", "period": "20th century", "sense": "author"},
    {"id": "c13", "term": "underdevelopment", "type": "concept", "sense": "dependency produced by extraction", "gloss": "what extraction produces"}
  ],
  "relations": [
    {"from": "c1", "to": "c13", "relation": "expresses", "why": "Rodney is the one who states the relation between extraction and dependency."}
  ]
}`

func TestParsePlanAcceptsProviderFieldNames(t *testing.T) {
	plan, err := ParsePlan(providerPlanJSON, []string{"literature-review"})
	if err != nil {
		t.Fatalf("ParsePlan: %v", err)
	}
	if len(plan.SubQuestions) != 3 {
		t.Fatalf("sub-questions = %d", len(plan.SubQuestions))
	}
	if plan.SubQuestions[0].Text == "" || len(plan.SubQuestions[0].Queries) == 0 {
		t.Fatalf("sub-question lost its text or queries: %+v", plan.SubQuestions[0])
	}
	if plan.Concepts[0].Kind != "actor" {
		t.Fatalf("concept kind = %q, want the provider's type value", plan.Concepts[0].Kind)
	}
}

func TestParsePlanAcceptsCanonicalFieldNames(t *testing.T) {
	raw := strings.ReplaceAll(providerPlanJSON, `"question"`, `"text"`)
	raw = strings.ReplaceAll(raw, `"search_queries"`, `"queries"`)
	raw = strings.ReplaceAll(raw, `"type"`, `"kind"`)
	if _, err := ParsePlan(raw, []string{"literature-review"}); err != nil {
		t.Fatalf("canonical names rejected: %v", err)
	}
}
