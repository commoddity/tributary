package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/research"
)

// DebugRunner assembles the debug bundle for one conversation.
type DebugRunner interface {
	DebugBundle(ctx context.Context, owner string, conversationID uuid.UUID) (research.Bundle, error)
}

func (h *clarifyHandler) getDebugExport(w http.ResponseWriter, r *http.Request) {
	if !h.deps.DebugEnabled {
		h.reject(w, "debug_export", http.StatusNotFound, "debug_export_disabled", "debug export is not enabled")
		return
	}
	if h.deps.Debug == nil {
		h.reject(w, "debug_export", http.StatusServiceUnavailable, "not_configured", "research is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, "debug_export", http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	convID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.reject(w, "debug_export", http.StatusNotFound, "conversation_not_found", "conversation not found")
		return
	}
	bundle, err := h.deps.Debug.DebugBundle(r.Context(), id.Subject, convID)
	switch {
	case errors.Is(err, research.ErrNotFound), errors.Is(err, store.ErrConversationNotFound):
		h.reject(w, "debug_export", http.StatusNotFound, "conversation_not_found", "conversation not found")
	case errors.Is(err, research.ErrDebugUnavailable):
		h.reject(w, "debug_export", http.StatusServiceUnavailable, "not_configured", "debug export is not configured")
	case err != nil:
		h.log.Error("debug_export", "outcome", "failure", "operation", "debug_export",
			"error_class", "internal", "error", err.Error())
		writeAPIError(w, http.StatusInternalServerError, "internal", "internal error")
	default:
		w.Header().Set("Content-Disposition", `attachment; filename="debug-`+convID.String()+`.json"`)
		h.log.Info("debug_export", "outcome", "written", "conversation_id", convID.String(), "jobs", len(bundle.Jobs))
		writeJSON(w, http.StatusOK, bundle)
	}
}
