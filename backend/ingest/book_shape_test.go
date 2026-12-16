package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/embed"
)

func oneSectionDocument(kind contract.Kind, sections ...string) json.RawMessage {
	var quoted []string
	for i, text := range sections {
		quoted = append(quoted, fmt.Sprintf(`{"path":["Chapter %d"],"title":"Chapter %d","text":%q}`, i+1, i+1, text))
	}
	raw := fmt.Sprintf(`{
		"provider":"example","external_id":"shaped-%s","kind":%q,"title":"A Titled Work",
		"authors":["A. Writer"],
		"source":{"id":"example","name":"Example Source","url":"https://example.org/"},
		"published_at":"2020-06-15T12:00:00Z","updated_at":"2020-06-16T08:30:00Z",
		"canonical_url":"https://example.org/work.epub","topics":[],"summary":"A sample.",
		"sections":[%s]
	}`, kind, kind, strings.Join(quoted, ","))
	return json.RawMessage(raw)
}

func ingestOne(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var buf bytes.Buffer
	p := testPipeline(embed.NewFake(""), newMemStore())
	p.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	if _, err := p.Upsert(context.Background(), []json.RawMessage{raw}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	return buf.String()
}

func TestABookWithOneSectionIsFlagged(t *testing.T) {
	body := strings.Repeat("A sentence of the kind a book's body carries. ", 40)
	log := ingestOne(t, oneSectionDocument(contract.KindBook, body))
	if !strings.Contains(log, "ingest book has one section") {
		t.Fatalf("a one-section book was not flagged:\n%s", log)
	}
	if !strings.Contains(log, `"outcome":"created"`) {
		t.Fatalf("the flag replaced the document outcome instead of joining it:\n%s", log)
	}
	if strings.Contains(log, "A Titled Work") {
		t.Fatalf("the warning leaked a document title:\n%s", log)
	}
}

func TestABookWithSeveralSectionsIsNotFlagged(t *testing.T) {
	body := strings.Repeat("A sentence of the kind a book's body carries. ", 40)
	log := ingestOne(t, oneSectionDocument(contract.KindBook, body, body))
	if strings.Contains(log, "ingest book has one section") {
		t.Fatalf("a two-section book was flagged:\n%s", log)
	}
}

func TestAnArticleWithOneSectionIsNotFlagged(t *testing.T) {
	body := strings.Repeat("A sentence of the kind an article's body carries. ", 40)
	log := ingestOne(t, oneSectionDocument(contract.KindArticle, body))
	if strings.Contains(log, "ingest book has one section") {
		t.Fatalf("an article was flagged as a mislabelled book:\n%s", log)
	}
}

func TestASingleFileMonographIsNotFlagged(t *testing.T) {
	body := strings.Repeat("A sentence of the kind a book's body carries. ", 900)
	log := ingestOne(t, oneSectionDocument(contract.KindBook, body))
	if !strings.Contains(log, `"outcome":"created"`) {
		t.Fatalf("the fixture never reached the store:\n%s", log)
	}
	if strings.Contains(log, "ingest book has one section") {
		t.Fatalf("a long single-section book was flagged as a mislabelled article:\n%s", log)
	}
}

func TestProof_aLegitimatelyOneSectionEPUBIsNotSplit(t *testing.T) {
	body := strings.Repeat("A sentence of the kind a short pamphlet carries. ", 12)
	log := ingestOne(t, oneSectionDocument(contract.KindBook, body))
	if !strings.Contains(log, `"outcome":"created"`) {
		t.Fatalf("the one-section book was not stored:\n%s", log)
	}
	if !strings.Contains(log, "ingest book has one section") {
		t.Fatalf("a short one-section book must say so:\n%s", log)
	}
}
