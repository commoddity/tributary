package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/chat"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/search"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
	"github.com/commoddity/tributary/internal/usage"
)

const maxChatBody = 16_384

// ChatDeps wires chat streaming and conversation read routes.
type ChatDeps struct {
	Engine          *chat.Engine
	Store           chatPersistence
	Policy          policy.Settings
	MaxMessageBytes int
	Heartbeat       time.Duration
	Prompts         prompts.Loader
	Log             *slog.Logger
	// Limiter meters and limits chat. Nil leaves chat unmetered.
	Limiter ChatLimiter
}

// ChatLimiter admits a request and settles it afterwards. *usage.Limiter
// satisfies it through UsageAdapter.
type ChatLimiter interface {
	Reserve(ctx context.Context, in usage.ReserveInput) (UsageHandle, error)
}

// UsageHandle is one admitted request. Settle reports the model calls it made;
// Release drops the reservation when no answer was produced.
type UsageHandle interface {
	Settle(ctx context.Context, records []model.UsageRecord) error
	Release(ctx context.Context) error
}

type chatPersistence interface {
	BeginChatTurn(ctx context.Context, owner string, convID *uuid.UUID, userText string) (store.ChatTurn, error)
	SaveAssistantMessage(ctx context.Context, in store.AssistantSave) error
	ListConversations(ctx context.Context, owner string, limit int) ([]store.ConversationSummary, error)
	GetConversation(ctx context.Context, owner string, id uuid.UUID) (store.ConversationDetail, error)
	SetConversationArchived(ctx context.Context, owner string, id uuid.UUID, archived bool) error
	DeleteConversation(ctx context.Context, owner string, id uuid.UUID) error
	// HighestCitationNumber is where this conversation's numbering has reached,
	// so a new answer continues from it rather than restarting at 1.
	HighestCitationNumber(ctx context.Context, conversationID uuid.UUID) (int, error)
}

type chatHandler struct {
	deps ChatDeps
	log  *slog.Logger
}

// RegisterChat mounts chat routes on srv.
func RegisterChat(srv *server.Server, d ChatDeps) {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	if d.Heartbeat <= 0 {
		d.Heartbeat = defaultHeartbeat
	}
	h := &chatHandler{deps: d, log: logx.WithComponent(d.Log.Handler(), "api")}
	srv.Handle("POST /v1/chat", auth.ChatUse, http.HandlerFunc(h.postChat))
	srv.Handle("GET /v1/conversations", auth.ChatUse, http.HandlerFunc(h.listConversations))
	srv.Handle("GET /v1/conversations/{id}", auth.ChatUse, http.HandlerFunc(h.getConversation))
	srv.Handle("PATCH /v1/conversations/{id}", auth.ChatUse, http.HandlerFunc(h.patchConversation))
	srv.Handle("DELETE /v1/conversations/{id}", auth.ChatUse, http.HandlerFunc(h.deleteConversation))
}

