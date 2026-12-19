package corpus

import (
	"testing"

	"github.com/commoddity/tributary/backend/contract"
)

func TestGroupBackfillDocs(t *testing.T) {
	rows := []BackfillSection{
		{DocumentID: 2, Provider: "p", ExternalID: "b", Ordinal: 0},
		{DocumentID: 1, Provider: "p", ExternalID: "a", Ordinal: 0},
		{DocumentID: 2, Provider: "p", ExternalID: "b", Ordinal: 1},
	}
	docs := GroupBackfillDocs(rows)
	if len(docs) != 2 {
		t.Fatalf("docs=%d", len(docs))
	}
	if docs[0].DocumentID != 2 || len(docs[0].Sections) != 2 {
		t.Fatalf("first doc=%+v", docs[0])
	}
	if docs[1].DocumentID != 1 || len(docs[1].Sections) != 1 {
		t.Fatalf("second doc=%+v", docs[1])
	}
}

func TestDocsNeedingParagraphs(t *testing.T) {
	docs := []BackfillDoc{
		{DocumentID: 1, Sections: []BackfillSection{{Ordinal: 0, ParagraphStarts: []int{0, 5}, HeadingStarts: []int{0}}}},
		{DocumentID: 2, Sections: []BackfillSection{{Ordinal: 0, ParagraphStarts: nil}}},
		{DocumentID: 3, Sections: []BackfillSection{{Ordinal: 0, ParagraphStarts: []int{0, 5}, HeadingStarts: nil}}},
	}
	got := DocsNeedingParagraphs(docs)
	if len(got) != 2 || got[0].DocumentID != 2 || got[1].DocumentID != 3 {
		t.Fatalf("got=%+v", got)
	}
}

func TestEligibleDocs(t *testing.T) {
	docs := []BackfillDoc{
		{DocumentID: 1, Kind: string(contract.KindArticle), ContentKind: "sections"},
		{DocumentID: 2, Kind: string(contract.KindBook), ContentKind: "sections"},
		{DocumentID: 3, Kind: string(contract.KindArticle), ContentKind: "segments"},
		{DocumentID: 4, Kind: "podcast", ContentKind: "sections"},
	}
	got := EligibleDocs(docs)
	if len(got) != 2 || got[0].DocumentID != 1 || got[1].DocumentID != 2 {
		t.Fatalf("got=%+v", got)
	}
}

func TestPlanForDoc(t *testing.T) {
	doc := BackfillDoc{
		DocumentID: 1,
		Sections: []BackfillSection{
			{Ordinal: 0, Text: "First paragraph. Second paragraph."},
		},
	}
	body := Body{
		Sections: []contract.Section{
			{Text: "First paragraph. Second paragraph.", Paragraphs: []string{"First paragraph.", "Second paragraph."}},
		},
	}
	plans, err := PlanForDoc(doc, body)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if len(plans) != 1 || plans[0].Ordinal != 0 {
		t.Fatalf("plans=%+v", plans)
	}
	if len(plans[0].Starts) != 2 || plans[0].Starts[0] != 0 || plans[0].Starts[1] != 17 {
		t.Fatalf("starts=%v", plans[0].Starts)
	}
}

func TestPlanForDocRejectsMismatchedText(t *testing.T) {
	doc := BackfillDoc{
		DocumentID: 1,
		Sections:   []BackfillSection{{Ordinal: 0, Text: "Stored text."}},
	}
	body := Body{
		Sections: []contract.Section{{Text: "Different text."}},
	}
	if _, err := PlanForDoc(doc, body); err == nil {
		t.Fatal("expected error for mismatched text")
	}
}

func TestPlanForDocRejectsMismatchedSectionCount(t *testing.T) {
	doc := BackfillDoc{
		DocumentID: 1,
		Sections:   []BackfillSection{{Ordinal: 0, Text: "A."}},
	}
	body := Body{
		Sections: []contract.Section{{Text: "A."}, {Text: "B."}},
	}
	if _, err := PlanForDoc(doc, body); err == nil {
		t.Fatal("expected error for mismatched section count")
	}
}

func TestPlanForDocSkipsSingleParagraphSections(t *testing.T) {
	doc := BackfillDoc{
		DocumentID: 1,
		Sections:   []BackfillSection{{Ordinal: 0, Text: "Only one paragraph."}},
	}
	body := Body{
		Sections: []contract.Section{{Text: "Only one paragraph.", Paragraphs: []string{"Only one paragraph."}}},
	}
	plans, err := PlanForDoc(doc, body)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if len(plans) != 0 {
		t.Fatalf("expected no plan for single paragraph, got %+v", plans)
	}
}
