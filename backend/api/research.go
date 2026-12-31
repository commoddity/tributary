package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/research"
)

const maxResearchBody = 16_384

// ResearchRunner creates a plan, reads it back, and runs the checkpoint.
type ResearchRunner interface {
	Start(ctx context.Context, owner string, conversationID *uuid.UUID, attach bool, question, method string) (research.View, error)
	// StartScoped creates a first question with the reader's scope resolved.
	StartScoped(ctx context.Context, owner string, conversationID *uuid.UUID, attach bool, question, method string, focusWorks []string, focusOnly bool, scope store.JobScope) (research.View, error)
	// ResolveJobScopeRequest turns a create's request into the ceiling the job stores.
	ResolveJobScopeRequest(ctx context.Context, req research.JobScopeRequest) (store.JobScope, error)
	// CheckScopeRequirement refuses a scope its method cannot accept.
	CheckScopeRequirement(method string, scope store.JobScope) error
	// StartFollowUp continues a finished job in its own thread, with no checkpoint.
	StartFollowUp(ctx context.Context, owner string, req research.FollowUp) (research.View, error)
	Get(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
	List(ctx context.Context, owner string, limit int) ([]research.Summary, error)
	MethodSummaries() []map[string]any
	UpdatePlan(ctx context.Context, owner string, id uuid.UUID, revision int, plan research.Plan) (research.View, error)
	SaveOpenQuestionEdits(ctx context.Context, owner string, id uuid.UUID, edit research.OpenQuestionEdit) (research.OpenQuestionEdit, error)
	Approve(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
	Cancel(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
	// Stop pauses a running job and puts its plan back under review.
	Stop(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
	// ClearCheckpoint discards preserved reading for a stopped job.
	ClearCheckpoint(ctx context.Context, owner string, id uuid.UUID) error
	EditPlan(ctx context.Context, owner string, id uuid.UUID, instruction, method string) (research.View, string, error)
	// SearchSources finds corpus works one page at a time, skipping the works the
	// reader has already chosen, so a picker can show the true total.
	SearchSources(ctx context.Context, q research.SourceQuery) (research.SourceSearch, error)
	PlanningStatus(ctx context.Context, question string, extra research.PlanningStatusContext) []string
	Subscribe(jobID string) (<-chan research.Event, func())
	Report(ctx context.Context, owner string, id uuid.UUID) (research.ReportView, error)
	Export(ctx context.Context, owner string, id uuid.UUID) (report.Report, error)
	// Compile is every report in the job's thread as one document.
	Compile(ctx context.Context, owner string, id uuid.UUID) (report.Report, error)
	// CompileIntoThread writes that document into the thread as a report turn.
	CompileIntoThread(ctx context.Context, owner string, id uuid.UUID) error
}

// ReportView is the stored report as the API returns it.
type ReportView struct {
	Summary        string
	Sections       []map[string]any
	Synthesis      []map[string]any
	Contradictions []map[string]any
	Glossary       []report.GlossaryEntry
	OpenQuestions  []string
	Sources        []map[string]any
	Partial        bool
}

// ResearchHandlers are the research routes, bound by the router.
type ResearchHandlers struct {
	Post              http.Handler
	List              http.Handler
	Methods           http.Handler
	Sources           http.Handler
	PlanningStatus    http.Handler
	Get               http.Handler
	PatchPlan         http.Handler
	SaveOpenQuestions http.Handler
	Edit              http.Handler
	Approve           http.Handler
	Cancel            http.Handler
	Stop              http.Handler
	ClearCheckpoint   http.Handler
	Events            http.Handler
	Report            http.Handler
	ExportMarkdown    http.Handler
	ExportHTML        http.Handler
	ExportEPUB        http.Handler
	Compile           http.Handler
	CompileMarkdown   http.Handler
	CompileHTML       http.Handler
	CompileEPUB       http.Handler
}

// ResearchOptions configure the research handlers.
type ResearchOptions struct {
	EvalClientID string
}

// NewResearch builds the research handlers.
func NewResearch(runner ResearchRunner, log *slog.Logger, opts ...ResearchOptions) ResearchHandlers {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &researchHandler{runner: runner, log: logx.WithComponent(log.Handler(), "api")}
	if len(opts) > 0 {
		h.evalClientID = strings.TrimSpace(opts[0].EvalClientID)
	}
	return ResearchHandlers{
		Post:              http.HandlerFunc(h.post),
		List:              http.HandlerFunc(h.list),
		Methods:           http.HandlerFunc(h.methods),
		Sources:           http.HandlerFunc(h.sources),
		PlanningStatus:    http.HandlerFunc(h.planningStatus),
		Get:               http.HandlerFunc(h.get),
		PatchPlan:         http.HandlerFunc(h.patchPlan),
		SaveOpenQuestions: http.HandlerFunc(h.saveOpenQuestions),
		Edit:              http.HandlerFunc(h.edit),
		Approve:           http.HandlerFunc(h.approve),
		Cancel:            http.HandlerFunc(h.cancel),
		Stop:              http.HandlerFunc(h.stop),
		ClearCheckpoint:   http.HandlerFunc(h.clearCheckpoint),
		Events:            http.HandlerFunc(h.events),
		Report:            http.HandlerFunc(h.report),
		ExportMarkdown:    http.HandlerFunc(h.exportMarkdown),
		ExportHTML:        http.HandlerFunc(h.exportHTML),
		ExportEPUB:        http.HandlerFunc(h.exportEPUB),
		Compile:           http.HandlerFunc(h.compileIntoThread),
		CompileMarkdown:   http.HandlerFunc(h.compileMarkdown),
		CompileHTML:       http.HandlerFunc(h.compileHTML),
		CompileEPUB:       http.HandlerFunc(h.compileEPUB),
	}
}

func (h *researchHandler) export(w http.ResponseWriter, r *http.Request, format string) {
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
	rep, err := h.runner.Export(r.Context(), h.owner(id), jobID)
	if err != nil {
		h.writeExportErr(w, err)
		return
	}
	h.render(w, rep, format, "report-"+jobID.String(), jobID)
}

// compile renders every report in the job's thread as one document.
func (h *researchHandler) compile(w http.ResponseWriter, r *http.Request, format string) {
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
	rep, err := h.runner.Compile(r.Context(), h.owner(id), jobID)
	if err != nil {
		h.writeExportErr(w, err)
		return
	}
	h.render(w, rep, format, "thread-"+jobID.String(), jobID)
}

// writeExportErr maps a report read refusal onto the response.
func (h *researchHandler) writeExportErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, store.ErrReportNotFound), errors.Is(err, research.ErrNothingToCompile):
		h.fail(w, http.StatusNotFound, "not_found", "this job has no report yet")
	default:
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

// render writes one report in one format.
func (h *researchHandler) render(w http.ResponseWriter, rep report.Report, format, name string, jobID uuid.UUID) {
	switch format {
	case "md":
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.md"`, name))
		_, _ = io.WriteString(w, rep.Markdown())
	case "html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
		_, _ = io.WriteString(w, rep.PrintHTML())
	case "epub":
		raw, berr := rep.EPUB()
		if berr != nil {
			h.fail(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/epub+zip")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.epub"`, name))
		_, _ = w.Write(raw)
	}
	h.log.Info("research_export", "outcome", "written", "job_id", jobID.String(), "format", format)
}

func (h *researchHandler) exportMarkdown(w http.ResponseWriter, r *http.Request) {
	h.export(w, r, "md")
}

func (h *researchHandler) exportHTML(w http.ResponseWriter, r *http.Request) {
	h.export(w, r, "html")
}

func (h *researchHandler) exportEPUB(w http.ResponseWriter, r *http.Request) {
	h.export(w, r, "epub")
}

func (h *researchHandler) compileMarkdown(w http.ResponseWriter, r *http.Request) {
	h.compile(w, r, "md")
}

func (h *researchHandler) compileHTML(w http.ResponseWriter, r *http.Request) {
	h.compile(w, r, "html")
}

func (h *researchHandler) compileEPUB(w http.ResponseWriter, r *http.Request) {
	h.compile(w, r, "epub")
}

func (h *researchHandler) report(w http.ResponseWriter, r *http.Request) {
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
	view, err := h.runner.Report(r.Context(), h.owner(id), jobID)
	switch {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, store.ErrReportNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "this job has no report yet")
	case err != nil:
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{
			"summary": view.Summary, "sections": view.Sections, "synthesis": view.Synthesis,
			"contradictions": view.Contradictions, "glossary": view.Glossary,
			"open_questions": view.OpenQuestions,
			"relations":      view.Relations,
			"sources":        view.Sources, "partial": view.Partial,
		})
	}
}

type researchHandler struct {
	runner       ResearchRunner
	log          *slog.Logger
	evalClientID string
}

func (h *researchHandler) isEvalClient(id auth.Identity) bool {
	return h.evalClientID != "" && (id.Subject == h.evalClientID || id.Subject == h.evalClientID+"@clients")
}

func (h *researchHandler) owner(id auth.Identity) string {
	if h.isEvalClient(id) {
		return research.EvalOwnerPrefix + id.Subject
	}
	return id.Subject
}

// compileIntoThread merges the thread's reports and writes the result into the thread,
// where it can be read and exported like any other report.
func (h *researchHandler) compileIntoThread(w http.ResponseWriter, r *http.Request) {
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
	if err := h.runner.CompileIntoThread(r.Context(), h.owner(id), jobID); err != nil {
		h.writeExportErr(w, err)
		return
	}
	h.log.Info("research_compile", "outcome", "written", "job_id", jobID.String())
	writeJSON(w, http.StatusOK, map[string]any{"job_id": jobID.String()})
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
		Question        string     `json:"question"`
		Method          string     `json:"method"`
		ConversationID  string     `json:"conversation_id"`
		FollowUpOf      string     `json:"follow_up_of"`
		FocusWorks      []string   `json:"focus_works"`
		FocusOnly       bool       `json:"focus_only"`
		Mode            string     `json:"mode"`
		Kinds           []string   `json:"kinds"`
		IncludeNews     *bool      `json:"include_journalism"`
		NewsMode        string     `json:"news_mode"`
		PublishedAfter  *time.Time `json:"published_after"`
		PublishedBefore *time.Time `json:"published_before"`
		RangeStated     *bool      `json:"range_stated"`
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
	ctx := r.Context()
	if id.Has(auth.AdminManage) || h.isEvalClient(id) {
		ctx = auth.WithLimitExempt(ctx)
	}
	if strings.TrimSpace(body.Question) == "" || utf8.RuneCountInString(body.Question) > 4000 {
		h.fail(w, http.StatusBadRequest, "invalid_question", "question is empty or too long")
		return
	}
	var convID *uuid.UUID
	if raw := strings.TrimSpace(body.ConversationID); raw != "" {
		parsed, perr := uuid.Parse(raw)
		if perr != nil {
			h.fail(w, http.StatusBadRequest, "invalid_conversation", "conversation_id is not a UUID")
			return
		}
		convID = &parsed
	}
	attach := body.Mode == "research" || convID != nil
	var view research.View
	if parent := strings.TrimSpace(body.FollowUpOf); parent != "" {
		parentID, perr := uuid.Parse(parent)
		if perr != nil {
			h.fail(w, http.StatusBadRequest, "invalid_follow_up", "follow_up_of is not a UUID")
			return
		}
		view, err = h.runner.StartFollowUp(ctx, h.owner(id), research.FollowUp{
			Parent: parentID, Question: body.Question, Method: body.Method,
			FocusWorks: body.FocusWorks, FocusOnly: body.FocusOnly,
		})
	} else {
		scope, serr := h.runner.ResolveJobScopeRequest(r.Context(), research.JobScopeRequest{
			Kinds: body.Kinds, IncludeJournalism: body.IncludeNews, NewsMode: body.NewsMode,
			PublishedAfter: body.PublishedAfter, PublishedBefore: body.PublishedBefore,
			RangeStated: body.RangeStated,
		})
		if serr != nil {
			h.writeScopeErr(w, serr)
			return
		}
		if serr := h.runner.CheckScopeRequirement(body.Method, scope); serr != nil {
			h.writeScopeErr(w, serr)
			return
		}
		view, err = h.runner.StartScoped(ctx, h.owner(id), convID, attach, body.Question, body.Method, body.FocusWorks, body.FocusOnly, scope)
	}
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
	view, err := h.runner.Get(r.Context(), h.owner(id), jobID)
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

func (h *researchHandler) list(w http.ResponseWriter, r *http.Request) {
	if h.runner == nil {
		h.fail(w, http.StatusServiceUnavailable, "not_configured", "research is not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.fail(w, http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			h.fail(w, http.StatusBadRequest, "invalid_limit", "limit is out of range")
			return
		}
		limit = n
	}
	jobs, err := h.runner.List(r.Context(), h.owner(id), limit)
	if err != nil {
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]map[string]any, len(jobs))
	for i, job := range jobs {
		out[i] = map[string]any{
			"id": job.ID, "question": job.Question, "state": job.State,
			"method": job.Method, "updated_at": job.UpdatedAt.UTC().Format(time.RFC3339),
		}
		if job.ConversationID != uuid.Nil {
			out[i]["conversation_id"] = job.ConversationID.String()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": out})
}

func (h *researchHandler) methods(w http.ResponseWriter, r *http.Request) {
	if h.runner == nil {
		h.fail(w, http.StatusServiceUnavailable, "not_configured", "research is not configured")
		return
	}
	if _, ok := auth.IdentityFromContext(r.Context()); !ok {
		h.fail(w, http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"methods": h.runner.MethodSummaries()})
}

func (h *researchHandler) sources(w http.ResponseWriter, r *http.Request) {
	if h.runner == nil {
		h.fail(w, http.StatusServiceUnavailable, "not_configured", "research is not configured")
		return
	}
	if _, ok := auth.IdentityFromContext(r.Context()); !ok {
		h.fail(w, http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeJSON(w, http.StatusOK, research.SourceSearch{
			Sources: []research.SourceOption{}, Page: 1, PerPage: research.SourcePageSize,
		})
		return
	}
	page := 1
	if raw := strings.TrimSpace(r.URL.Query().Get("page")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			h.fail(w, http.StatusBadRequest, "bad_page", "page must be a positive integer")
			return
		}
		page = parsed
	}
	found, err := h.runner.SearchSources(r.Context(), research.SourceQuery{
		Text:     query,
		Kinds:    r.URL.Query()["kind"],
		Excluded: r.URL.Query()["exclude"],
		Page:     page,
	})
	if err != nil {
		h.failWithLog(w, http.StatusInternalServerError, "internal", "internal error", err, "source_search_failed")
		return
	}
	if found.Sources == nil {
		found.Sources = []research.SourceOption{}
	}
	writeJSON(w, http.StatusOK, found)
}

func (h *researchHandler) planningStatus(w http.ResponseWriter, r *http.Request) {
	if h.runner == nil {
		h.fail(w, http.StatusServiceUnavailable, "not_configured", "research is not configured")
		return
	}
	if _, ok := auth.IdentityFromContext(r.Context()); !ok {
		h.fail(w, http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	var body struct {
		Question        string     `json:"question"`
		Method          string     `json:"method"`
		FocusWorks      []string   `json:"focus_works"`
		FocusOnly       bool       `json:"focus_only"`
		Kinds           []string   `json:"kinds"`
		IncludeNews     *bool      `json:"include_journalism"`
		NewsMode        string     `json:"news_mode"`
		PublishedAfter  *time.Time `json:"published_after"`
		PublishedBefore *time.Time `json:"published_before"`
		RangeStated     *bool      `json:"range_stated"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxResearchBody)).Decode(&body); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	extra := research.PlanningStatusContext{
		Method:     body.Method,
		FocusWorks: body.FocusWorks,
		FocusOnly:  body.FocusOnly,
	}
	if len(body.Kinds) > 0 || body.NewsMode != "" || body.IncludeNews != nil ||
		body.PublishedAfter != nil || body.PublishedBefore != nil || body.RangeStated != nil {
		scope, err := h.runner.ResolveJobScopeRequest(r.Context(), research.JobScopeRequest{
			Kinds:             body.Kinds,
			IncludeJournalism: body.IncludeNews,
			NewsMode:          body.NewsMode,
			PublishedAfter:    body.PublishedAfter,
			PublishedBefore:   body.PublishedBefore,
			RangeStated:       body.RangeStated,
		})
		if err == nil {
			extra.Scope = scope
		}
	}
	flavour := h.runner.PlanningStatus(r.Context(), body.Question, extra)
	if flavour == nil {
		flavour = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"flavour":     flavour,
		"flavour_key": "planning",
	})
}

func (h *researchHandler) saveOpenQuestions(w http.ResponseWriter, r *http.Request) {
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
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxResearchBody+1))
	if err != nil || len(raw) > maxResearchBody {
		h.fail(w, http.StatusBadRequest, "invalid_body", "request body is invalid")
		return
	}
	var body research.OpenQuestionEdit
	if err := json.Unmarshal(raw, &body); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid_body", "edited questions and dismissed questions are required")
		return
	}
	saved, err := h.runner.SaveOpenQuestionEdits(r.Context(), h.owner(id), jobID, body)
	switch {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, store.ErrReportNotFound), errors.Is(err, research.ErrNothingToCompile):
		h.fail(w, http.StatusNotFound, "not_found", "this job has no report yet")
	case err != nil:
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{
			"edited": saved.Edited, "dismissed": saved.Dismissed,
		})
	}
}

