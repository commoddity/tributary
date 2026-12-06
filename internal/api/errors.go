package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func searchMessage(code search.Code) string {
	switch code {
	case search.CodeEmptyQuery:
		return "query is empty"
	case search.CodeQueryTooLong:
		return "query is too long"
	case search.CodeInvalidKind:
		return "kind is invalid"
	case search.CodeInvalidTopic:
		return "topic is invalid"
	case search.CodeInvalidSource:
		return "source is invalid"
	case search.CodeInvalidLanguage:
		return "language is invalid"
	case search.CodeInvalidProvider:
		return "provider is invalid"
	case search.CodeInvalidDocumentID:
		return "document id is invalid"
	case search.CodeInvalidDates:
		return "dates are invalid"
	case search.CodeInvalidLimit:
		return "limit is out of range"
	case search.CodeInvalidSection:
		return "section is invalid"
	default:
		return "invalid request"
	}
}

func (h *handler) writeSearchErr(w http.ResponseWriter, err error) {
	h.writeErr(w, "search", err)
}

func (h *handler) writeErr(w http.ResponseWriter, operation string, err error) {
	var se *search.Error
	switch {
	case errors.As(err, &se):
		h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", string(se.Code))
		writeAPIError(w, http.StatusBadRequest, string(se.Code), searchMessage(se.Code))
	case errors.Is(err, search.ErrNotConfigured):
		h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", "not_configured")
		writeAPIError(w, http.StatusServiceUnavailable, "not_configured", "embeddings are not configured")
	case errors.Is(err, search.ErrDocumentNotFound):
		h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", "not_found")
		writeAPIError(w, http.StatusNotFound, "not_found", "document not found")
	case errors.Is(err, search.ErrSectionNotFound):
		h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", "not_found")
		writeAPIError(w, http.StatusNotFound, "not_found", "section not found")
	case errors.Is(err, reading.ErrNotFound):
		h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", "not_found")
		writeAPIError(w, http.StatusNotFound, "not_found", "chunk not found")
	default:
		// Never swallow the reason. A bare `internal` here hid the cause of a
		// failing search for two rounds: the client saw a 500 and the log said
		// only "internal".
		h.log.Error(operation, "outcome", "failure", "operation", operation,
			"error_class", "internal", "error", err.Error())
		writeAPIError(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

func (h *handler) fail(w http.ResponseWriter, status int, code, message string) {
	h.reject(w, status, "search", code, message)
}

func (h *handler) reject(w http.ResponseWriter, status int, operation, code, message string) {
	h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", code)
	writeAPIError(w, status, code, message)
}
