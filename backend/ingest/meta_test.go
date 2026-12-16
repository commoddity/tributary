package ingest

import (
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
)

func metaFixture() (store.DocumentMeta, contract.Document) {
	at := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
	doc := contract.Document{
		Kind:     contract.KindArticle,
		Title:    "A Short Article",
		Authors:  []string{"Ada Lovelace"},
		Source:   contract.Source{ID: "example-gazette", Name: "Example Gazette", URL: "https://example.org"},
		Topics:   []contract.Topic{},
		Language: nil,
	}
	doc.PublishedAt, doc.UpdatedAt = &at, at
	return store.DocumentMeta{
		Kind: contract.KindArticle, ContentKind: "sections", Title: doc.Title,
		Authors: doc.Authors, Source: doc.Source, PublishedAt: &at, UpdatedAt: at,
	}, doc
}

func TestMetadataMatchesComparesTheJournalismMark(t *testing.T) {
	meta, doc := metaFixture()
	if !metadataMatches(meta, doc) {
		t.Fatal("an identical document must match")
	}
	meta.IsJournalism = true
	if metadataMatches(meta, doc) {
		t.Fatal("a stored mark the push no longer carries must not match")
	}
	meta.IsJournalism = false
	doc.IsJournalism = true
	if metadataMatches(meta, doc) {
		t.Fatal("a push that marks the document must not report unchanged")
	}
}