func (h *researchHandler) patchPlan(w http.ResponseWriter, r *http.Request) {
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
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxResearchBody+1))
	if err != nil || len(raw) > maxResearchBody {
		h.fail(w, http.StatusBadRequest, "invalid_body", "request body is invalid")
		return
	}
	var body struct {
		Revision int           `json:"revision"`
		Plan     research.Plan `json:"plan"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid_body", "a revision and a plan are required")
		return
	}
	if body.Revision <= 0 {
		h.fail(w, http.StatusBadRequest, "invalid_body", "a revision and a plan are required")
		return
	}
	view, err := h.runner.UpdatePlan(r.Context(), h.owner(id), jobID, body.Revision, body.Plan)
	switch {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, research.ErrRelationsUnderived):
		h.failWithLog(w, http.StatusBadGateway, "relations_underived",
			"The plan's connections could not be redrawn, so nothing was saved. Try again.", err,
			"rederive_relations_failed")
	case errors.Is(err, model.ErrSubjectKeyMissing):
		h.fail(w, http.StatusBadRequest, "key_missing", missingKeyMessage(err, "before starting research"))
	case errors.Is(err, research.ErrPlanInvalid):
		h.log.Info("research", "outcome", "plan_invalid", "job_id", jobID.String())
		writeAPIError(w, http.StatusBadRequest, "invalid_plan", planMessage(err))
	case errors.Is(err, store.ErrStalePlan):
		h.fail(w, http.StatusConflict, "stale_plan", "the plan changed since it was read")
	case errors.Is(err, store.ErrWrongState):
		h.fail(w, http.StatusConflict, "wrong_state", "the plan can only be edited while it awaits review")
	case err != nil:
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
	default:
		h.log.Info("research", "outcome", "plan_updated", "job_id", jobID.String())
		writeJSON(w, http.StatusOK, researchJSON(view))
	}
}

// edit applies a change a person described in words to a plan awaiting review.
func (h *researchHandler) edit(w http.ResponseWriter, r *http.Request) {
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
	var body struct {
		Instruction string `json:"instruction"`
		Method      string `json:"method"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxResearchBody)).Decode(&body); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid_body", "request body is invalid")
		return
	}
	if strings.TrimSpace(body.Instruction) == "" && strings.TrimSpace(body.Method) == "" {
		h.fail(w, http.StatusBadRequest, "invalid_body", "say what you want changed")
		return
	}
	view, change, err := h.runner.EditPlan(r.Context(), h.owner(id), jobID, body.Instruction, body.Method)
	switch {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, store.ErrWrongState):
		h.fail(w, http.StatusConflict, "wrong_state", "only a plan awaiting review can be changed")
	case errors.Is(err, model.ErrSubjectKeyMissing):
		h.fail(w, http.StatusBadRequest, "key_missing", missingKeyMessage(err, "before starting research"))
	case errors.Is(err, research.ErrPlanInvalid):
		h.fail(w, http.StatusBadRequest, "invalid_plan", planMessage(err))
	case err != nil && strings.Contains(err.Error(), "unknown method"):
		h.fail(w, http.StatusBadRequest, "unknown_method", "method is not loaded")
	case err != nil:
		h.failWithLog(w, http.StatusInternalServerError, "internal", "internal error", err, "plan_edit_failed")
	default:
		h.log.Info("research", "outcome", "plan_revised", "job_id", jobID.String())
		body := researchJSON(view)
		body["change"] = change
		writeJSON(w, http.StatusOK, body)
	}
}

