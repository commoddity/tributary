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
	if _, err := testStore.CreateDocument(ctx, doc); err != nil {
		t.Fatal(err)
	}

	cases := map[string]string{
		"its title":   "Harbor notes",
		"its author":  "A. Writer",
		"its subject": "Coast",
	}
	for what, query := range cases {
		found, err := testStore.SearchDocuments(ctx, query, nil, 0)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if len(found) != 1 || found[0].Title != "Harbor notes" {
			t.Fatalf("%s: search for %q found %+v, want the seeded work", what, query, found)
		}
	}
}

func TestATitleMatchIsListedAboveAMereSubjectMatch(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	bySubject, err := testStore.CreateDocument(ctx, textDoc(p, "subject-only", "A passage on trade."))
	if err != nil {
		t.Fatal(err)
	}
	exec(t, "UPDATE documents SET title = 'Quiet Ledger' WHERE id = $1", bySubject)

	byTitle, err := testStore.CreateDocument(ctx, textDoc(p, "title-match", "A passage on growth."))
	if err != nil {
		t.Fatal(err)
	}
	exec(t, "UPDATE documents SET title = 'Coast and Capital' WHERE id = $1", byTitle)

	found, err := testStore.SearchDocuments(ctx, "Coast", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) < 2 {
		t.Fatalf("search found %+v, want both the title match and the subject match", found)
	}
	if found[0].Title != "Coast and Capital" {
		t.Fatalf("first result = %q, want the title match ranked above the subject match", found[0].Title)
	}
}

func TestASubjectMatchingTwiceIsListedOnce(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	doc := textDoc(p, "two-subjects", "A passage on growth and trade.")
	doc.Doc.Topics = append(doc.Doc.Topics,
		contract.Topic{Slug: p + "-coastline", Name: "Coastline", Category: "place"},
		contract.Topic{Slug: p + "-coastal", Name: "Coastal", Category: "place"},
	)
	if _, err := testStore.CreateDocument(ctx, doc); err != nil {
		t.Fatal(err)
	}

	found, err := testStore.SearchDocuments(ctx, "Coast", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("search found %d rows for one work with two matching subjects: %+v", len(found), found)
	}
}
