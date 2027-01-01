package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/evals"
)

func syntheticJSONVocabulary() []byte {
	return []byte(`{
  "terms": [
    {"slug": "zephyr", "term": "Zephyr", "kind": "concept", "senses": [
      {"label": "gentle", "gloss": "mild", "sense": "a mild wind", "period": "ancient"},
      {"label": "strong", "gloss": "gust", "sense": "a strong wind"}
    ]},
    {"slug": "halcyon", "term": "Halcyon", "kind": "period", "senses": [
      {"label": "calm age", "gloss": "quiet era", "sense": "a calm interval"}
    ]}
  ],
  "relations": [
    {"from": "zephyr", "predicate": "mediates", "to": "halcyon", "why": "the wind marks the era"}
  ]
}`)
}

func TestParseVocabularyFileJSONResolvesTermsToSlugs(t *testing.T) {
	doc, err := parseVocabularyFile(syntheticJSONVocabulary())
	if err != nil {
		t.Fatalf("parse JSON: %v", err)
	}
	if len(doc.Terms) != 2 || len(doc.Relations) != 1 {
		t.Fatalf("doc = %+v", doc)
	}
	if doc.Relations[0].From != "zephyr" || doc.Relations[0].To != "halcyon" {
		t.Fatalf("relation not resolved to slugs: %+v", doc.Relations[0])
	}
	if err := store.ValidateVocabularyDocument(doc); err != nil {
		t.Fatalf("valid doc rejected: %v", err)
	}
}

func TestParseVocabularyFileYAML(t *testing.T) {
	raw := []byte("terms:\n  - slug: zephyr\n    term: Zephyr\n    kind: concept\n    senses:\n      - label: gentle\n        gloss: mild\n        sense: a mild wind\n")
	doc, err := parseVocabularyFile(raw)
	if err != nil {
		t.Fatalf("parse YAML: %v", err)
	}
	if len(doc.Terms) != 1 || doc.Terms[0].Slug != "zephyr" {
		t.Fatalf("doc = %+v", doc)
	}
}

func TestParseVocabularyFileJSONL(t *testing.T) {
	raw := []byte(`{"slug":"zephyr","term":"Zephyr","kind":"concept","senses":[{"label":"gentle","gloss":"mild","sense":"a mild wind"}]}
{"slug":"halcyon","term":"Halcyon","kind":"period","senses":[{"label":"calm age","gloss":"quiet era","sense":"a calm interval"}]}
{"from":"zephyr","predicate":"mediates","to":"halcyon","why":"the wind marks the era"}
`)
	doc, err := parseVocabularyFile(raw)
	if err != nil {
		t.Fatalf("parse JSONL: %v", err)
	}
	if len(doc.Terms) != 2 || len(doc.Relations) != 1 {
		t.Fatalf("doc = %+v", doc)
	}
	if doc.Relations[0].From != "zephyr" || doc.Relations[0].To != "halcyon" {
		t.Fatalf("relation not resolved: %+v", doc.Relations[0])
	}
}

func TestParseVocabularyFileRefusesBadRelationTarget(t *testing.T) {
	raw := []byte(`{"terms":[{"slug":"zephyr","term":"Zephyr","kind":"concept"}],"relations":[{"from":"zephyr","predicate":"mediates","to":"nope","why":"x"}]}`)
	if _, err := parseVocabularyFile(raw); err == nil || !strings.Contains(err.Error(), "does not name a term") {
		t.Fatalf("got %v", err)
	}
}

func TestVocabularyEvalSetRunBuildsValidSetFromSyntheticCollections(t *testing.T) {
	dir := t.TempDir()
	brief := filepath.Join(dir, "brief.json")
	if err := os.WriteFile(brief, []byte(`{"collections":[{"title":"Alpha Collection","slug":"alpha","summary":"a synthetic summary","items":[{"title":"First Synthetic Work"}]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "set.yaml")
	var stdout, stderr strings.Builder
	if code := vocabularyEvalSetRun(brief, "", out, "paired", 5, &stdout, &stderr); code != 0 {
		t.Fatalf("eval-set code = %d, stderr = %s", code, stderr.String())
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Alpha Collection") || !strings.Contains(string(raw), "judging_only: true") {
		t.Fatalf("unexpected set:\n%s", raw)
	}
	if _, err := evals.Parse(raw); err != nil {
		t.Fatalf("built set does not parse: %v", err)
	}
}

func TestVocabularyEvalSetRunNeedsAnInputAndOut(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := vocabularyEvalSetRun("", "", "", "", 5, &stdout, &stderr); code != 2 {
		t.Fatalf("missing out code = %d, want 2", code)
	}
	if code := vocabularyEvalSetRun("", "", filepath.Join(t.TempDir(), "set.yaml"), "", 5, &stdout, &stderr); code != 2 {
		t.Fatalf("missing input code = %d, want 2", code)
	}
}

func TestVocabularyRegenerateNeedsACap(t *testing.T) {
	for _, cost := range []float64{0, -1} {
		var out, errb bytes.Buffer
		if code := vocabularyRegenerateRun(t.Context(), "", cost, &out, &errb); code != 2 {
			t.Fatalf("max-cost %v: code=%d, want 2", cost, code)
		}
		if !strings.Contains(errb.String(), "--max-cost") {
			t.Fatalf("max-cost %v: stderr=%q, want it to mention --max-cost", cost, errb.String())
		}
	}
}

func TestVocabularyRegenerateRefusesWithoutADatabase(t *testing.T) {
	var out, errb bytes.Buffer
	if code := vocabularyRegenerateRun(t.Context(), "", 3, &out, &errb); code == 0 {
		t.Fatal("a run with no database reported success")
	}
}