func (h *researchHandler) approve(w http.ResponseWriter, r *http.Request) {
	h.move(w, r, "approved", h.approveOne)
}

func (h *researchHandler) cancel(w http.ResponseWriter, r *http.Request) {
	h.move(w, r, "cancelled", h.cancelOne)
}

func (h *researchHandler) stop(w http.ResponseWriter, r *http.Request) {
	h.move(w, r, "stopped", h.stopOne)
}

func (h *researchHandler) clearCheckpoint(w http.ResponseWriter, r *http.Request) {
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
	switch err := h.runner.ClearCheckpoint(r.Context(), h.owner(id), jobID); {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, store.ErrWrongState):
		h.fail(w, http.StatusConflict, "wrong_state", "only a plan awaiting review can clear its reading")
	case err != nil:
		h.failWithLog(w, http.StatusInternalServerError, "internal", "internal error", err, "checkpoint_clear_failed")
	default:
		h.log.Info("research", "outcome", "checkpoint_cleared", "job_id", jobID.String())
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *researchHandler) approveOne(ctx context.Context, owner string, id uuid.UUID) (research.View, error) {
	return h.runner.Approve(ctx, owner, id)
}

func (h *researchHandler) cancelOne(ctx context.Context, owner string, id uuid.UUID) (research.View, error) {
	return h.runner.Cancel(ctx, owner, id)
}

