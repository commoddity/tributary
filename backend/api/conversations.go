package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/policy"
)

const (
	defaultConvLimit = 20
	maxConvLimit     = 100
)

func (h *clarifyHandler) listConversations(w http.ResponseWriter, r *http.Request) {
	if h.deps.Store == nil {
		h.reject(w, "conversations", http.StatusServiceUnavailable, "not_configured", "chat is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, "conversations", http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	limit := defaultConvLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxConvLimit {
			h.reject(w, "conversations", http.StatusBadRequest, "invalid_limit", "limit is out of range")
			return
		}
		limit = n
	}
	rows, err := h.deps.Store.ListConversations(r.Context(), id.Subject, limit)
	if err != nil {
		h.reject(w, "conversations", http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]map[string]any, len(rows))
	for i, c := range rows {
		out[i] = map[string]any{
			"id": c.ID.String(), "title": c.Title,
			"created_at": c.CreatedAt.Format(time.RFC3339),
			"updated_at": c.UpdatedAt.Format(time.RFC3339),
			"archived":   c.Archived,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": out})
}

func (h *clarifyHandler) patchConversation(w http.ResponseWriter, r *http.Request) {
	if h.deps.Store == nil {
		h.reject(w, "conversation", http.StatusServiceUnavailable, "not_configured", "chat is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, "conversation", http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	convID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.reject(w, "conversation", http.StatusBadRequest, "invalid_body", "invalid request body")
		return
	}
	var body struct {
		Archived *bool `json:"archived"`
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1_024))
	if err != nil {
		h.reject(w, "conversation", http.StatusRequestEntityTooLarge, "too_large", "request body too large")
		return
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil || body.Archived == nil {
		h.reject(w, "conversation", http.StatusBadRequest, "invalid_body", "invalid request body")
		return
	}
	if err := h.deps.Store.SetConversationArchived(r.Context(), id.Subject, convID, *body.Archived); err != nil {
		if errors.Is(err, store.ErrConversationNotFound) {
			h.reject(w, "conversation", http.StatusNotFound, "conversation_not_found", "conversation not found")
			return
		}
		h.reject(w, "conversation", http.StatusInternalServerError, "internal", "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": convID.String(), "archived": *body.Archived})
}

func (h *clarifyHandler) deleteConversation(w http.ResponseWriter, r *http.Request) {
	if h.deps.Store == nil {
		h.reject(w, "conversation", http.StatusServiceUnavailable, "not_configured", "chat is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, "conversation", http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	convID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.reject(w, "conversation", http.StatusBadRequest, "invalid_body", "invalid request body")
		return
	}
	if err := h.deps.Store.DeleteConversation(r.Context(), id.Subject, convID); err != nil {
		if errors.Is(err, store.ErrConversationNotFound) {
			h.reject(w, "conversation", http.StatusNotFound, "conversation_not_found", "conversation not found")
			return
		}
		h.reject(w, "conversation", http.StatusInternalServerError, "internal", "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *clarifyHandler) getConversation(w http.ResponseWriter, r *http.Request) {
	if h.deps.Store == nil {
		h.reject(w, "conversation", http.StatusServiceUnavailable, "not_configured", "chat is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, "conversation", http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	convID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.reject(w, "conversation", http.StatusBadRequest, "invalid_body", "invalid request body")
		return
	}
	detail, err := h.deps.Store.GetConversation(r.Context(), id.Subject, convID)
	if err != nil {
		if errors.Is(err, store.ErrConversationNotFound) {
			h.reject(w, "conversation", http.StatusNotFound, "conversation_not_found", "conversation not found")
			return
		}
		h.reject(w, "conversation", http.StatusInternalServerError, "internal", "internal error")
		return
	}
	msgs := make([]map[string]any, len(detail.Messages))
	for i, m := range detail.Messages {
		msg := map[string]any{
			"id": m.ID.String(), "role": m.Role, "content": m.Content,
			"created_at": m.CreatedAt.Format(time.RFC3339),
		}
		if m.Kind != "" && m.Kind != store.MessageKindChat {
			msg["kind"] = m.Kind
		}
		if len(m.Payload) > 0 {
			msg["payload"] = m.Payload
		}
		if m.Model != "" {
			msg["model"] = m.Model
		}
		if m.Provider != "" {
			msg["provider"] = m.Provider
		}
		if m.PromptVersion != "" {
			msg["prompt_version"] = m.PromptVersion
		}
		if m.Role == "assistant" && (m.Usage.InputTokens > 0 || m.Usage.OutputTokens > 0) {
			msg["usage"] = map[string]int{
				"input_tokens": m.Usage.InputTokens, "output_tokens": m.Usage.OutputTokens,
				"reasoning_tokens": m.Usage.ReasoningTokens, "cached_input_tokens": m.Usage.CachedInputTokens,
			}
		}
		if len(m.Citations) > 0 {
			msg["citations"] = presentCitations(h.deps.Policy, m.Citations)
		}
		msgs[i] = msg
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": detail.ID.String(), "created_at": detail.CreatedAt.Format(time.RFC3339),
		"updated_at": detail.UpdatedAt.Format(time.RFC3339), "messages": msgs,
	})
}

func presentCitations(pol policy.Settings, cites []store.StoredCitation) []map[string]any {
	out := make([]map[string]any, len(cites))
	for i, c := range cites {
		quote := c.Quote
		if trimmed, err := policy.Present(pol, policy.Passage{Text: c.Quote, DeepLink: c.DeepLink}); err == nil {
			quote = trimmed.Body()
		}
		row := map[string]any{
			"n": c.N, "chunk_id": c.ChunkID, "document_id": c.DocumentID,
			"title": c.Title, "kind": c.Kind, "source": c.Source, "quote": quote,
			"locator": c.Locator, "deep_link": c.DeepLink,
		}
		if c.SourceName != "" {
			row["source_name"] = c.SourceName
		}
		if c.SourceURL != "" {
			row["source_url"] = c.SourceURL
		}
		if len(c.Authors) > 0 {
			row["authors"] = c.Authors
		}
		if c.SourceLink != "" {
			row["source_link"] = c.SourceLink
		}
		if c.PublishedAt != nil {
			row["published_at"] = c.PublishedAt.UTC().Format(time.RFC3339)
		}
		if c.ReproducedWork != "" {
			row["reproduced_work"] = c.ReproducedWork
		}
		if len(c.ReproducedAuthors) > 0 {
			row["reproduced_authors"] = c.ReproducedAuthors
		}
		if c.Claim != "" {
			row["claim"] = c.Claim
		}
		out[i] = row
	}
	return out
}
