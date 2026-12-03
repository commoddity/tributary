package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
)

// Service is the ingest API backend.
type Service interface {
	Upsert(ctx context.Context, raws []json.RawMessage) (UpsertResult, error)
	Delete(ctx context.Context, refs []DeleteRef) (DeleteResponse, error)
	Reconcile(ctx context.Context, provider string, externalIDs []string, allowEmpty bool) (ReconcileResponse, error)
	Run(ctx context.Context, id int64) (store.IngestRun, error)
}

// Deps wires ingest HTTP handlers.
type Deps struct {
	Service          Service
	MaxDocuments     int
	MaxRequestBytes  int
	MaxDocumentBytes int
	Log              *slog.Logger
}

// Register mounts ingest routes on srv.
func Register(srv *server.Server, d Deps) {
	if d.Log == nil {
		d.Log = slog.Default()
	}
	h := &handler{deps: d}
	srv.Handle("PUT /v1/documents", auth.IngestWrite, http.HandlerFunc(h.putDocuments))
	srv.Handle("DELETE /v1/documents", auth.IngestWrite, http.HandlerFunc(h.deleteDocuments))
	srv.Handle("POST /v1/providers/{provider}/reconcile", auth.IngestWrite, http.HandlerFunc(h.reconcile))
	srv.Handle("GET /v1/ingest/runs/{id}", auth.IngestWrite, http.HandlerFunc(h.getRun))
}

type handler struct{ deps Deps }

func (h *handler) putDocuments(w http.ResponseWriter, r *http.Request) {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		writeAPIError(w, http.StatusBadRequest, "invalid_body", "body must be application/json")
		return
	}
	body := http.MaxBytesReader(w, r.Body, int64(h.deps.MaxRequestBytes))
	raw, err := io.ReadAll(body)
	if err != nil {
		writeAPIError(w, http.StatusRequestEntityTooLarge, "too_large", "request body too large")
		return
	}
	var wrap struct {
		Documents []json.RawMessage `json:"documents"`
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&wrap); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body")
		return
	}
	if len(wrap.Documents) > h.deps.MaxDocuments {
		writeAPIError(w, http.StatusRequestEntityTooLarge, "too_large", "too many documents in batch")
		return
	}
	ctx := WithRequestID(r.Context(), r.Header.Get("X-Request-Id"))
	res, err := h.deps.Service.Upsert(ctx, wrap.Documents)
	if err != nil {
		h.mapPipelineError(w, err)
		return
	}
	h.logBatch(res)
	writeAPIJSON(w, http.StatusOK, res)
}

func (h *handler) deleteDocuments(w http.ResponseWriter, r *http.Request) {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		writeAPIError(w, http.StatusBadRequest, "invalid_body", "body must be application/json")
		return
	}
	body := http.MaxBytesReader(w, r.Body, int64(h.deps.MaxRequestBytes))
	raw, err := io.ReadAll(body)
	if err != nil {
		writeAPIError(w, http.StatusRequestEntityTooLarge, "too_large", "request body too large")
		return
	}
	var wrap struct {
		Documents []DeleteRef `json:"documents"`
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&wrap); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body")
		return
	}
	if len(wrap.Documents) > h.deps.MaxDocuments {
		writeAPIError(w, http.StatusRequestEntityTooLarge, "too_large", "too many documents in batch")
		return
	}
	res, err := h.deps.Service.Delete(r.Context(), wrap.Documents)
	if err != nil {
		h.mapPipelineError(w, err)
		return
	}
	writeAPIJSON(w, http.StatusOK, res)
}