func (h *researchHandler) stopOne(ctx context.Context, owner string, id uuid.UUID) (research.View, error) {
	return h.runner.Stop(ctx, owner, id)
}

func (h *researchHandler) move(w http.ResponseWriter, r *http.Request, outcome string, run func(context.Context, string, uuid.UUID) (research.View, error)) {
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
	view, err := run(r.Context(), h.owner(id), jobID)
	switch {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, store.ErrWrongState):
		h.fail(w, http.StatusConflict, "wrong_state", "the job is not in a state that allows this")
	case err != nil:
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
	default:
		h.log.Info("research", "outcome", outcome, "job_id", jobID.String(), "state", view.State)
		writeJSON(w, http.StatusOK, researchJSON(view))
	}
}

func planMessage(err error) string {
	var msg string
	if _, rest, ok := strings.Cut(err.Error(), ": "); ok {
		msg = rest
	}
	if msg == "" {
		return "the plan is invalid"
	}
	return msg
}

func (h *researchHandler) events(w http.ResponseWriter, r *http.Request) {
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
	view, err := h.runner.Get(r.Context(), h.owner(id), jobID)
	if errors.Is(err, research.ErrNotFound) {
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
		return
	}
	if err != nil {
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	events, cancel := h.runner.Subscribe(jobID.String())
	defer cancel()
	if err := startSSE(w, r); err != nil {
		return
	}
	sw, err := newSSEWriter(w, defaultHeartbeat)
	if err != nil {
		return
	}
	defer sw.close()
	_ = sw.WriteEvent("status", map[string]any{"job_id": view.ID.String(), "state": view.State})
	if terminalState(view.State) {
		_ = sw.WriteEvent("done", map[string]any{"job_id": view.ID.String(), "state": view.State})
		return
	}
	timeout := time.NewTimer(30 * time.Minute)
	defer timeout.Stop()
	tick := time.NewTicker(statePollInterval)
	defer tick.Stop()
	state := view.State
	for {
		select {
		case <-r.Context().Done():
			return
		case <-timeout.C:
			_ = sw.WriteEvent("warning", map[string]any{"job_id": view.ID.String(), "message": "progress stream timed out"})
			return
		case <-tick.C:
			got, gerr := h.runner.Get(r.Context(), h.owner(id), jobID)
			if gerr != nil || got.State == state {
				continue
			}
			state = got.State
			detail := map[string]any{"job_id": got.ID.String(), "state": state}
			if got.Error != "" {
				detail["error"] = research.RedactTechnical(got.Error)
				detail["error_message"] = research.FailureSentence(got.Method, got.Error)
			}
			if err := sw.WriteEvent("status", detail); err != nil {
				return
			}
			if terminalState(state) {
				_ = sw.WriteEvent("done", detail)
				return
			}
		case ev, open := <-events:
			if !open {
				return
			}
			if err := sw.WriteEvent(ev.Name, ev.Detail); err != nil {
				return
			}
		}
	}
}

func terminalState(state string) bool {
	return state == "done" || state == "failed" || state == "cancelled"
}

func (h *researchHandler) writeScopeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, research.ErrScopeEmptyKinds):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "choose at least one kind of work to search")
	case errors.Is(err, research.ErrScopeOtherKind):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "anything filed as other is never searched, so remove it")
	case errors.Is(err, research.ErrScopeUnknownKind):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "this library does not hold that kind of work")
	case errors.Is(err, research.ErrScopeRepeatedKind):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "the same kind was chosen twice")
	case errors.Is(err, research.ErrScopeInvertedRange):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "the from date is after the to date")
	case errors.Is(err, research.ErrScopeRangeSilent):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "say whether the range was chosen, or clear the dates")
	case errors.Is(err, research.ErrScopeUnknownNewsMode):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "news mode must be all, only or exclude")
	case errors.Is(err, research.ErrScopeNoJournalism):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "this library holds no journalism documents, so news only cannot be searched")
	case errors.Is(err, research.ErrScopeOnlyJournalism):
		writeAPIError(w, http.StatusBadRequest, "invalid_scope", "the chosen kinds hold only journalism documents, so excluding news leaves nothing to search")
	default:
		h.failWithLog(w, http.StatusInternalServerError, "internal", "internal error", err, "scope_resolve_failed")
	}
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
	case errors.Is(err, model.ErrSubjectKeyMissing):
		h.fail(w, http.StatusBadRequest, "key_missing", missingKeyMessage(err, "before starting research"))
	case errors.Is(err, research.ErrPlanInvalid):
		h.log.Info("research", "outcome", "plan_invalid", "job_id", view.ID.String(), "reason", planMessage(err))
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": "plan_invalid", "message": "the plan was not valid", "job": researchJSON(view),
		})
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, research.ErrNotFollowable):
		h.fail(w, http.StatusConflict, "not_followable", "this job has not finished")
	case strings.Contains(err.Error(), "unknown method"):
		h.fail(w, http.StatusBadRequest, "unknown_method", "method is not loaded")
	case strings.Contains(err.Error(), "question length"):
		h.fail(w, http.StatusBadRequest, "invalid_question", "question is empty or too long")
	default:
		h.log.Error("research", "outcome", "failure", "operation", "start",
			"error_class", "internal", "error", err.Error())
		writeAPIError(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

func researchLimitMessage(limit string) string {
	if limit == "daily" {
		return "daily research limit reached"
	}
	return "monthly cap reached"
}

// failureSentence is the reader-facing reason a job stopped, empty when it ran.
func failureSentence(view research.View) string {
	if view.Error == "" {
		return ""
	}
	return research.FailureSentence(view.Method, view.Error)
}

// failureDetail is the redacted cause, for the disclosure under that sentence.
func failureDetail(view research.View) string {
	if view.Error == "" {
		return ""
	}
	return research.RedactTechnical(view.Error)
}

func researchJSON(view research.View) map[string]any {
	plan := view.Plan
	if len(plan) == 0 {
		plan = json.RawMessage(`{}`)
	}
	out := map[string]any{
		"id": view.ID, "question": view.Question, "state": view.State,
		"method": view.Method, "plan": plan,
		"error":           failureDetail(view),
		"error_message":   failureSentence(view),
		"plan_revision":   view.PlanRevision,
		"conversation_id": conversationID(view),
		"evidence_count":  view.Evidence,
		"review_rounds":   view.ReviewRounds,
		"checkpoint":      view.Checkpoint,
	}
	if view.Coverage != nil {
		out["coverage"] = view.Coverage
	}
	if scope := scopeJSON(view.Scope); scope != nil {
		out["scope"] = scope
	}
	return out
}

func scopeJSON(scope store.JobScope) map[string]any {
	if len(scope.Kinds) == 0 && scope.PublishedAfter == nil && scope.PublishedBefore == nil && scope.NewsMode == "" {
		return nil
	}
	out := map[string]any{
		"kinds": scope.Kinds, "include_journalism": scope.IncludeJournalism,
		"news_mode": scope.NewsMode, "range_stated": scope.RangeStated,
	}
	if scope.PublishedAfter != nil {
		out["published_after"] = scope.PublishedAfter.UTC().Format(time.RFC3339)
	}
	if scope.PublishedBefore != nil {
		out["published_before"] = scope.PublishedBefore.UTC().Format(time.RFC3339)
	}
	return out
}

// conversationID is the thread a job belongs to, empty when it has none.
func conversationID(view research.View) string {
	if view.ConversationID == uuid.Nil {
		return ""
	}
	return view.ConversationID.String()
}

func (h *researchHandler) fail(w http.ResponseWriter, status int, code, message string) {
	h.log.Info("research", "outcome", "failure", "error_class", code)
	writeAPIError(w, status, code, message)
}

// failWithLog is `fail` for a fault the reader cannot act on, so the operator
// can. The class alone is not diagnosable: `error_class: internal` says a 500
// happened and nothing about why.
func (h *researchHandler) failWithLog(
	w http.ResponseWriter, status int, code, message string, err error, operation string,
) {
	h.log.Error("research", "outcome", "failure", "error_class", code,
		"operation", operation, "error", err.Error())
	writeAPIError(w, status, code, message)
}
