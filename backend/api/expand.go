package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/reading"
)

func (h *handler) postExpand(w http.ResponseWriter, r *http.Request) {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		h.reject(w, http.StatusBadRequest, "expand", "invalid_body", "invalid request body")
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxExpandBody))
	if err != nil {
		h.reject(w, http.StatusRequestEntityTooLarge, "expand", "too_large", "request body too large")
		return
	}
	var body struct {
		ChunkID int64 `json:"chunk_id"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		h.reject(w, http.StatusBadRequest, "expand", "invalid_chunk_id", "chunk_id is invalid")
		return
	}
	if body.ChunkID <= 0 {
		h.reject(w, http.StatusBadRequest, "expand", "invalid_chunk_id", "chunk_id is invalid")
		return
	}
	if h.deps.Retriever == nil {
		h.reject(w, http.StatusServiceUnavailable, "expand", "not_configured", "search is not configured")
		return
	}
	unit, err := h.deps.Retriever.Expand(r.Context(), body.ChunkID)
	if err != nil {
		h.writeErr(w, "expand", err)
		return
	}
	shown, err := policy.Present(h.deps.Policy, policy.Passage{
		Text: unit.Text, CanonicalURL: unit.CanonicalURL, DeepLink: unit.DeepLink,
	})
	if err != nil {
		h.reject(w, http.StatusInternalServerError, "expand", "internal", "internal error")
		return
	}
	path := unit.Locator.SectionPath
	if path == nil {
		path = []string{}
	}
	writeJSON(w, http.StatusOK, expandJSON{
		ChunkID: unit.ChunkID, Title: unit.Title, Kind: string(unit.Kind), Text: shown.Body(),
		Locator: reading.Locator{
			DocumentID: unit.Locator.DocumentID, SectionPath: path,
			StartMs: unit.Locator.StartMs, EndMs: unit.Locator.EndMs,
			StartChar: unit.Locator.StartChar, EndChar: unit.Locator.EndChar,
			ReproducedWork: unit.Locator.ReproducedWork, ReproducedAuthors: unit.Locator.ReproducedAuthors,
		},
		DeepLink: shown.DeepLink(), Truncated: shown.Truncated(),
	})
}

type expandJSON struct {
	ChunkID   int64           `json:"chunk_id"`
	Title     string          `json:"title"`
	Kind      string          `json:"kind"`
	Text      string          `json:"text"`
	Locator   reading.Locator `json:"locator"`
	DeepLink  string          `json:"deep_link"`
	Truncated bool            `json:"truncated"`
}
