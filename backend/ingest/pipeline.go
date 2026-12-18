package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
)

type ctxKey int

const requestIDKey ctxKey = 1

// WithRequestID stores a request id for ingest logging.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func requestID(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey).(string)
	return v
}

// Reason is one per-document failure or embed_failed.
type Reason struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

// ItemCounts holds per-document row counts.
type ItemCounts struct {
	Sections int `json:"sections"`
	Segments int `json:"segments"`
	Chunks   int `json:"chunks"`
	Embedded int `json:"embedded"`
}

// DocumentResult is one document outcome from a batch upsert.
type DocumentResult struct {
	Provider       string     `json:"provider"`
	ExternalID     string     `json:"external_id"`
	Status         string     `json:"status"`
	Reasons        []Reason   `json:"reasons,omitempty"`
	Counts         ItemCounts `json:"counts"`
	EmbeddingState string     `json:"embedding_state,omitempty"`
}

// UpsertResult is the batch upsert response body.
type UpsertResult struct {
	RunID     int64            `json:"run_id"`
	Embedding string           `json:"embedding"`
	Documents []DocumentResult `json:"documents"`
}

// Pipeline runs validate → chunk → store → embed for ingest batches.
type Pipeline struct {
	Store              Writer
	Embedder           embed.Embedder
	Log                *slog.Logger
	MaxDocumentBytes   int
	MaxTokens          int
	TranscriptWindow   time.Duration
	EmbedModel         string
	EmbedEndpointLabel string
}

func (p *Pipeline) resolveEmbeddingSet(ctx context.Context) (int64, error) {
	if p.Store == nil || p.Embedder == nil {
		return 0, ErrNotConfigured
	}
	if p.EmbedModel == "" || p.EmbedEndpointLabel == "" {
		return 0, ErrNotConfigured
	}
	ensuredID, err := p.Store.EnsureEmbeddingSet(ctx, p.EmbedModel, p.EmbedEndpointLabel)
	if err != nil {
		if errors.Is(err, store.ErrUnavailable) {
			return 0, ErrUnavailable
		}
		return 0, fmt.Errorf("ingest: ensure embedding set: %w", err)
	}
	active, err := p.Store.ActiveEmbeddingSet(ctx)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		if errors.Is(err, store.ErrUnavailable) {
			return 0, ErrUnavailable
		}
		return 0, fmt.Errorf("ingest: active embedding set: %w", err)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		if err := p.Store.ActivateEmbeddingSet(ctx, ensuredID); err != nil {
			return 0, fmt.Errorf("ingest: activate embedding set: %w", err)
		}
		return ensuredID, nil
	}
	if active.ID != ensuredID {
		return 0, &ErrSetMismatch{
			ActiveModel: active.ModelID, EnsuredModel: p.EmbedModel,
			ActiveEndpoint: active.EndpointLabel, EnsuredEndpoint: p.EmbedEndpointLabel,
		}
	}
	return ensuredID, nil
}

// Upsert ingests raw JSON documents in order.
func (p *Pipeline) Upsert(ctx context.Context, raws []json.RawMessage) (UpsertResult, error) {
	setID, err := p.resolveEmbeddingSet(ctx)
	if err != nil {
		return UpsertResult{}, err
	}
	runID, err := p.Store.InsertRun(ctx, "running")
	if err != nil {
		return UpsertResult{}, fmt.Errorf("ingest: insert run: %w", err)
	}
	chunkCfg := chunk.Config{MaxTokens: p.MaxTokens, Window: p.TranscriptWindow}
	var docs []DocumentResult
	runHasErrors := false
	for _, raw := range raws {
		res := p.upsertOne(ctx, setID, runID, raw, chunkCfg)
		docs = append(docs, res.doc)
		if res.runError {
			runHasErrors = true
		}
	}
	status := "completed"
	if runHasErrors {
		status = "completed_with_errors"
	}
	if err := p.Store.FinishRun(ctx, runID, status); err != nil {
		return UpsertResult{}, fmt.Errorf("ingest: finish run: %w", err)
	}
	return UpsertResult{RunID: runID, Embedding: "synchronous", Documents: docs}, nil
}

type oneResult struct {
	doc      DocumentResult
	runError bool
}

