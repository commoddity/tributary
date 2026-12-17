package api

import (
	"net/http"

	"github.com/commoddity/tributary/backend/search"
)

func (h *handler) getCorpusStats(w http.ResponseWriter, r *http.Request) {
	if h.deps.Retriever == nil {
		h.reject(w, http.StatusServiceUnavailable, "corpus_stats", "not_configured", "search is not configured")
		return
	}
	source, ok := h.deps.Retriever.(search.CorpusStatsSource)
	if !ok {
		writeJSON(w, http.StatusOK, corpusStatsJSON{
			Kinds: []kindJSON{},
		})
		return
	}
	got, err := source.CorpusStats(r.Context())
	if err != nil {
		h.writeErr(w, "corpus_stats", err)
		return
	}
	kinds := make([]kindJSON, 0, len(got.Kinds))
	for _, kind := range got.Kinds {
		kinds = append(kinds, kindJSON{Kind: kind.Kind, Count: kind.Count})
	}
	var embedding *embeddingJSON
	if got.ActiveEmbedding != nil {
		embedding = &embeddingJSON{
			ModelID: got.ActiveEmbedding.ModelID, Dimensions: got.ActiveEmbedding.Dimensions,
			EndpointLabel: got.ActiveEmbedding.EndpointLabel,
		}
	}
	writeJSON(w, http.StatusOK, corpusStatsJSON{
		Documents: got.Documents, Chunks: got.Chunks, EmbeddedChunks: got.EmbeddedChunks,
		PendingEmbedding: got.PendingEmbedding, DatabaseSizeBytes: got.DatabaseSizeBytes,
		Kinds: kinds, ActiveEmbedding: embedding,
	})
}

type corpusStatsJSON struct {
	Documents         int64          `json:"documents"`
	Chunks            int64          `json:"chunks"`
	EmbeddedChunks    int64          `json:"embedded_chunks"`
	PendingEmbedding  int64          `json:"pending_embedding"`
	DatabaseSizeBytes int64          `json:"database_size_bytes"`
	Kinds             []kindJSON     `json:"kinds"`
	ActiveEmbedding   *embeddingJSON `json:"active_embedding"`
}

type embeddingJSON struct {
	ModelID       string `json:"model_id"`
	Dimensions    int    `json:"dimensions"`
	EndpointLabel string `json:"endpoint_label"`
}
