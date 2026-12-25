package research

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestGlossaryNormalizationTrimsDropsDedupesClipsAndCaps(t *testing.T) {
	long := strings.Repeat("word ", 100)
	entries := []GlossaryEntry{
		{Term: "  FRELIMO ", Definition: "  The Mozambique Liberation Front, a liberation movement.  "},
		{Term: "frelimo", Definition: "a duplicate term"},
		{Term: "", Definition: "no term"},
		{Term: "RENAMO", Definition: "   "},
		{Term: "RENAMO", Definition: "Mozambican National Resistance."},
		{Term: "Long", Definition: long},
	}
	for i := 0; i < 10; i++ {
		entries = append(entries, GlossaryEntry{Term: "extra" + string(rune('a'+i)), Definition: "a definition"})
	}
	out := normalizeGlossary(entries)
	if len(out) > maxGlossaryEntries {
		t.Fatalf("len = %d, want at most %d", len(out), maxGlossaryEntries)
	}
	if out[0].Term != "FRELIMO" {
		t.Fatalf("first term = %q", out[0].Term)
	}
	if strings.TrimSpace(out[0].Definition) != out[0].Definition || out[0].Definition != "The Mozambique Liberation Front, a liberation movement." {
		t.Fatalf("first definition = %q", out[0].Definition)
	}
	for _, entry := range out[1:] {
		if strings.EqualFold(entry.Term, "FRELIMO") {
			t.Fatalf("duplicate term kept: %+v", out)
		}
	}
	foundLong := false
	for _, entry := range out {
		if entry.Term == "Long" {
			foundLong = true
			if utf8.RuneCountInString(entry.Definition) > maxGlossaryDefinitionRunes {
				t.Fatalf("long definition has %d runes, want at most %d", utf8.RuneCountInString(entry.Definition), maxGlossaryDefinitionRunes)
			}
		}
	}
	if !foundLong {
		t.Fatalf("the long entry was dropped: %+v", out)
	}
}

func TestValidateAcceptsAGlossaryWithoutRejectingBadEntries(t *testing.T) {
	plan := samplePlan()
	plan.Glossary = []GlossaryEntry{
		{Term: "FRELIMO", Definition: "The Mozambique Liberation Front."},
		{Term: "", Definition: "no term"},
	}
	out, err := ValidateAgainst(plan, []string{"literature-review"}, nil)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(out.Glossary) != 1 || out.Glossary[0].Term != "FRELIMO" {
		t.Fatalf("glossary = %+v", out.Glossary)
	}
}

func TestMergeGlossaryKeepsPlanFirstAndIgnoresWriterRedefinition(t *testing.T) {
	planTerms := []GlossaryEntry{{Term: "FRELIMO", Definition: "plan definition"}}
	written := []GlossaryEntry{
		{Term: "frelimo", Definition: "writer redefinition must be ignored"},
		{Term: "RENAMO", Definition: "Mozambican National Resistance."},
	}
	out := mergeGlossary(planTerms, written)
	if len(out) != 2 {
		t.Fatalf("out = %+v", out)
	}
	if out[0].Term != "FRELIMO" || out[0].Definition != "plan definition" {
		t.Fatalf("plan term was redefined: %+v", out[0])
	}
	if out[1].Term != "RENAMO" || out[1].Definition != "Mozambican National Resistance." {
		t.Fatalf("writer term missing: %+v", out[1])
	}
}

func TestSkeletonBlockCarriesThePlanGlossary(t *testing.T) {
	plan := samplePlan()
	plan.Glossary = []GlossaryEntry{{Term: "FRELIMO", Definition: "The Mozambique Liberation Front."}}
	block := skeletonBlock(plan, nil)
	if !strings.Contains(block, "FRELIMO: The Mozambique Liberation Front.") {
		t.Fatalf("skeleton block missing glossary:\n%s", block)
	}
}

func TestWriteMergesWriterGlossaryAdditions(t *testing.T) {
	rows := []store.EvidenceRow{{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."}}
	mem := &reportMem{rows: rows}
	fake := &scriptModel{repeat: `{"summary":"It narrowed [11].","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["A relation [11]."],"evidence":[[11]]}],"synthesis":null,"contradictions":[],"open_questions":[],"glossary":[{"term":"FRELIMO","definition":"writer redefinition"},{"term":"RENAMO","definition":"Mozambican National Resistance."}]}`}
	plan := samplePlan()
	plan.Glossary = []GlossaryEntry{{Term: "FRELIMO", Definition: "The Mozambique Liberation Front."}}
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "How did it change?", Method: "literature-review"}, plan, 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: mem,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Glossary) != 2 {
		t.Fatalf("glossary = %+v", rep.Glossary)
	}
	if rep.Glossary[0].Term != "FRELIMO" || rep.Glossary[0].Definition != "The Mozambique Liberation Front." {
		t.Fatalf("plan term changed: %+v", rep.Glossary[0])
	}
	if rep.Glossary[1].Term != "RENAMO" {
		t.Fatalf("writer addition missing: %+v", rep.Glossary)
	}
}