func (p *Pipeline) upsertOne(ctx context.Context, setID, runID int64, raw json.RawMessage, chunkCfg chunk.Config) oneResult {
	doc, verr := contract.Validate(raw, p.MaxDocumentBytes)
	if verr != nil {
		provider, externalID := doc.Provider, doc.ExternalID
		if provider == "" {
			provider, externalID = idsFromRaw(raw)
		}
		res := rejectedDoc(provider, externalID, verr)
		_ = p.Store.InsertRunItem(ctx, runID, provider, externalID, "rejected", nil)
		p.logDoc(ctx, res, "rejected", "")
		return oneResult{doc: res, runError: true}
	}
	doc = contract.Normalize(doc)
	chunks, err := chunk.Split(doc, chunkCfg)
	if err != nil {
		res := DocumentResult{
			Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected",
			Reasons: []Reason{{Code: "chunk_failed", Path: "", Message: "chunking failed"}},
		}
		_ = p.Store.InsertRunItem(ctx, runID, doc.Provider, doc.ExternalID, "rejected", nil)
		p.logDoc(ctx, res, "rejected", "chunk_failed")
		return oneResult{doc: res, runError: true}
	}
	if len(chunks) == 0 {
		res := DocumentResult{
			Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected",
			Reasons: []Reason{{Code: "empty_chunks", Path: "", Message: "document produced no chunks"}},
		}
		_ = p.Store.InsertRunItem(ctx, runID, doc.Provider, doc.ExternalID, "rejected", nil)
		p.logDoc(ctx, res, "rejected", "empty_chunks")
		return oneResult{doc: res, runError: true}
	}
	id, err := p.Store.FindDocument(ctx, doc.Provider, doc.ExternalID)
	found := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return oneResult{doc: DocumentResult{
			Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected",
			Reasons: []Reason{{Code: "store_failed", Path: "", Message: "store error"}},
		}, runError: true}
	}
	status := "created"
	var reasons []Reason
	embeddingState := "pending_embedding"
	in := store.NewDocument{Doc: doc, Chunks: chunks}

	if !found {
		in.EmbeddingState = "pending_embedding"
		id, err = p.Store.CreateDocument(ctx, in)
		if err != nil {
			return oneResult{doc: DocumentResult{
				Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected",
				Reasons: []Reason{{Code: "store_failed", Path: "", Message: "store error"}},
			}, runError: true}
		}
	} else {
		stored, err := p.Store.ListChunks(ctx, id)
		if err != nil {
			return oneResult{doc: DocumentResult{Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected"}, runError: true}
		}
		vectors, err := p.Store.ListChunkVectors(ctx, id, setID)
		if err != nil {
			return oneResult{doc: DocumentResult{Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected"}, runError: true}
		}
		meta, err := p.Store.GetDocumentMeta(ctx, id)
		if err != nil {
			return oneResult{doc: DocumentResult{Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected"}, runError: true}
		}
		hashesMatch := slices.Equal(chunkHashes(stored), splitHashes(chunks))
		metaMatch := metadataMatches(meta, doc)
		allEmbedded := len(vectors) == len(stored) && len(stored) > 0
		storedCounts, _ := p.Store.DocumentCounts(ctx, id)
		sectionsMatch := storedCounts.Sections == int64(len(doc.Sections)) && storedCounts.Segments == int64(len(doc.Segments))
		if hashesMatch && metaMatch && allEmbedded && sectionsMatch {
			if err := p.fillSectionParagraphs(ctx, id, doc); err != nil {
				return oneResult{doc: DocumentResult{
					Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected",
					Reasons: []Reason{{Code: "store_failed", Path: "", Message: "store error"}},
				}, runError: true}
			}
			status = "unchanged"
			embeddingState = meta.EmbeddingState
			counts, _ := p.Store.DocumentCounts(ctx, id)
			res := DocumentResult{
				Provider: doc.Provider, ExternalID: doc.ExternalID, Status: status,
				Counts: countsToItem(counts, len(vectors)), EmbeddingState: embeddingState,
			}
			_ = p.Store.InsertRunItem(ctx, runID, doc.Provider, doc.ExternalID, status, &id)
			p.logDoc(ctx, res, status, "")
			return oneResult{doc: res}
		}
		if hashesMatch && sectionsMatch && metaMatch {
			status = "updated"
			embeddingState = meta.EmbeddingState
			goto embedPass
		}
		if hashesMatch && sectionsMatch && !metaMatch {
			status = "updated"
			if err := p.Store.UpdateDocumentMeta(ctx, id, doc, meta.EmbeddingState); err != nil {
				return oneResult{doc: DocumentResult{Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected"}, runError: true}
			}
			if err := p.fillSectionParagraphs(ctx, id, doc); err != nil {
				return oneResult{doc: DocumentResult{
					Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected",
					Reasons: []Reason{{Code: "store_failed", Path: "", Message: "store error"}},
				}, runError: true}
			}
			embeddingState = meta.EmbeddingState
			vectors, _ = p.Store.ListChunkVectors(ctx, id, setID)
			if allEmbedded {
				counts, _ := p.Store.DocumentCounts(ctx, id)
				res := DocumentResult{
					Provider: doc.Provider, ExternalID: doc.ExternalID, Status: status,
					Counts: countsToItem(counts, len(vectors)), EmbeddingState: embeddingState,
				}
				_ = p.Store.InsertRunItem(ctx, runID, doc.Provider, doc.ExternalID, status, &id)
				p.logDoc(ctx, res, status, "")
				return oneResult{doc: res}
			}
			goto embedPass
		}
		status = "updated"
		keep := make(map[string]pgvector.HalfVector)
		for _, v := range vectors {
			keep[v.ContentHash] = v.Embedding
		}
		allInKeep := true
		for _, c := range chunks {
			if _, ok := keep[c.ContentHash]; !ok {
				allInKeep = false
				break
			}
		}
		if allInKeep {
			in.EmbeddingState = "embedded"
			embeddingState = "embedded"
		} else {
			in.EmbeddingState = "pending_embedding"
			embeddingState = "pending_embedding"
		}
		if err := p.Store.ReplaceDocumentContent(ctx, id, in, keep, setID); err != nil {
			return oneResult{doc: DocumentResult{Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected"}, runError: true}
		}
	}

embedPass:
	storedChunks, err := p.Store.ListChunks(ctx, id)
	if err != nil {
		return oneResult{doc: DocumentResult{Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected"}, runError: true}
	}
	vectors, err := p.Store.ListChunkVectors(ctx, id, setID)
	if err != nil {
		return oneResult{doc: DocumentResult{Provider: doc.Provider, ExternalID: doc.ExternalID, Status: "rejected"}, runError: true}
	}
	hasVector := make(map[int64]bool, len(vectors))
	hashToID := make(map[string]int64, len(storedChunks))
	for _, c := range storedChunks {
		hashToID[c.ContentHash] = c.ID
	}
	for _, v := range vectors {
		if cid, ok := hashToID[v.ContentHash]; ok {
			hasVector[cid] = true
		}
	}
	var todo []string
	var todoIDs []int64
	for _, c := range storedChunks {
		if !hasVector[c.ID] {
			for _, nc := range chunks {
				if nc.ContentHash == c.ContentHash {
					todo = append(todo, nc.SearchText)
					todoIDs = append(todoIDs, c.ID)
					break
				}
			}
		}
	}
	embedded := len(vectors)
	if len(todo) > 0 {
		vecs, err := p.Embedder.EmbedDocuments(ctx, todo)
		if err != nil {
			reasons = append(reasons, Reason{Code: "embed_failed", Path: "", Message: "embedding failed"})
			embeddingState = "pending_embedding"
		} else {
			for i, v := range vecs {
				hv := pgvector.NewHalfVector(v)
				if err := p.Store.InsertChunkEmbedding(ctx, todoIDs[i], setID, hv); err != nil {
					reasons = append(reasons, Reason{Code: "embed_failed", Path: "", Message: "embedding failed"})
					embeddingState = "pending_embedding"
					break
				}
				embedded++
			}
			if len(reasons) == 0 {
				embeddingState = "embedded"
				_ = p.Store.SetEmbeddingState(ctx, id, "embedded")
			}
		}
	} else if embeddingState == "pending_embedding" && status != "unchanged" {
		if embedded == len(storedChunks) && len(storedChunks) > 0 {
			embeddingState = "embedded"
			_ = p.Store.SetEmbeddingState(ctx, id, "embedded")
		}
	}
	counts, _ := p.Store.DocumentCounts(ctx, id)
	res := DocumentResult{
		Provider: doc.Provider, ExternalID: doc.ExternalID, Status: status,
		Reasons: reasons, Counts: countsToItem(counts, embedded), EmbeddingState: embeddingState,
	}
	_ = p.Store.InsertRunItem(ctx, runID, doc.Provider, doc.ExternalID, status, &id)
	errClass := ""
	if len(reasons) > 0 {
		errClass = reasons[0].Code
		runHas := true
		p.logDoc(ctx, res, status, errClass)
		return oneResult{doc: res, runError: runHas}
	}
	p.logDoc(ctx, res, status, errClass)
	p.warnBookShape(ctx, doc, chunks)
	return oneResult{doc: res}
}

func (p *Pipeline) fillSectionParagraphs(ctx context.Context, id int64, doc contract.Document) error {
	for i, sec := range doc.Sections {
		if len(sec.ParagraphStarts) > 0 {
			if _, err := p.Store.UpdateSectionParagraphStarts(ctx, id, i, sec.ParagraphStarts); err != nil {
				return err
			}
		}
		if _, err := p.Store.UpdateSectionHeadingStarts(ctx, id, i, sec.HeadingStarts); err != nil {
			return err
		}
	}
	return nil
}

func idsFromRaw(raw json.RawMessage) (string, string) {
	var partial struct {
		Provider   string `json:"provider"`
		ExternalID string `json:"external_id"`
	}
	_ = json.Unmarshal(raw, &partial)
	if partial.Provider == "" {
		partial.Provider = "unknown"
	}
	if partial.ExternalID == "" {
		partial.ExternalID = "unknown"
	}
	return partial.Provider, partial.ExternalID
}

func rejectedDoc(provider, externalID string, verr *contract.Error) DocumentResult {
	if provider == "" {
		provider = "unknown"
	}
	if externalID == "" {
		externalID = "unknown"
	}
	reasons := make([]Reason, len(verr.Violations))
	for i, v := range verr.Violations {
		reasons[i] = Reason{Code: string(v.Code), Path: v.Path, Message: v.Message}
	}
	return DocumentResult{Provider: provider, ExternalID: externalID, Status: "rejected", Reasons: reasons}
}

func countsToItem(c store.Counts, embedded int) ItemCounts {
	return ItemCounts{
		Sections: int(c.Sections), Segments: int(c.Segments),
		Chunks: int(c.Chunks), Embedded: embedded,
	}
}

func (p *Pipeline) logDoc(ctx context.Context, res DocumentResult, outcome, errClass string) {
	if p.Log == nil {
		return
	}
	attrs := []any{
		"component", "ingest", "event", "ingest_document",
		"request_id", requestID(ctx),
		"provider", res.Provider, "external_id", res.ExternalID,
		"outcome", outcome,
		"sections", res.Counts.Sections, "segments", res.Counts.Segments,
		"chunks", res.Counts.Chunks, "embedded", res.Counts.Embedded,
	}
	if errClass != "" {
		attrs = append(attrs, "error_class", errClass)
	}
	p.Log.Info("ingest document", attrs...)
}

// A book is flagged only when it is one flat section *and* shorter than a plausible
// book: the corpus median is 176 chunks per book and 4 per article. A warning, never
// a refusal — a single-file monograph is real.
const (
	minBookSections        = 2
	minPlausibleBookChunks = 20
)

func (p *Pipeline) warnBookShape(ctx context.Context, doc contract.Document, chunks []chunk.Chunk) {
	if p.Log == nil || doc.Kind != contract.KindBook || len(chunks) == 0 {
		return
	}
	if len(chunks) >= minPlausibleBookChunks {
		return
	}
	paths := 0
	seen := make(map[string]bool, 1)
	chars := 0
	for _, c := range chunks {
		chars += len(c.Text)
		key := strings.Join(c.SectionPath, "\x00")
		if !seen[key] {
			seen[key] = true
			paths++
		}
	}
	if paths >= minBookSections {
		return
	}
	p.Log.Warn("ingest book has one section",
		"component", "ingest", "event", "ingest_book_one_section",
		"request_id", requestID(ctx),
		"provider", doc.Provider, "external_id", doc.ExternalID,
		"chunks", len(chunks), "chars", chars)
}
