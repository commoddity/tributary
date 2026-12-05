package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/research"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
)

const maxResearchBody = 16_384

// ResearchRunner creates a plan and reads it back.
type ResearchRunner interface {
	Start(ctx context.Context, owner, question, method string) (research.View, error)
	Get(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
}

// RegisterResearch mounts create and read for a research job.
func RegisterResearch(srv *server.Server, runner ResearchRunner, log *slog.Logger) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &researchHandler{runner: runner, log: logx.WithComponent(log.Handler(), "api")}
	srv.Handle("POST /v1/research", auth.ResearchRun, http.HandlerFunc(h.post))
	srv.Handle("GET /v1/research/{id}", auth.ResearchRun, http.HandlerFunc(h.get))
}

type researchHandler struct {
	runner ResearchRunner
	log    *slog.Logger
}

func (h *researchHandler) post(w http.ResponseWriter, r *http.Request) {
	if h.runner == nil {
		h.fail(w, http.StatusServiceUnavailable, "not_configured", "research is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.fail(w, http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	var body struct {
		Question string `json:"question"`
		Method   string `json:"method"`
		Filters  *struct {
			Topics  []string `json:"topics"`
			Sources []string `json:"sources"`
		} `json:"filters"`
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxResearchBody+1))
	if err != nil || len(raw) > maxResearchBody {
		h.fail(w, http.StatusBadRequest, "invalid_body", "request body is invalid")
		return
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid_body", "request body is invalid")
		return
	}
	if strings.TrimSpace(body.Question) == "" || utf8.RuneCountInString(body.Question) > 4000 {
		h.fail(w, http.StatusBadRequest, "invalid_question", "question is empty or too long")
		return
	}
	if body.Filters != nil && !validNameList(body.Filters.Topics, 32, 64) || body.Filters != nil && !validNameList(body.Filters.Sources, 32, 128) {
		h.fail(w, http.StatusBadRequest, "invalid_filter", "filters are invalid")
		return
	}
	view, err := h.runner.Start(r.Context(), id.Subject, body.Question, body.Method)
	if err != nil {
		h.writeStartErr(w, err, view)
		return
	}
	h.log.Info("research", "outcome", "created", "job_id", view.ID.String(), "state", view.State)
	writeJSON(w, http.StatusOK, researchJSON(view))
}

func (h *researchHandler) get(w http.ResponseWriter, r *http.Request) {
	if h.runner == nil {
		h.fail(w, http.StatusServiceUnavailable, "not_configured", "research is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.fail(w, http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	jobID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
		return
	}
	view, err := h.runner.Get(r.Context(), id.Subject, jobID)
	if errors.Is(err, research.ErrNotFound) {
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
		return
	}
	if err != nil {
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	writeJSON(w, http.StatusOK, researchJSON(view))
}

func (h *researchHandler) writeStartErr(w http.ResponseWriter, err error, view research.View) {
	var limited *store.ErrLimitReached
	switch {
	case errors.As(err, &limited):
		h.log.Info("research", "outcome", "limit_reached", "limit", limited.Limit)
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"code":      "limit_reached",
			"message":   researchLimitMessage(limited.Limit),
			"resets_at": limited.ResetAt.UTC().Format(time.RFC3339),
		})
	case errors.Is(err, research.ErrPlanInvalid):
		h.log.Info("research", "outcome", "plan_invalid", "job_id", view.ID.String())
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": "plan_invalid", "message": "the plan was not valid", "job": researchJSON(view),
		})
	case strings.Contains(err.Error(), "unknown method"):
		h.fail(w, http.StatusBadRequest, "unknown_method", "method is not loaded")
	case strings.Contains(err.Error(), "question length"):
		h.fail(w, http.StatusBadRequest, "invalid_question", "question is empty or too long")
	default:
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

func validNameList(values []string, maxN, maxLen int) bool {
	if len(values) > maxN {
		return false
	}
	for _, value := range values {
		n := utf8.RuneCountInString(strings.TrimSpace(value))
		if n == 0 || n > maxLen {
			return false
		}
	}
	return true
}

func researchLimitMessage(limit string) string {
	if limit == "daily" {
		return "daily research limit reached"
	}
	return "monthly cap reached"
}

func researchJSON(view research.View) map[string]any {
	plan := view.Plan
	if len(plan) == 0 {
		plan = json.RawMessage(`{}`)
	}
	return map[string]any{
		"id": view.ID, "state": view.State, "method": view.Method, "plan": plan, "error": view.Error,
	}
}

func (h *researchHandler) fail(w http.ResponseWriter, status int, code, message string) {
	h.log.Info("research", "outcome", "failure", "error_class", code)
	writeAPIError(w, status, code, message)
}
