package ingest

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
)

// DeleteRef names one document to delete.
type DeleteRef struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
}

// DeleteResult is one delete outcome.
type DeleteResult struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
	Status     string `json:"status"`
}

// DeleteResponse is the DELETE body.
type DeleteResponse struct {
	Documents []DeleteResult `json:"documents"`
}

// Delete removes documents by provider and external id.
func (p *Pipeline) Delete(ctx context.Context, refs []DeleteRef) (DeleteResponse, error) {
	if p.Store == nil {
		return DeleteResponse{}, ErrNotConfigured
	}
	var docs []DeleteResult
	for _, ref := range refs {
		if !validProvider(ref.Provider) || !validExternalID(ref.ExternalID) {
			docs = append(docs, DeleteResult{Provider: ref.Provider, ExternalID: ref.ExternalID, Status: "rejected"})
			continue
		}
		id, err := p.Store.FindDocument(ctx, ref.Provider, ref.ExternalID)
		if errors.Is(err, pgx.ErrNoRows) {
			docs = append(docs, DeleteResult{Provider: ref.Provider, ExternalID: ref.ExternalID, Status: "not_found"})
			continue
		}
		if err != nil {
			return DeleteResponse{}, fmt.Errorf("ingest: find document: %w", err)
		}
		if _, err := p.Store.DocumentCounts(ctx, id); err != nil {
			return DeleteResponse{}, fmt.Errorf("ingest: document counts: %w", err)
		}
		if err := p.Store.DeleteDocument(ctx, id); err != nil {
			return DeleteResponse{}, fmt.Errorf("ingest: delete document: %w", err)
		}
		docs = append(docs, DeleteResult{Provider: ref.Provider, ExternalID: ref.ExternalID, Status: "deleted"})
	}
	return DeleteResponse{Documents: docs}, nil
}

// ReconcileResponse lists removed documents.
type ReconcileResponse struct {
	Removed []ReconcileRemoved `json:"removed"`
}

// ReconcileRemoved is one deleted document.
type ReconcileRemoved struct {
	ExternalID string `json:"external_id"`
	DocumentID int64  `json:"document_id"`
}

// Reconcile deletes provider documents not in externalIDs.
func (p *Pipeline) Reconcile(ctx context.Context, provider string, externalIDs []string, allowEmpty bool) (ReconcileResponse, error) {
	if p.Store == nil {
		return ReconcileResponse{}, ErrNotConfigured
	}
	if !validProvider(provider) {
		return ReconcileResponse{}, fmt.Errorf("ingest: invalid provider")
	}
	if len(externalIDs) == 0 && !allowEmpty {
		return ReconcileResponse{}, ErrEmptyReconcile
	}
	refs, err := p.Store.ListExternalIDs(ctx, provider)
	if err != nil {
		return ReconcileResponse{}, fmt.Errorf("ingest: list external ids: %w", err)
	}
	var removed []ReconcileRemoved
	for _, ref := range refs {
		if slices.Contains(externalIDs, ref.ExternalID) {
			continue
		}
		if err := p.Store.DeleteDocument(ctx, ref.ID); err != nil {
			return ReconcileResponse{}, fmt.Errorf("ingest: delete document: %w", err)
		}
		removed = append(removed, ReconcileRemoved{ExternalID: ref.ExternalID, DocumentID: ref.ID})
	}
	return ReconcileResponse{Removed: removed}, nil
}
