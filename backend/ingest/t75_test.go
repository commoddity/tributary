package ingest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/embed"
)

func datedDoc(published string, precision string) json.RawMessage {
	body := strings.Repeat("A sentence of the kind a book's body carries. ", 40)
	pub := ""
	if published != "" {
		pub = fmt.Sprintf(`"published_at":%q,`, published)
	}
	prec := ""
	if precision != "" {
		prec = fmt.Sprintf(`"date_precision":%q,`, precision)
	}
	raw := fmt.Sprintf(`{
		"provider":"example","external_id":"dated","kind":"book","title":"A Dated Work",
		"authors":["A. Writer"],
		"source":{"id":"example","name":"Example Source","url":"https://example.org/"},
		%s%s"updated_at":"2026-06-16T08:30:00Z",
		"canonical_url":"https://example.org/work.epub","topics":[],
		"sections":[{"path":["Chapter 1"],"title":"Chapter 1","text":%q}]
	}`, pub, prec, body)
	return json.RawMessage(raw)
}

func TestImportStoresThePrecisionTheSourceStated(t *testing.T) {
	cases := []struct {
		published string
		want      contract.DatePrecision
		year      int
		month     int
		day       int
	}{
		{"1887", contract.PrecisionYear, 1887, 1, 1},
		{"1887-03", contract.PrecisionMonth, 1887, 3, 1},
		{"1887-03-14", contract.PrecisionDay, 1887, 3, 14},
		{"1887-03-14T10:00:00Z", contract.PrecisionDay, 1887, 3, 14},
	}
	for _, tc := range cases {
		st := newMemStore()
		p := testPipeline(embed.NewFake(""), st)
		raw := datedDoc(tc.published, "")
		res, err := p.Upsert(t.Context(), []json.RawMessage{raw})
		if err != nil {
			t.Fatalf("%s: %v", tc.published, err)
		}
		if res.Documents[0].Status != "created" {
			t.Fatalf("%s: status=%q reasons=%+v", tc.published, res.Documents[0].Status, res.Documents[0].Reasons)
		}
		id, err := st.FindDocument(t.Context(), "example", "dated")
		if err != nil {
			t.Fatalf("%s: %v", tc.published, err)
		}
		meta, err := st.GetDocumentMeta(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		if meta.DatePrecision != tc.want || meta.PublishedAt == nil {
			t.Fatalf("%s: precision=%q date=%v", tc.published, meta.DatePrecision, meta.PublishedAt)
		}
		if meta.PublishedAt.Year() != tc.year || int(meta.PublishedAt.Month()) != tc.month || meta.PublishedAt.Day() != tc.day {
			t.Fatalf("%s: date=%v", tc.published, meta.PublishedAt)
		}
	}
}

func TestImportNeverStampsTheClock(t *testing.T) {
	st := newMemStore()
	p := testPipeline(embed.NewFake(""), st)
	raw := datedDoc("", "")
	res, err := p.Upsert(t.Context(), []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if res.Documents[0].Status != "created" {
		t.Fatalf("status = %q", res.Documents[0].Status)
	}
	id, err := st.FindDocument(t.Context(), "example", "dated")
	if err != nil {
		t.Fatal(err)
	}
	meta, err := st.GetDocumentMeta(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if meta.PublishedAt != nil {
		t.Fatalf("undated document acquired published_at %v", *meta.PublishedAt)
	}
	if meta.DatePrecision != contract.PrecisionUnknown {
		t.Fatalf("precision = %q, want unknown", meta.DatePrecision)
	}
}

func TestImportRefusesAFutureDate(t *testing.T) {
	st := newMemStore()
	p := testPipeline(embed.NewFake(""), st)
	future := datedDoc("2027-01-01", "")
	res, err := p.Upsert(t.Context(), []json.RawMessage{future})
	if err != nil {
		t.Fatal(err)
	}
	if res.Documents[0].Status != "rejected" {
		t.Fatalf("future date status = %q, want rejected (%+v)", res.Documents[0].Status, res.Documents[0].Reasons)
	}
}

func TestImportRefusesEmptyChunkList(t *testing.T) {
	st := newMemStore()
	p := testPipeline(embed.NewFake(""), st)
	raw := json.RawMessage(`{
		"provider":"example","external_id":"empty","kind":"book","title":"Only Apparatus",
		"authors":["A. Writer"],
		"source":{"id":"example","name":"Example Source","url":"https://example.org/"},
		"updated_at":"2026-06-16T08:30:00Z","canonical_url":"https://example.org/work.epub","topics":[],
		"sections":[{"path":["Table of Contents"],"title":"Table of Contents","text":"Contents only."}]
	}`)
	res, err := p.Upsert(t.Context(), []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if res.Documents[0].Status != "rejected" {
		t.Fatalf("empty chunks status = %q, want rejected", res.Documents[0].Status)
	}
}

func TestBareSectionPathIsChunked(t *testing.T) {
	st := newMemStore()
	p := testPipeline(embed.NewFake(""), st)
	body := strings.Repeat("A sentence of the kind a book's body carries. ", 40)
	raw := json.RawMessage(fmt.Sprintf(`{
		"provider":"example","external_id":"bare","kind":"book","title":"Bare Paths",
		"authors":["A. Writer"],
		"source":{"id":"example","name":"Example Source","url":"https://example.org/"},
		"updated_at":"2026-06-16T08:30:00Z","canonical_url":"https://example.org/work.epub","topics":[],
		"sections":[{"path":["Section 1"],"title":"Section 1","text":%q}]
	}`, body))
	res, err := p.Upsert(t.Context(), []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if res.Documents[0].Status != "created" || res.Documents[0].Counts.Chunks == 0 {
		t.Fatalf("bare section path produced %+v", res.Documents[0])
	}
}
