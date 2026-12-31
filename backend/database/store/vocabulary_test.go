package store

import (
	"strings"
	"testing"
)

func syntheticVocabularyDocument() VocabularyDocument {
	return VocabularyDocument{
		Terms: []VocabularyTerm{
			{
				Slug: "zephyr", Term: "Zephyr", Kind: "concept",
				Senses: []VocabularySense{
					{Label: "gentle breeze", Gloss: "mild wind", Sense: "a mild westward wind", Period: "ancient"},
					{Label: "swift wind", Gloss: "strong gust", Sense: "a strong cold wind", Disambiguation: "not the mild sense"},
				},
			},
			{Slug: "halcyon", Term: "Halcyon", Kind: "period", Senses: []VocabularySense{{Label: "calm age", Gloss: "quiet era", Sense: "a calm interval"}}},
		},
		Relations: []VocabularyRelation{
			{From: "zephyr", Predicate: "mediates", To: "halcyon", Why: "the wind marks the quiet era"},
		},
	}
}

func TestValidateVocabularyDocumentAcceptsSyntheticDocument(t *testing.T) {
	if err := ValidateVocabularyDocument(syntheticVocabularyDocument()); err != nil {
		t.Fatalf("valid synthetic document rejected: %v", err)
	}
}

func TestValidateVocabularyDocumentRefusesDuplicatesAndUnknownPredicates(t *testing.T) {
	doc := syntheticVocabularyDocument()
	doc.Terms[0].Senses = append(doc.Terms[0].Senses, doc.Terms[0].Senses[0])
	if err := ValidateVocabularyDocument(doc); err == nil || !strings.Contains(err.Error(), "duplicate sense label") {
		t.Fatalf("duplicate sense label: got %v", err)
	}

	doc = syntheticVocabularyDocument()
	doc.Relations[0].Predicate = "invented_predicate"
	if err := ValidateVocabularyDocument(doc); err == nil || !strings.Contains(err.Error(), "unknown predicate") {
		t.Fatalf("unknown predicate: got %v", err)
	}

	doc = syntheticVocabularyDocument()
	doc.Relations[0].To = "missing"
	if err := ValidateVocabularyDocument(doc); err == nil || !strings.Contains(err.Error(), "not in the document") {
		t.Fatalf("missing relation target: got %v", err)
	}

	doc = syntheticVocabularyDocument()
	doc.Terms[0].Kind = "invented"
	if err := ValidateVocabularyDocument(doc); err == nil || !strings.Contains(err.Error(), "unknown kind") {
		t.Fatalf("unknown kind: got %v", err)
	}

	doc = syntheticVocabularyDocument()
	doc.Terms[0].Slug = "Not A Slug"
	if err := ValidateVocabularyDocument(doc); err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("invalid slug: got %v", err)
	}
}

func TestValidateVocabularyDocumentRefusesOversizedFields(t *testing.T) {
	doc := syntheticVocabularyDocument()
	doc.Terms[0].Senses[0].Sense = strings.Repeat("a", maxVocabularySenseRunes+1)
	if err := ValidateVocabularyDocument(doc); err == nil || !strings.Contains(err.Error(), "longer than") {
		t.Fatalf("oversized sense: got %v", err)
	}
	doc = syntheticVocabularyDocument()
	doc.Terms[0].Senses[0].Gloss = strings.Repeat("a", maxVocabularyGlossRunes+1)
	if err := ValidateVocabularyDocument(doc); err == nil || !strings.Contains(err.Error(), "gloss is longer") {
		t.Fatalf("oversized gloss: got %v", err)
	}
	doc = syntheticVocabularyDocument()
	doc.Terms[0].Senses[0].Disambiguation = strings.Repeat("a", maxVocabularyDisambigRunes+1)
	if err := ValidateVocabularyDocument(doc); err == nil || !strings.Contains(err.Error(), "disambiguation is longer") {
		t.Fatalf("oversized disambiguation: got %v", err)
	}
}