func (h *chatHandler) postChat(w http.ResponseWriter, r *http.Request) {
	if h.deps.Engine == nil || h.deps.Store == nil {
		h.chatReject(w, "chat", http.StatusServiceUnavailable, "not_configured", "chat is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.chatReject(w, "chat", http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	body, convID, filters, ok := h.parseChatBody(w, r)
	if !ok {
		return
	}
	handle, reserved := h.reserveUsage(w, r, id.Subject, body)
	if !reserved {
		return
	}
	turn, err := h.deps.Store.BeginChatTurn(r.Context(), id.Subject, convID, body)
	if err != nil {
		h.releaseUsage(r.Context(), handle)
		if errors.Is(err, store.ErrConversationNotFound) {
			h.chatReject(w, "chat", http.StatusNotFound, "conversation_not_found", "conversation not found")
			return
		}
		h.chatReject(w, "chat", http.StatusInternalServerError, "internal", "internal error")
		return
	}
	if err := startSSE(w, r); err != nil {
		h.releaseUsage(r.Context(), handle)
		h.log.Info("chat", "outcome", "failure", "operation", "chat", "error_class", "internal")
		return
	}
	w.WriteHeader(http.StatusOK)
	sw, err := newSSEWriter(w, h.deps.Heartbeat)
	if err != nil {
		return
	}
	defer sw.close()

	meta := map[string]string{
		"conversation_id": turn.ConversationID.String(),
		"message_id":      turn.AssistantMessageID.String(),
	}
	if err := sw.WriteEvent("meta", meta); err != nil {
		return
	}

	state := &streamState{prompts: h.deps.Prompts}
	// Start this answer's numbering where the conversation left off. A failure
	// here must not block the answer: 1..n is what the model produced, and a
	// restart at 1 is a cosmetic regression, not a wrong citation.
	if highest, herr := h.deps.Store.HighestCitationNumber(r.Context(), turn.ConversationID); herr == nil {
		state.citationOffset = highest
	}
	engineCtx, cancel := context.WithCancel(r.Context())
	// Every model call the answer makes records here; settle writes them all.
	callRecorder := &usage.Recorder{}
	engineCtx = usage.WithRecorder(engineCtx, callRecorder)
	defer cancel()

	doneCh := make(chan error, 1)
	go func() {
		doneCh <- h.deps.Engine.Answer(engineCtx, body, filters, func(ev chat.Event) error {
			return h.emitChatEvent(sw, state, ev)
		})
	}()

	select {
	case err := <-doneCh:
		if err != nil && !errors.Is(err, context.Canceled) {
			_ = sw.WriteEvent("error", map[string]string{"code": "answer_failed", "message": "answer failed"})
		}
	case <-r.Context().Done():
		cancel()
		if err := <-doneCh; err != nil && !errors.Is(err, context.Canceled) {
			h.log.Info("chat", "outcome", "failure", "operation", "chat", "error_class", "answer_failed")
		}
	}

	// A marker held back mid-stream is written now: the answer is over, so
	// nothing more can complete it. Dropping it would silently lose the last
	// citation of the answer.
	state.mu.Lock()
	if state.held != "" {
		state.content.WriteString(state.held)
		state.held = ""
	}
	state.mu.Unlock()

	promptVer, _ := h.deps.Prompts.Version("chat_answer.prompt")
	save := store.AssistantSave{
		MessageID: turn.AssistantMessageID, Content: state.content.String(),
		Model: state.model, Provider: state.provider, PromptVersion: promptVer,
		Usage: state.usage, DoneReceived: state.gotDone, Citations: state.storedCites,
	}
	if err := h.deps.Store.SaveAssistantMessage(context.Background(), save); err != nil {
		// Log the underlying error class rather than a generic "internal": a
		// save that fails here loses the answer's citations, and a bare
		// `internal` hid exactly that for a whole CI run.
		h.log.Info("chat", "outcome", "failure", "operation", "chat_persist", "error_class", persistErrorClass(err))
	}

	// Settle the metered call with the usage the answer actually reported.
	if state.gotDone {
		h.settleUsage(context.Background(), handle, callRecorder)
	} else {
		h.releaseUsage(context.Background(), handle)
	}
}

// reserveUsage checks the limits before any stream bytes are written. It writes
// the refusal and returns false when the request must stop.
func (h *chatHandler) reserveUsage(w http.ResponseWriter, r *http.Request, subject, body string) (UsageHandle, bool) {
	if h.deps.Limiter == nil {
		return nil, true
	}
	handle, err := h.deps.Limiter.Reserve(r.Context(), usage.ReserveInput{
		Subject: subject, Kind: usage.KindQuick, RequestID: uuid.New(), PromptBytes: len(body),
	})
	if err == nil {
		return handle, true
	}
	var limited *usage.LimitReachedError
	if errors.As(err, &limited) {
		h.log.Info("chat", "outcome", "limit_reached", "limit", limited.Limit)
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
	h.chatReject(w, "chat", http.StatusServiceUnavailable, "usage_unavailable", "usage limits are unavailable")
	return nil, false
}

// limitMessage names the limit in the copy the user sees.
func limitMessage(limit string) string {
	if limit == usage.LimitCap {
		return "the monthly spending cap has been reached"
	}
	return "the daily answer limit has been reached"
}

func (h *chatHandler) settleUsage(ctx context.Context, handle UsageHandle, rec *usage.Recorder) {
	if handle == nil {
		return
	}
	if err := handle.Settle(ctx, rec.Records()); err != nil {
		h.log.Info("chat", "outcome", "failure", "operation", "usage_settle", "error_class", "store")
	}
}

func (h *chatHandler) releaseUsage(ctx context.Context, handle UsageHandle) {
	if handle == nil {
		return
	}
	if err := handle.Release(ctx); err != nil {
		h.log.Info("chat", "outcome", "failure", "operation", "usage_release", "error_class", "store")
	}
}

type streamState struct {
	prompts     prompts.Loader
	content     strings.Builder
	model       string
	provider    string
	usage       model.Usage
	gotDone     bool
	storedCites []store.StoredCitation
	// citationOffset is the highest number already shown in this conversation.
	// The model's prose cites slots 1..n for this answer, so both the markers
	// and the citation rows are shifted by it.
	citationOffset int
	// held is the tail of a citation marker that is still incomplete, e.g. "[1".
	held string
	mu   sync.Mutex
}

func (h *chatHandler) emitChatEvent(sw *sseWriter, state *streamState, ev chat.Event) error {
	switch ev.Type {
	case chat.EventStatus:
		return sw.WriteEvent("status", map[string]string{"phase": string(ev.Phase)})
	case chat.EventToken:
		// The marker is renumbered as it streams, so the live text and the
		// citation events agree. A marker that arrives split across two tokens is
		// held until it is complete, otherwise "[1" would stream and then have to
		// be corrected.
		state.mu.Lock()
		text := state.held + ev.Text
		state.held = ""
		show, hold := offsetStreamingToken(text, state.citationOffset)
		state.held = hold
		state.content.WriteString(show)
		state.mu.Unlock()
		if show == "" {
			return nil
		}
		return sw.WriteEvent("token", map[string]string{"text": show})
	case chat.EventCitation:
		quote := ev.Quote
		trimmed, err := policy.Present(h.deps.Policy, policy.Passage{Text: ev.Quote, DeepLink: ev.DeepLink})
		if err == nil {
			quote = trimmed.Body()
		}
		// Citation numbers are per conversation, not per answer. The model is
		// given passages numbered 1..n for this answer, and its prose cites those
		// slots; the reader, however, has been reading this thread and expects
		// [4] to keep meaning the same passage. The offset makes both true: the
		// prose is renumbered by the same amount as the rows, so a marker and its
		// chip always agree.
		n := ev.N + state.citationOffset
		state.mu.Lock()
		state.storedCites = append(state.storedCites, store.StoredCitation{
			N: n, ChunkID: ev.ChunkID, DocumentID: ev.DocumentID, Title: ev.Title,
			Kind: ev.Kind, Source: ev.Source, PublishedAt: ev.PublishedAt, Quote: ev.Quote,
			Locator: ev.Locator, DeepLink: ev.DeepLink,
			SourceName: ev.SourceName, SourceURL: ev.SourceURL, Authors: ev.Authors,
			SourceLink: ev.SourceLink,
		})
		state.mu.Unlock()
		payload := map[string]any{
			"n": n, "chunk_id": ev.ChunkID, "document_id": ev.DocumentID,
			"title": ev.Title, "kind": ev.Kind, "source": ev.Source, "quote": quote,
			"locator": ev.Locator, "deep_link": ev.DeepLink,
		}
		// The display name is what a citation shows; "source" above is the
		// filter identifier and reads as a provider slug. Only the name is sent
		// when present, so an unresolved source degrades to no label rather than
		// to "example-feed".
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
		// The outbound link is decided by the server. It is the page for an
		// article and the file for a book, which is what the download affordance
		// keys on; withholding it made that impossible on the client.
		if ev.SourceLink != "" {
			payload["source_link"] = ev.SourceLink
		}
		if ev.PublishedAt != nil {
			payload["published_at"] = ev.PublishedAt.UTC().Format(time.RFC3339)
		}
		return sw.WriteEvent("citation", payload)
	case chat.EventWarning:
		return sw.WriteEvent("warning", map[string]string{"message": ev.Message})
	case chat.EventDone:
		state.mu.Lock()
		state.gotDone = true
		state.model = ev.Model
		state.provider = ev.Provider
		state.usage = ev.Usage
		state.mu.Unlock()
		usage := map[string]int{
			"input_tokens":        ev.Usage.InputTokens,
			"output_tokens":       ev.Usage.OutputTokens,
			"reasoning_tokens":    ev.Usage.ReasoningTokens,
			"cached_input_tokens": ev.Usage.CachedInputTokens,
		}
		return sw.WriteEvent("done", map[string]any{
			"usage": usage, "model": ev.Model, "provider": ev.Provider,
		})
	default:
		return nil
	}
}

func (h *chatHandler) parseChatBody(w http.ResponseWriter, r *http.Request) (string, *uuid.UUID, search.SearchRequest, bool) {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		h.chatReject(w, "chat", http.StatusBadRequest, "invalid_body", "invalid request body")
		return "", nil, search.SearchRequest{}, false
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxChatBody))
	if err != nil {
		h.chatReject(w, "chat", http.StatusRequestEntityTooLarge, "too_large", "request body too large")
		return "", nil, search.SearchRequest{}, false
	}
	var body struct {
		ConversationID  *string    `json:"conversation_id"`
		Message         string     `json:"message"`
		Kinds           []string   `json:"kinds"`
		Topics          []string   `json:"topics"`
		Sources         []string   `json:"sources"`
		DocumentIDs     []int64    `json:"document_ids"`
		Language        string     `json:"language"`
		Provider        string     `json:"provider"`
		PublishedAfter  *time.Time `json:"published_after"`
		PublishedBefore *time.Time `json:"published_before"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		h.chatReject(w, "chat", http.StatusBadRequest, "invalid_body", "invalid request body")
		return "", nil, search.SearchRequest{}, false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		h.chatReject(w, "chat", http.StatusBadRequest, "invalid_body", "invalid request body")
		return "", nil, search.SearchRequest{}, false
	}
	msg := strings.TrimSpace(body.Message)
	if msg == "" {
		h.chatReject(w, "chat", http.StatusBadRequest, "empty_message", "message is empty")
		return "", nil, search.SearchRequest{}, false
	}
	max := h.deps.MaxMessageBytes
	if max <= 0 {
		max = 2000
	}
	if len(msg) > max {
		h.chatReject(w, "chat", http.StatusBadRequest, "message_too_long", "message is too long")
		return "", nil, search.SearchRequest{}, false
	}
	var convID *uuid.UUID
	if body.ConversationID != nil {
		id, err := uuid.Parse(strings.TrimSpace(*body.ConversationID))
		if err != nil {
			h.chatReject(w, "chat", http.StatusBadRequest, "invalid_body", "invalid request body")
			return "", nil, search.SearchRequest{}, false
		}
		convID = &id
	}
	filters := search.SearchRequest{
		Kinds: body.Kinds, Topics: body.Topics, Sources: body.Sources,
		DocumentIDs: body.DocumentIDs, Language: body.Language, Provider: body.Provider,
		PublishedAfter: body.PublishedAfter, PublishedBefore: body.PublishedBefore,
	}
	check := filters
	check.Query = "."
	if _, err := search.Validate(check, max); err != nil {
		var se *search.Error
		if errors.As(err, &se) {
			h.chatReject(w, "chat", http.StatusBadRequest, string(se.Code), searchMessage(se.Code))
		} else {
			h.chatReject(w, "chat", http.StatusBadRequest, "invalid_body", "invalid request body")
		}
		return "", nil, search.SearchRequest{}, false
	}
	return msg, convID, filters, true
}

func (h *chatHandler) chatReject(w http.ResponseWriter, operation string, status int, code, message string) {
	h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", code)
	writeAPIError(w, status, code, message)
}

// persistErrorClass names the failing stage of an assistant save, so a log line
// says which write broke instead of only that something did.
func persistErrorClass(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return "cancelled"
	default:
		return "store"
	}
}

// markerPattern matches a bracketed citation marker in answer prose.
var markerPattern = regexp.MustCompile(`\[(\d{1,9})\]`)

// markerTail matches a marker that could still be completed by the next token,
// e.g. "[12" or "[". It is held back rather than shown, so a straddling marker
// cannot be emitted with the wrong number and then corrected.
var markerTail = regexp.MustCompile(`\[\d{0,9}$`)

// offsetMarkers renumbers the citation markers in a token by offset.
//
// The model writes markers for the passage slots it was given (1..n for this
// answer). The reader has been reading the conversation and expects [4] to mean
// the same passage for as long as it lasts, so every marker moves up by the
// highest number already shown. A marker that arrived split across two tokens is
// held back by offsetStreamingToken until the rest of it arrives.
func offsetMarkers(text string, offset int) string {
	if offset <= 0 {
		return text
	}
	return markerPattern.ReplaceAllStringFunc(text, func(match string) string {
		inner := match[1 : len(match)-1]
		n, err := strconv.Atoi(inner)
		if err != nil {
			return match
		}
		return fmt.Sprintf("[%d]", n+offset)
	})
}

// offsetStreamingToken is offsetMarkers for one token of a stream. It returns
// the text that is safe to show and the tail that must wait for more tokens.
func offsetStreamingToken(text string, offset int) (show, hold string) {
	if offset <= 0 {
		return text, ""
	}
	combined := text
	if loc := markerTail.FindStringIndex(combined); loc != nil {
		hold = combined[loc[0]:]
		combined = combined[:loc[0]]
	}
	return offsetMarkers(combined, offset), hold
}
