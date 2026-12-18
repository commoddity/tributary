package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/usage"
)

const maxClarifyBody = 16_384

// ClarifyDeps wires the clarification stream and the conversation read routes.
type ClarifyDeps struct {
	Runner          ClarifyRunner
	Store           conversationPersistence
	Policy          policy.Settings
	MaxMessageBytes int
	Heartbeat       time.Duration
	Prompts         prompts.Loader
	Log             *slog.Logger
	// Limiter meters and limits a clarification. Nil leaves it unmetered.
	Limiter      ClarifyLimiter
	Debug        DebugRunner
	DebugEnabled bool
}

// ClarifyRunner answers one follow-up question from a finished report.
//
// The service owns the report, the thread and the citation numbering, so this stays a
// transport concern: the handler authorizes, meters and forwards events.
type ClarifyRunner interface {
	// Get is the ownership check the route performs before it opens a stream. A job
	// that is not the caller's reports research.ErrNotFound, which the handler turns
	// into 404 rather than clarifying someone else's report.
	Get(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
	// AssemblePrompt reports the byte size of the prompt a clarification would send,
	// assembling the report's passages without writing anything.
	AssemblePrompt(ctx context.Context, owner string, id uuid.UUID, question string) (int, error)
	Clarify(ctx context.Context, owner string, id uuid.UUID, question string, sink func(clarify.Event) error) error
}

// ClarifyLimiter admits a request and settles it afterwards. *usage.Limiter
// satisfies it through UsageAdapter.
type ClarifyLimiter interface {
	Reserve(ctx context.Context, in usage.ReserveInput) (UsageHandle, error)
}

// UsageHandle is one admitted request. Settle reports the model calls it made;
// Release drops the reservation when no answer was produced.
type UsageHandle interface {
	Settle(ctx context.Context, records []model.UsageRecord) error
	Release(ctx context.Context) error
}

type conversationPersistence interface {
	BeginChatTurn(ctx context.Context, owner string, convID *uuid.UUID, userText string) (store.ChatTurn, error)
	SaveAssistantMessage(ctx context.Context, in store.AssistantSave) error
	ListConversations(ctx context.Context, owner string, limit int) ([]store.ConversationSummary, error)
	GetConversation(ctx context.Context, owner string, id uuid.UUID) (store.ConversationDetail, error)
	SetConversationArchived(ctx context.Context, owner string, id uuid.UUID, archived bool) error
	DeleteConversation(ctx context.Context, owner string, id uuid.UUID) error
}

type clarifyHandler struct {
	deps ClarifyDeps
	log  *slog.Logger
}

// ClarifyHandlers are the clarification and conversation routes, bound by the router.
type ClarifyHandlers struct {
	Post        http.Handler
	List        http.Handler
	Get         http.Handler
	Patch       http.Handler
	Delete      http.Handler
	DebugExport http.Handler
}

// NewClarify builds the clarification and conversation handlers.
func NewClarify(d ClarifyDeps) ClarifyHandlers {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	if d.Heartbeat <= 0 {
		d.Heartbeat = defaultHeartbeat
	}
	h := &clarifyHandler{deps: d, log: logx.WithComponent(d.Log.Handler(), "api")}
	return ClarifyHandlers{
		Post:        http.HandlerFunc(h.postClarify),
		List:        http.HandlerFunc(h.listConversations),
		Get:         http.HandlerFunc(h.getConversation),
		Patch:       http.HandlerFunc(h.patchConversation),
		Delete:      http.HandlerFunc(h.deleteConversation),
		DebugExport: http.HandlerFunc(h.getDebugExport),
	}
}

// postClarify streams one answer from a finished report's evidence.
func (h *clarifyHandler) postClarify(w http.ResponseWriter, r *http.Request) {
	if h.deps.Runner == nil || h.deps.Store == nil {
		h.reject(w, "clarify", http.StatusServiceUnavailable, "not_configured", "clarification is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, "clarify", http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	jobID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.reject(w, "clarify", http.StatusNotFound, "not_found", "research job not found")
		return
	}
	question, ok := h.parseClarifyBody(w, r)
	if !ok {
		return
	}
	if _, err := h.deps.Runner.Get(r.Context(), id.Subject, jobID); err != nil {
		if errors.Is(err, research.ErrNotFound) {
			h.reject(w, "clarify", http.StatusNotFound, "not_found", "research job not found")
			return
		}
		h.reject(w, "clarify", http.StatusInternalServerError, "internal", "internal error")
		return
	}
	promptBytes := len(question)
	assembled, aerr := h.deps.Runner.AssemblePrompt(r.Context(), id.Subject, jobID, question)
	switch {
	case aerr == nil:
		promptBytes = assembled
	case errors.Is(aerr, store.ErrReportNotFound):
	default:
		h.reject(w, "clarify", http.StatusInternalServerError, "internal", "internal error")
		return
	}
	handle, reserved := h.reserveUsage(w, r, id.Subject, promptBytes)
	if !reserved {
		return
	}
	if err := startSSE(w, r); err != nil {
		h.releaseUsage(r.Context(), handle)
		h.log.Info("clarify", "outcome", "failure", "operation", "clarify", "error_class", "internal")
		return
	}
	w.WriteHeader(http.StatusOK)
	sw, err := newSSEWriter(w, h.deps.Heartbeat)
	if err != nil {
		return
	}
	defer sw.close()

	engineCtx, cancel := context.WithCancel(r.Context())
	callRecorder := &usage.Recorder{}
	engineCtx = usage.WithRecorder(engineCtx, callRecorder)
	engineCtx = model.WithSubject(engineCtx, id.Subject)
	defer cancel()

	var done bool
	runErr := h.deps.Runner.Clarify(engineCtx, id.Subject, jobID, question, func(ev clarify.Event) error {
		if ev.Type == clarify.EventDone {
			done = true
		}
		return h.emitClarifyEvent(sw, ev)
	})
	switch {
	case runErr == nil:
	case errors.Is(runErr, context.Canceled), errors.Is(runErr, context.DeadlineExceeded):
	case errors.Is(runErr, store.ErrReportNotFound):
		_ = sw.WriteEvent("error", map[string]string{"code": "report_not_found", "message": "this job has no report yet"})
	case errors.Is(runErr, model.ErrSubjectKeyMissing):
		h.log.Info("clarify", "outcome", "failure", "operation", "clarify", "error_class", "key_missing")
		_ = sw.WriteEvent("error", map[string]string{
			"code":    "key_missing",
			"message": "add a DeepSeek API key in the admin panel before asking questions",
		})
	case errors.Is(runErr, model.ErrRefused):
		h.log.Info("clarify", "outcome", "failure", "operation", "clarify",
			"error_class", "model_refused", "error", redactedClarifyErr(runErr))
		_ = sw.WriteEvent("error", map[string]string{
			"code":    "model_refused",
			"message": "the model declined to answer this question from the report",
		})
	default:
		h.log.Info("clarify", "outcome", "failure", "operation", "clarify",
			"error_class", "answer_failed", "error", redactedClarifyErr(runErr))
		_ = sw.WriteEvent("error", map[string]string{"code": "answer_failed", "message": "answer failed"})
	}

	if done {
		h.settleUsage(context.Background(), handle, callRecorder)
	} else {
		h.releaseUsage(context.Background(), handle)
	}
}

// emitClarifyEvent writes one engine event as its SSE counterpart.
func (h *clarifyHandler) emitClarifyEvent(sw *sseWriter, ev clarify.Event) error {
	switch ev.Type {
	case clarify.EventMeta:
		return sw.WriteEvent("meta", map[string]string{
			"conversation_id": ev.ConversationID, "message_id": ev.MessageID,
		})
	case clarify.EventStatus:
		return sw.WriteEvent("status", map[string]string{"phase": string(ev.Phase)})
	case clarify.EventToken:
		return sw.WriteEvent("token", map[string]string{"text": ev.Text})
	case clarify.EventCitation:
		quote := ev.Quote
		trimmed, err := policy.Present(h.deps.Policy, policy.Passage{Text: ev.Quote, DeepLink: ev.DeepLink})
		if err == nil {
			quote = trimmed.Body()
		}
		payload := map[string]any{
			"n": ev.N, "chunk_id": ev.ChunkID, "document_id": ev.DocumentID,
			"title": ev.Title, "kind": ev.Kind, "source": ev.Source, "quote": quote,
			"locator": ev.Locator, "deep_link": ev.DeepLink,
		}
		if ev.SourceName != "" {
			payload["source_name"] = ev.SourceName
		}
		if ev.SourceURL != "" {
			payload["source_url"] = ev.SourceURL
		}
		if ev.Summary != "" {
			payload["summary"] = ev.Summary
		}
		if len(ev.Authors) > 0 {
			payload["authors"] = ev.Authors
		}
		if ev.SourceLink != "" {
			payload["source_link"] = ev.SourceLink
		}
		if ev.PublishedAt != nil {
			payload["published_at"] = ev.PublishedAt.UTC().Format(time.RFC3339)
		}
		if ev.ReproducedWork != "" {
			payload["reproduced_work"] = ev.ReproducedWork
		}
		if len(ev.ReproducedAuthors) > 0 {
			payload["reproduced_authors"] = ev.ReproducedAuthors
		}
		if ev.Claim != "" {
			payload["claim"] = ev.Claim
		}
		return sw.WriteEvent("citation", payload)
	case clarify.EventWarning:
		return sw.WriteEvent("warning", map[string]string{"message": ev.Message})
	case clarify.EventDone:
		usageJSON := map[string]int{
			"input_tokens":        ev.Usage.InputTokens,
			"output_tokens":       ev.Usage.OutputTokens,
			"reasoning_tokens":    ev.Usage.ReasoningTokens,
			"cached_input_tokens": ev.Usage.CachedInputTokens,
		}
		return sw.WriteEvent("done", map[string]any{
			"usage": usageJSON, "model": ev.Model, "provider": ev.Provider,
		})
	default:
		return nil
	}
}

// reserveUsage checks the limits before any stream bytes are written. It writes
// the refusal and returns false when the request must stop.
func (h *clarifyHandler) reserveUsage(w http.ResponseWriter, r *http.Request, subject string, promptBytes int) (UsageHandle, bool) {
	if h.deps.Limiter == nil {
		return nil, true
	}
	ctx := r.Context()
	if id, ok := auth.IdentityFromContext(ctx); ok && id.Has(auth.AdminManage) {
		ctx = auth.WithLimitExempt(ctx)
	}
	handle, err := h.deps.Limiter.Reserve(ctx, usage.ReserveInput{
		Subject: subject, Kind: usage.KindQuick, RequestID: uuid.New(), PromptBytes: promptBytes,
	})
	if err == nil {
		return handle, true
	}
	var limited *usage.LimitReachedError
	if errors.As(err, &limited) {
		h.log.Info("clarify", "outcome", "limit_reached", "limit", limited.Limit)
		body := map[string]string{
			"code":      "limit_reached",
			"message":   limitMessage(limited.Limit),
			"resets_at": limited.ResetAt.UTC().Format(time.RFC3339),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(body)
		return nil, false
	}
	h.reject(w, "clarify", http.StatusServiceUnavailable, "usage_unavailable", "usage limits are unavailable")
	return nil, false
}

func redactedClarifyErr(err error) string {
	if err == nil {
		return ""
	}
	return research.RedactTechnical(err.Error())
}

// limitMessage names the limit in the copy the user sees.
func limitMessage(limit string) string {
	if limit == usage.LimitCap {
		return "the monthly spending cap has been reached"
	}
	return "the daily answer limit has been reached"
}

func (h *clarifyHandler) settleUsage(ctx context.Context, handle UsageHandle, rec *usage.Recorder) {
	if handle == nil {
		return
	}
	if err := handle.Settle(ctx, rec.Records()); err != nil {
		h.log.Info("clarify", "outcome", "failure", "operation", "usage_settle", "error_class", "store")
	}
}

func (h *clarifyHandler) releaseUsage(ctx context.Context, handle UsageHandle) {
	if handle == nil {
		return
	}
	if err := handle.Release(ctx); err != nil {
		h.log.Info("clarify", "outcome", "failure", "operation", "usage_release", "error_class", "store")
	}
}

// parseClarifyBody reads the one field a clarification carries.
func (h *clarifyHandler) parseClarifyBody(w http.ResponseWriter, r *http.Request) (string, bool) {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		h.reject(w, "clarify", http.StatusBadRequest, "invalid_body", "invalid request body")
		return "", false
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxClarifyBody))
	if err != nil {
		h.reject(w, "clarify", http.StatusRequestEntityTooLarge, "too_large", "request body too large")
		return "", false
	}
	var body struct {
		Question string `json:"question"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		h.reject(w, "clarify", http.StatusBadRequest, "invalid_body", "invalid request body")
		return "", false
	}
	question := strings.TrimSpace(body.Question)
	if question == "" {
		h.reject(w, "clarify", http.StatusBadRequest, "empty_question", "question is empty")
		return "", false
	}
	max := h.deps.MaxMessageBytes
	if max <= 0 {
		max = 2000
	}
	if len(question) > max {
		h.reject(w, "clarify", http.StatusBadRequest, "question_too_long", "question is too long")
		return "", false
	}
	return question, true
}

func (h *clarifyHandler) reject(w http.ResponseWriter, operation string, status int, code, message string) {
	h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", code)
	writeAPIError(w, status, code, message)
}
