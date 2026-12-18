package ingest

import (
	"context"
	"errors"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
)

type memStore struct {
	mu          sync.Mutex
	nextID      int64
	nextChunkID int64
	nextRunID   int64
	docs        map[string]int64
	byID        map[int64]*memDoc
	setID       int64
	activeSet   int64
	runs        map[int64]*store.IngestRun
}

type memDoc struct {
	doc     contract.Document
	chunks  []chunk.Chunk
	stored  []store.StoredChunk
	vectors map[int64]pgvector.HalfVector
	state   string
	counts  store.Counts
}

func newMemStore() *memStore {
	return &memStore{
		docs:  make(map[string]int64),
		byID:  make(map[int64]*memDoc),
		runs:  make(map[int64]*store.IngestRun),
		setID: 1,
	}
}

func (m *memStore) key(provider, externalID string) string { return provider + "\x00" + externalID }

func (m *memStore) EnsureEmbeddingSet(_ context.Context, _, _ string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.setID, nil
}

func (m *memStore) ActiveEmbeddingSet(_ context.Context) (store.EmbeddingSet, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activeSet == 0 {
		return store.EmbeddingSet{}, pgx.ErrNoRows
	}
	return store.EmbeddingSet{ID: m.activeSet, ModelID: "m", EndpointLabel: "local", Dimensions: 1024, Active: true}, nil
}

func (m *memStore) ActivateEmbeddingSet(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.activeSet = id
	return nil
}

func (m *memStore) FindDocument(_ context.Context, provider, externalID string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.docs[m.key(provider, externalID)]
	if !ok {
		return 0, pgx.ErrNoRows
	}
	return id, nil
}

func (m *memStore) CreateDocument(_ context.Context, in store.NewDocument) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	id := m.nextID
	d := in.Doc
	state := in.EmbeddingState
	if state == "" {
		state = "pending_embedding"
	}
	stored := make([]store.StoredChunk, len(in.Chunks))
	for i, c := range in.Chunks {
		m.nextChunkID++
		stored[i] = store.StoredChunk{ID: m.nextChunkID, Ordinal: int32(c.Ordinal), ContentHash: c.ContentHash}
	}
	secs := len(d.Sections)
	segs := len(d.Segments)
	m.byID[id] = &memDoc{
		doc: d, chunks: in.Chunks, stored: stored, vectors: map[int64]pgvector.HalfVector{},
		state: state, counts: store.Counts{Sections: int64(secs), Segments: int64(segs), Chunks: int64(len(in.Chunks))},
	}
	m.docs[m.key(d.Provider, d.ExternalID)] = id
	return id, nil
}

func (m *memStore) ListChunks(_ context.Context, id int64) ([]store.StoredChunk, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.byID[id]
	if !ok {
		return nil, errors.New("missing")
	}
	out := append([]store.StoredChunk(nil), d.stored...)
	return out, nil
}

func (m *memStore) ListChunkVectors(_ context.Context, id, _ int64) ([]store.ChunkVector, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.byID[id]
	if !ok {
		return nil, errors.New("missing")
	}
	var out []store.ChunkVector
	for _, c := range d.stored {
		if v, ok := d.vectors[c.ID]; ok {
			out = append(out, store.ChunkVector{ContentHash: c.ContentHash, Embedding: v})
		}
	}
	return out, nil
}

func (m *memStore) GetDocumentMeta(_ context.Context, id int64) (store.DocumentMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.byID[id]
	if !ok {
		return store.DocumentMeta{}, errors.New("missing")
	}
	doc := d.doc
	return store.DocumentMeta{
		Kind: doc.Kind, Title: doc.Title, Authors: doc.Authors,
		Source: doc.Source, PublishedAt: doc.PublishedAt, DatePrecision: doc.DatePrecision, UpdatedAt: doc.UpdatedAt,
		Language: doc.Language, CanonicalURL: doc.CanonicalURL, MediaURL: doc.MediaURL,
		DurationS: doc.DurationS, Summary: doc.Summary, EmbeddingState: d.state, Topics: doc.Topics,
	}, nil
}

func (m *memStore) UpdateDocumentMeta(_ context.Context, id int64, doc contract.Document, state string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.byID[id]
	if !ok {
		return errors.New("missing")
	}
	d.doc = doc
	d.state = state
	return nil
}

