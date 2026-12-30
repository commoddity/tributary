package cli

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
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
