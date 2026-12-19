package ingest

import (
	"context"

	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
)

// Writer is the store surface the ingest pipeline uses.
type Writer interface {
	EnsureEmbeddingSet(ctx context.Context, modelID, endpointLabel string) (int64, error)
	ActiveEmbeddingSet(ctx context.Context) (store.EmbeddingSet, error)
	ActivateEmbeddingSet(ctx context.Context, id int64) error
	FindDocument(ctx context.Context, provider, externalID string) (int64, error)
	CreateDocument(ctx context.Context, in store.NewDocument) (int64, error)
	ListChunks(ctx context.Context, documentID int64) ([]store.StoredChunk, error)
	ListChunkVectors(ctx context.Context, documentID, embeddingSetID int64) ([]store.ChunkVector, error)
	GetDocumentMeta(ctx context.Context, id int64) (store.DocumentMeta, error)
	UpdateDocumentMeta(ctx context.Context, id int64, doc contract.Document, embeddingState string) error
	ReplaceDocumentContent(ctx context.Context, id int64, in store.NewDocument, keep map[string]pgvector.HalfVector, embeddingSetID int64) error
	InsertChunkEmbedding(ctx context.Context, chunkID, embeddingSetID int64, v pgvector.HalfVector) error
	SetEmbeddingState(ctx context.Context, id int64, state string) error
	InsertRun(ctx context.Context, status string) (int64, error)
	FinishRun(ctx context.Context, id int64, status string) error
	InsertRunItem(ctx context.Context, runID int64, providerSlug, externalID, outcome string, documentID *int64) error
	DocumentCounts(ctx context.Context, id int64) (store.Counts, error)
	DeleteDocument(ctx context.Context, id int64) error
	UpdateSectionParagraphStarts(ctx context.Context, documentID int64, ordinal int, starts []int) (int64, error)
	UpdateSectionHeadingStarts(ctx context.Context, documentID int64, ordinal int, starts []int) (int64, error)
	ListExternalIDs(ctx context.Context, provider string) ([]store.ExternalRef, error)
	GetRun(ctx context.Context, id int64) (store.IngestRun, error)
}
