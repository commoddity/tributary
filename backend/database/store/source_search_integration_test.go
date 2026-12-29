//go:build integration

package store

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
)

func TestAWorkIsFoundByAuthorAndSubjectNotOnlyTitle(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	doc := textDoc(p, "harbor", "A passage on growth and trade.")
	subject := p + "-breakwater"
	doc.Doc.Topics = []contract.Topic{{Slug: subject, Name: subject, Category: "place"}}
	if _, err := testStore.CreateDocument(ctx, doc); err != nil {
		t.Fatal(err)
	}

	cases := map[string]string{
		"its title":   "Harbor notes",
		"its author":  "A. Writer",
		"its subject": subject,
	}
	for what, query := range cases {
		found, err := testStore.SearchDocuments(ctx, SourceQuery{Text: query})
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if len(found.Works) != 1 || found.Works[0].Title != "Harbor notes" {
			t.Fatalf("%s: search for %q found %+v, want the seeded work", what, query, found.Works)
		}
	}
}

func TestATitleMatchIsListedAboveAMereSubjectMatch(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	subject := p + "-lighthouse"
	subjectDoc := textDoc(p, "subject-only", "A passage on trade.")
	subjectDoc.Doc.Topics = []contract.Topic{{Slug: subject, Name: subject, Category: "place"}}
	bySubject, err := testStore.CreateDocument(ctx, subjectDoc)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, "UPDATE documents SET title = 'Quiet Ledger' WHERE id = $1", bySubject)

	byTitle, err := testStore.CreateDocument(ctx, textDoc(p, "title-match", "A passage on growth."))
	if err != nil {
		t.Fatal(err)
	}
	exec(t, "UPDATE documents SET title = 'Lighthouse and Capital' WHERE id = $1", byTitle)

	found, err := testStore.SearchDocuments(ctx, SourceQuery{Text: "Lighthouse"})
	if err != nil {
		t.Fatal(err)
	}
	if len(found.Works) < 2 {
		t.Fatalf("search found %+v, want both the title match and the subject match", found.Works)
	}
	if found.Works[0].Title != "Lighthouse and Capital" {
		t.Fatalf("first result = %q, want the title match ranked above the subject match", found.Works[0].Title)
	}
}

func TestASubjectMatchingTwiceIsListedOnce(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	doc := textDoc(p, "two-subjects", "A passage on growth and trade.")
	doc.Doc.Topics = append(doc.Doc.Topics,
		contract.Topic{Slug: p + "-seawall", Name: p + "seawall", Category: "place"},
		contract.Topic{Slug: p + "-seawallworks", Name: p + "seawallworks", Category: "place"},
	)
	if _, err := testStore.CreateDocument(ctx, doc); err != nil {
		t.Fatal(err)
	}

	found, err := testStore.SearchDocuments(ctx, SourceQuery{Text: p + "seawall"})
	if err != nil {
		t.Fatal(err)
	}
	if len(found.Works) != 1 {
		t.Fatalf("search found %d rows for one work with two matching subjects: %+v", len(found.Works), found.Works)
	}
}

func TestOnePageOfALargerResultSetReportsTheWholeCount(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	for i, title := range []string{"Harbor One", "Harbor Two", "Harbor Three", "Harbor Four"} {
		id, err := testStore.CreateDocument(ctx, textDoc(p, "page-"+string(rune('a'+i)), "A passage on trade."))
		if err != nil {
			t.Fatal(err)
		}
		exec(t, "UPDATE documents SET title = $1 WHERE id = $2", title, id)
	}

	first, err := testStore.SearchDocuments(ctx, SourceQuery{Text: "Harbor", Page: 1, PerPage: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Works) != 2 {
		t.Fatalf("first page = %d works, want 2", len(first.Works))
	}
	if first.Total != 4 {
		t.Fatalf("total = %d, want all four works", first.Total)
	}

	second, err := testStore.SearchDocuments(ctx, SourceQuery{Text: "Harbor", Page: 2, PerPage: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Works) != 2 {
		t.Fatalf("second page = %d works, want 2", len(second.Works))
	}
	for _, a := range first.Works {
		for _, b := range second.Works {
			if a.ID == b.ID {
				t.Fatalf("work %q appears on both pages", a.Title)
			}
		}
	}

	third, err := testStore.SearchDocuments(ctx, SourceQuery{Text: "Harbor", Page: 3, PerPage: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(third.Works) != 0 {
		t.Fatalf("a page past the end returned %d works", len(third.Works))
	}
	if third.Total != 4 {
		t.Fatalf("total on an empty page = %d, want 4", third.Total)
	}
}

func TestChosenWorksLeaveThePagesAndTheCount(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	for i, title := range []string{"Ledger One", "Ledger Two", "Ledger Three"} {
		id, err := testStore.CreateDocument(ctx, textDoc(p, "held-"+string(rune('a'+i)), "A passage on trade."))
		if err != nil {
			t.Fatal(err)
		}
		exec(t, "UPDATE documents SET title = $1 WHERE id = $2", title, id)
	}

	found, err := testStore.SearchDocuments(ctx, SourceQuery{
		Text: "Ledger", Excluded: []string{"ledger two"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if found.Total != 2 {
		t.Fatalf("total = %d, want the two works not already chosen", found.Total)
	}
	if found.Matched != 3 {
		t.Fatalf("matched = %d, want all three so a picker can say 'all chosen'", found.Matched)
	}
	for _, work := range found.Works {
		if work.Title == "Ledger Two" {
			t.Fatal("a chosen work was listed again")
		}
	}
}
