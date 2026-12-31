package evals_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func vocabSkillDoc(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "..", ".cursor", "skills", "create-vocabulary", "SKILL.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return string(raw)
}

func TestCreateVocabularySkillReferencesClosedSetAndImport(t *testing.T) {
	doc := vocabSkillDoc(t)
	for _, want := range []string{
		"name: create-vocabulary",
		"disable-model-invocation: true",
		"contradicts",
		"mediates",
		"reproduces",
		"determines",
		"transforms_into",
		"presupposes",
		"expresses",
		"tributary-cli vocabulary import",
		"tributary-cli vocabulary eval-set",
		"inconclusive",
		"research_suggestions",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("SKILL.md is missing %q", want)
		}
	}
}

func TestCreateVocabularySkillCarriesNoPrivateDomainTerm(t *testing.T) {
	doc := vocabSkillDoc(t)
	lower := strings.ToLower(doc)
	path := filepath.Join("..", "..", ".private", "evals", "vocabulary", "final", "final-vocabulary.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Skip("private vocabulary not present in this checkout")
	}
	var vocab struct {
		Terms []struct {
			Term string `json:"term"`
		} `json:"terms"`
	}
	if err := json.Unmarshal(raw, &vocab); err != nil {
		t.Skipf("private vocabulary is not readable JSON: %v", err)
	}
	checked := 0
	for _, term := range vocab.Terms {
		name := strings.ToLower(strings.TrimSpace(term.Term))
		if len(name) < 5 {
			continue
		}
		checked++
		if strings.Contains(lower, name) {
			t.Fatalf("SKILL.md carries a private domain term %q", term.Term)
		}
	}
	if checked == 0 {
		t.Skip("private vocabulary carried no checkable terms")
	}
}