func (m *memStore) ReplaceDocumentContent(_ context.Context, id int64, in store.NewDocument, keep map[string]pgvector.HalfVector, _ int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.byID[id]
	if !ok {
		return errors.New("missing")
	}
	d.doc = in.Doc
	d.chunks = in.Chunks
	d.state = in.EmbeddingState
	d.vectors = map[int64]pgvector.HalfVector{}
	stored := make([]store.StoredChunk, len(in.Chunks))
	for i, c := range in.Chunks {
		m.nextChunkID++
		cid := m.nextChunkID
		stored[i] = store.StoredChunk{ID: cid, Ordinal: int32(c.Ordinal), ContentHash: c.ContentHash}
		if v, ok := keep[c.ContentHash]; ok {
			d.vectors[cid] = v
		}
	}
	d.stored = stored
	d.counts = store.Counts{
		Sections: int64(len(in.Doc.Sections)), Segments: int64(len(in.Doc.Segments)),
		Chunks: int64(len(in.Chunks)), Embeddings: int64(len(d.vectors)),
	}
	return nil
}

func (m *memStore) InsertChunkEmbedding(_ context.Context, chunkID, _ int64, v pgvector.HalfVector) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, d := range m.byID {
		if _, ok := d.vectors[chunkID]; ok || containsChunk(d, chunkID) {
			d.vectors[chunkID] = v
			d.counts.Embeddings = int64(len(d.vectors))
			return nil
		}
		for _, c := range d.stored {
			if c.ID == chunkID {
				d.vectors[chunkID] = v
				d.counts.Embeddings = int64(len(d.vectors))
				return nil
			}
		}
	}
	return errors.New("chunk missing")
}

func containsChunk(d *memDoc, id int64) bool {
	for _, c := range d.stored {
		if c.ID == id {
			return true
		}
	}
	return false
}

func (m *memStore) SetEmbeddingState(_ context.Context, id int64, state string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if d, ok := m.byID[id]; ok {
		d.state = state
		return nil
	}
	return errors.New("missing")
}

func (m *memStore) InsertRun(_ context.Context, status string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextRunID++
	id := m.nextRunID
	m.runs[id] = &store.IngestRun{ID: id, Status: status}
	return id, nil
}

func (m *memStore) FinishRun(_ context.Context, id int64, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.runs[id]; ok {
		r.Status = status
		return nil
	}
	return errors.New("missing run")
}

func (m *memStore) InsertRunItem(_ context.Context, runID int64, providerSlug, externalID, outcome string, documentID *int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.runs[runID]
	if !ok {
		return errors.New("missing run")
	}
	r.Items = append(r.Items, store.IngestRunItem{
		ProviderSlug: providerSlug, ExternalID: externalID, DocumentID: documentID, Outcome: outcome,
	})
	return nil
}

func (m *memStore) DocumentCounts(_ context.Context, id int64) (store.Counts, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if d, ok := m.byID[id]; ok {
		c := d.counts
		c.Embeddings = int64(len(d.vectors))
		return c, nil
	}
	return store.Counts{}, errors.New("missing")
}

func (m *memStore) DeleteDocument(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.byID[id]
	if !ok {
		return nil
	}
	delete(m.docs, m.key(d.doc.Provider, d.doc.ExternalID))
	delete(m.byID, id)
	return nil
}

func (m *memStore) ListExternalIDs(_ context.Context, provider string) ([]store.ExternalRef, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []store.ExternalRef
	for k, id := range m.docs {
		p, ext, _ := splitKey(k)
		if p == provider {
			out = append(out, store.ExternalRef{ExternalID: ext, ID: id})
		}
	}
	return out, nil
}

func (m *memStore) GetRun(_ context.Context, id int64) (store.IngestRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.runs[id]; ok {
		return *r, nil
	}
	return store.IngestRun{}, pgx.ErrNoRows
}

func splitKey(k string) (string, string, bool) {
	for i := 0; i < len(k); i++ {
		if k[i] == 0 {
			return k[:i], k[i+1:], true
		}
	}
	return "", "", false
}

func (m *memStore) UpdateSectionParagraphStarts(_ context.Context, documentID int64, ordinal int, starts []int) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.byID[documentID]
	if !ok || ordinal < 0 || ordinal >= len(d.doc.Sections) {
		return 0, errors.New("missing")
	}
	d.doc.Sections[ordinal].ParagraphStarts = append([]int(nil), starts...)
	return 1, nil
}

func (m *memStore) UpdateSectionHeadingStarts(_ context.Context, documentID int64, ordinal int, starts []int) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.byID[documentID]
	if !ok || ordinal < 0 || ordinal >= len(d.doc.Sections) {
		return 0, errors.New("missing")
	}
	if len(starts) == 0 {
		d.doc.Sections[ordinal].HeadingStarts = nil
	} else {
		d.doc.Sections[ordinal].HeadingStarts = append([]int(nil), starts...)
	}
	return 1, nil
}

func (m *memStore) docCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.byID)
}