func (h *handler) reconcile(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		writeAPIError(w, http.StatusBadRequest, "invalid_body", "body must be application/json")
		return
	}
	body := http.MaxBytesReader(w, r.Body, int64(h.deps.MaxRequestBytes))
	raw, err := io.ReadAll(body)
	if err != nil {
		writeAPIError(w, http.StatusRequestEntityTooLarge, "too_large", "request body too large")
		return
	}
	var wrap struct {
		ExternalIDs []string `json:"external_ids"`
		AllowEmpty  bool     `json:"allow_empty"`
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&wrap); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body")
		return
	}
	if len(wrap.ExternalIDs) == 0 && !wrap.AllowEmpty {
		writeAPIError(w, http.StatusBadRequest, "invalid_body",
			"reconcile with an empty id list deletes every document for the provider; set allow_empty true to confirm")
		return
	}
	res, err := h.deps.Service.Reconcile(r.Context(), provider, wrap.ExternalIDs, wrap.AllowEmpty)
	if err != nil {
		if errors.Is(err, ErrEmptyReconcile) {
			writeAPIError(w, http.StatusBadRequest, "invalid_body",
				"reconcile with an empty id list deletes every document for the provider; set allow_empty true to confirm")
			return
		}
		h.mapPipelineError(w, err)
		return
	}
	writeAPIJSON(w, http.StatusOK, res)
}

func (h *handler) getRun(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_body", "invalid run id")
		return
	}
	run, err := h.deps.Service.Run(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isNoRows(err) {
			writeAPIError(w, http.StatusNotFound, "not_found", "ingest run not found")
			return
		}
		h.mapPipelineError(w, err)
		return
	}
	writeAPIJSON(w, http.StatusOK, run)
}

func (h *handler) mapPipelineError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotConfigured):
		writeAPIError(w, http.StatusServiceUnavailable, "not_configured", "ingest is not configured")
	case errors.Is(err, ErrUnavailable):
		writeAPIError(w, http.StatusServiceUnavailable, "unavailable", "database unavailable")
	case errors.As(err, new(*ErrSetMismatch)):
		writeAPIError(w, http.StatusConflict, "embedding_set_mismatch", "configured embedding model does not match the active set")
	default:
		writeAPIError(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

func (h *handler) logBatch(res UpsertResult) {
	if h.deps.Log == nil {
		return
	}
	created, updated, unchanged, rejected := 0, 0, 0, 0
	for _, d := range res.Documents {
		switch d.Status {
		case "created":
			created++
		case "updated":
			updated++
		case "unchanged":
			unchanged++
		case "rejected":
			rejected++
		}
	}
	h.deps.Log.Info("ingest batch", "component", "ingest", "event", "ingest_batch",
		"run_id", res.RunID, "created", created, "updated", updated, "unchanged", unchanged, "rejected", rejected)
}

func writeAPIJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeAPIJSON(w, status, map[string]string{"error": code, "message": message})
}

// FakeService counts calls for handler tests.
type FakeService struct {
	UpsertFn    func(context.Context, []json.RawMessage) (UpsertResult, error)
	DeleteFn    func(context.Context, []DeleteRef) (DeleteResponse, error)
	ReconcileFn func(context.Context, string, []string, bool) (ReconcileResponse, error)
	RunFn       func(context.Context, int64) (store.IngestRun, error)
	Called      int
}

func (f *FakeService) Upsert(ctx context.Context, raws []json.RawMessage) (UpsertResult, error) {
	f.Called++
	if f.UpsertFn != nil {
		return f.UpsertFn(ctx, raws)
	}
	return UpsertResult{}, nil
}

func (f *FakeService) Delete(ctx context.Context, refs []DeleteRef) (DeleteResponse, error) {
	f.Called++
	if f.DeleteFn != nil {
		return f.DeleteFn(ctx, refs)
	}
	return DeleteResponse{}, nil
}

func (f *FakeService) Reconcile(ctx context.Context, p string, ids []string, allow bool) (ReconcileResponse, error) {
	f.Called++
	if f.ReconcileFn != nil {
		return f.ReconcileFn(ctx, p, ids, allow)
	}
	return ReconcileResponse{}, nil
}

func (f *FakeService) Run(ctx context.Context, id int64) (store.IngestRun, error) {
	f.Called++
	if f.RunFn != nil {
		return f.RunFn(ctx, id)
	}
	return store.IngestRun{ID: id}, nil
}

var _ Service = (*FakeService)(nil)
