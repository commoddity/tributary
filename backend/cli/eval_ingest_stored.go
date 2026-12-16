package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/corpus"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
)

func evalIngestStored(items []corpus.Item, stdout, stderr io.Writer) int {
	cfg, err := config.Load(config.PathFromFlag(""))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	url := strings.TrimSpace(cfg.DatabaseURL)
	if url == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: eval ingest --stored needs TRIBUTARY_DB__URL")
		return 2
	}
	if strings.Contains(url, "/development?") || strings.HasSuffix(url, "/development") {
		_, _ = fmt.Fprintln(stderr, "tributary: refusing --stored against the development database")
		return 2
	}
	ctx := context.Background()
	st, err := store.Open(ctx, url)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: database unavailable: %v\n", err)
		return 1
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: migrate: %v\n", err)
		return 1
	}
	model, label := "stored-proof", "stored-proof"
	if active, aerr := st.ActiveEmbeddingSet(ctx); aerr == nil {
		model, label = active.ModelID, active.EndpointLabel
	}
	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake("stored proof"), MaxDocumentBytes: 64 << 20,
		MaxTokens: 400, TranscriptWindow: 90 * 1e9,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	failed := false
	for _, item := range items {
		if item.Locator != corpus.LocatorFile {
			_, _ = fmt.Fprintf(stdout, "%s: skipped (not a local file)\n", item.Title)
			continue
		}
		body, err := corpus.Extract(ctx, item, corpus.Options{})
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: extract: %v\n", item.Title, err)
			failed = true
			continue
		}
		doc, err := corpus.DocumentFromItem(item, body)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: document: %v\n", item.Title, err)
			failed = true
			continue
		}
		raw, err := corpus.EncodeDocument(doc)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: encode: %v\n", item.Title, err)
			failed = true
			continue
		}
		first, err := p.Upsert(ctx, []json.RawMessage{raw})
		if err != nil || len(first.Documents) != 1 {
			_, _ = fmt.Fprintf(stderr, "%s: first upsert: %v\n", item.Title, err)
			failed = true
			continue
		}
		changed := body
		changed.Sections = append([]corpus.Section(nil), body.Sections...)
		for i := range changed.Sections {
			changed.Sections[i].Text += " Stored proof revision."
			break
		}
		changedDoc, err := corpus.DocumentFromItem(item, changed)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: changed document: %v\n", item.Title, err)
			failed = true
			continue
		}
		changedRaw, err := corpus.EncodeDocument(changedDoc)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: encode changed: %v\n", item.Title, err)
			failed = true
			continue
		}
		second, err := p.Upsert(ctx, []json.RawMessage{changedRaw})
		if err != nil || len(second.Documents) != 1 {
			_, _ = fmt.Fprintf(stderr, "%s: second upsert: %v\n", item.Title, err)
			failed = true
			continue
		}
		status := second.Documents[0].Status
		if status != "updated" {
			_, _ = fmt.Fprintf(stderr, "%s: changed fingerprint reported %s, want updated\n", item.Title, status)
			failed = true
			continue
		}
		if id, err := st.FindDocument(ctx, item.Provider, item.ExternalID); err == nil {
			_ = st.DeleteDocument(ctx, id)
		}
		_, _ = fmt.Fprintf(stdout, "%s: created then updated (rows rewritten)\n", item.Title)
	}
	if failed {
		return 1
	}
	return 0
}
