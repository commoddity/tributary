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
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/research"
)

const maxResearchBody = 16_384

// ResearchRunner creates a plan, reads it back, and runs the checkpoint.
type ResearchRunner interface {
	Start(ctx context.Context, owner string, conversationID *uuid.UUID, attach bool, question, method string) (research.View, error)
	// StartFollowUp continues a finished job in its own thread, with no checkpoint.
	StartFollowUp(ctx context.Context, owner string, req research.FollowUp) (research.View, error)
	Get(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
	List(ctx context.Context, owner string, limit int) ([]research.Summary, error)
	MethodSummaries() []map[string]string
	UpdatePlan(ctx context.Context, owner string, id uuid.UUID, revision int, plan research.Plan) (research.View, error)
	Approve(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
	Cancel(ctx context.Context, owner string, id uuid.UUID) (research.View, error)
	EditPlan(ctx context.Context, owner string, id uuid.UUID, instruction, method string) (research.View, string, error)
	// SearchSources finds corpus works by title, for the checkpoint's Sources
	// control. The reader adds a work by picking it, so this returns enough to
	// disambiguate two works with the same title.
	SearchSources(ctx context.Context, query string) ([]research.SourceOption, error)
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
	OpenQuestions  []string
	Sources        []map[string]any
	Partial        bool
}

// ResearchHandlers are the research routes, bound by the router.
type ResearchHandlers struct {
	Post            http.Handler
	List            http.Handler
	Methods         http.Handler
	Sources         http.Handler
	Get             http.Handler
	PatchPlan       http.Handler
	Edit            http.Handler
	Approve         http.Handler
	Cancel          http.Handler
	Events          http.Handler
	Report          http.Handler
	ExportMarkdown  http.Handler
	ExportHTML      http.Handler
	ExportEPUB      http.Handler
	Compile         http.Handler
	CompileMarkdown http.Handler
	CompileHTML     http.Handler
	CompileEPUB     http.Handler
}

// NewResearch builds the research handlers.
func NewResearch(runner ResearchRunner, log *slog.Logger) ResearchHandlers {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &researchHandler{runner: runner, log: logx.WithComponent(log.Handler(), "api")}
	return ResearchHandlers{
		Post:            http.HandlerFunc(h.post),
		List:            http.HandlerFunc(h.list),
		Methods:         http.HandlerFunc(h.methods),
		Sources:         http.HandlerFunc(h.sources),
		Get:             http.HandlerFunc(h.get),
		PatchPlan:       http.HandlerFunc(h.patchPlan),
		Edit:            http.HandlerFunc(h.edit),
		Approve:         http.HandlerFunc(h.approve),
		Cancel:          http.HandlerFunc(h.cancel),
		Events:          http.HandlerFunc(h.events),
		Report:          http.HandlerFunc(h.report),
		ExportMarkdown:  http.HandlerFunc(h.exportMarkdown),
		ExportHTML:      http.HandlerFunc(h.exportHTML),
		ExportEPUB:      http.HandlerFunc(h.exportEPUB),
		Compile:         http.HandlerFunc(h.compileIntoThread),
		CompileMarkdown: http.HandlerFunc(h.compileMarkdown),
		CompileHTML:     http.HandlerFunc(h.compileHTML),
		CompileEPUB:     http.HandlerFunc(h.compileEPUB),
	}
}

// export loads the report and writes it in one format.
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
	rep, err := h.runner.Export(r.Context(), id.Subject, jobID)
	if err != nil {
		h.writeExportErr(w, err)
		return
	}
	h.render(w, rep, format, "report-"+jobID.String(), jobID)
}

// compile renders every report in the job's thread as one document.
//
// A thread that has been followed up twice holds three reports, and the reader who wants
// one artifact had to open three. This is the same renderer as a single report, over the
// composed model, so the markers and the source list agree across turns.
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
	rep, err := h.runner.Compile(r.Context(), id.Subject, jobID)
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
	view, err := h.runner.Report(r.Context(), id.Subject, jobID)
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
			"contradictions": view.Contradictions, "open_questions": view.OpenQuestions,
			"sources": view.Sources, "partial": view.Partial,
		})
	}
}

type researchHandler struct {
	runner ResearchRunner
	log    *slog.Logger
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
	if err := h.runner.CompileIntoThread(r.Context(), id.Subject, jobID); err != nil {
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
		Question       string `json:"question"`
		Method         string `json:"method"`
		ConversationID string `json:"conversation_id"`
		// FollowUpOf names the finished job this question continues. It is what makes
		// the job skip the checkpoint.
		FollowUpOf string `json:"follow_up_of"`
		// FocusWorks are works the reader pinned to this turn, by title.
		FocusWorks []string `json:"focus_works"`
		// FocusOnly searches only those works instead of adding them to the corpus.
		FocusOnly bool `json:"focus_only"`
		// Mode is "research" when the question came from the chat composer,
		// which asks the server to open a thread for the job.
		Mode string `json:"mode"`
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
	var convID *uuid.UUID
	if raw := strings.TrimSpace(body.ConversationID); raw != "" {
		parsed, perr := uuid.Parse(raw)
		if perr != nil {
			h.fail(w, http.StatusBadRequest, "invalid_conversation", "conversation_id is not a UUID")
			return
		}
		convID = &parsed
	}
	// A question from the chat composer asks for a thread, so its plan and
	// report have somewhere to appear. A bare API call stays headless.
	attach := body.Mode == "research" || convID != nil
	var view research.View
	if parent := strings.TrimSpace(body.FollowUpOf); parent != "" {
		parentID, perr := uuid.Parse(parent)
		if perr != nil {
			h.fail(w, http.StatusBadRequest, "invalid_follow_up", "follow_up_of is not a UUID")
			return
		}
		// The parent's thread is the continuation's thread, so the id here is the
		// parent rather than the caller's thread.
		view, err = h.runner.StartFollowUp(r.Context(), id.Subject, research.FollowUp{
			Parent: parentID, Question: body.Question, Method: body.Method,
			FocusWorks: body.FocusWorks, FocusOnly: body.FocusOnly,
		})
	} else {
		view, err = h.runner.Start(r.Context(), id.Subject, convID, attach, body.Question, body.Method)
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
	jobs, err := h.runner.List(r.Context(), id.Subject, limit)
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

// sources answers the checkpoint's Sources control: which corpus works match a
// title search, so the reader can add one to the plan.
//
// It is a separate route from /v1/search because it searches works, not
// passages: a search that returned chunks would make the reader pick a passage
// to add a book.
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
	// An empty query is a valid state — the control shows nothing until the
	// reader types — so it answers an empty list rather than an error. A search
	// box that errors on focus is a worse experience than one that waits.
	if query == "" {
		writeJSON(w, http.StatusOK, map[string]any{"sources": []research.SourceOption{}})
		return
	}
	found, err := h.runner.SearchSources(r.Context(), query)
	if err != nil {
		h.failWithLog(w, http.StatusInternalServerError, "internal", "internal error", err, "source_search_failed")
		return
	}
	if found == nil {
		found = []research.SourceOption{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sources": found})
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
		// Revision is the integer the reader was given. It replaces a guard on
		// the plan's prompt-version string, which never changed and so could not
		// detect a concurrent edit.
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
	view, err := h.runner.UpdatePlan(r.Context(), id.Subject, jobID, body.Revision, body.Plan)
	switch {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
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
		// Method switches the plan to a different method chosen from the list the
		// server offers. It is applied directly rather than described in the
		// instruction, because a reader picking compare-sources means it, and a
		// model told to "use compare-sources" sometimes answers unchanged.
		Method string `json:"method"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxResearchBody)).Decode(&body); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid_body", "request body is invalid")
		return
	}
	if strings.TrimSpace(body.Instruction) == "" && strings.TrimSpace(body.Method) == "" {
		h.fail(w, http.StatusBadRequest, "invalid_body", "say what you want changed")
		return
	}
	view, change, err := h.runner.EditPlan(r.Context(), id.Subject, jobID, body.Instruction, body.Method)
	switch {
	case errors.Is(err, research.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, store.ErrWrongState):
		h.fail(w, http.StatusConflict, "wrong_state", "only a plan awaiting review can be changed")
	case errors.Is(err, research.ErrPlanInvalid):
		h.fail(w, http.StatusBadRequest, "invalid_plan", planMessage(err))
	case err != nil && strings.Contains(err.Error(), "unknown method"):
		h.fail(w, http.StatusBadRequest, "unknown_method", "method is not loaded")
	case err != nil:
		// The reason, not just the class. A plan edit failed with a 500 that
		// logged `error_class: internal` and nothing else, which left the reader
		// with a silent no-op and no way to tell a model fault from a database
		// one. The message names the stage ("revise plan", "switch method").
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

func (h *researchHandler) approveOne(ctx context.Context, owner string, id uuid.UUID) (research.View, error) {
	return h.runner.Approve(ctx, owner, id)
}

func (h *researchHandler) cancelOne(ctx context.Context, owner string, id uuid.UUID) (research.View, error) {
	return h.runner.Cancel(ctx, owner, id)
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
	view, err := run(r.Context(), id.Subject, jobID)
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
	view, err := h.runner.Get(r.Context(), id.Subject, jobID)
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
	// The current state is sent first, so a client that connects after the
	// step started is not blind until the next progress line.
	_ = sw.WriteEvent("status", map[string]any{"job_id": view.ID.String(), "state": view.State})
	if terminalState(view.State) {
		_ = sw.WriteEvent("done", map[string]any{"job_id": view.ID.String(), "state": view.State})
		return
	}
	timeout := time.NewTimer(30 * time.Minute)
	defer timeout.Stop()
	// The hub carries step-level progress, but a state transition is published
	// by the engine to the log, not to the hub. Without this tick a client would
	// hear "harvesting" once and then silence through writing and reviewing, so
	// a long job looked stalled. Reading the job is cheap and is the same source
	// the transition committed to.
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
			got, gerr := h.runner.Get(r.Context(), id.Subject, jobID)
			if gerr != nil || got.State == state {
				continue
			}
			state = got.State
			detail := map[string]any{"job_id": got.ID.String(), "state": state}
			if got.Error != "" {
				// The same split as researchJSON: a sentence for the reader and
				// redacted detail for whoever is diagnosing.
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
		h.log.Info("research", "outcome", "plan_invalid", "job_id", view.ID.String(), "reason", planMessage(err))
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": "plan_invalid", "message": "the plan was not valid", "job": researchJSON(view),
		})
	case errors.Is(err, research.ErrNotFound):
		// A follow-up's parent that is missing or another caller's reports the same
		// 404 as a missing job.
		h.fail(w, http.StatusNotFound, "not_found", "research job not found")
	case errors.Is(err, research.ErrNotFollowable):
		h.fail(w, http.StatusConflict, "not_followable", "this job has not finished")
	case strings.Contains(err.Error(), "unknown method"):
		h.fail(w, http.StatusBadRequest, "unknown_method", "method is not loaded")
	case strings.Contains(err.Error(), "question length"):
		h.fail(w, http.StatusBadRequest, "invalid_question", "question is empty or too long")
	default:
		// Never swallow the reason. A bare `internal` here hid a failing start
		// for two debugging rounds: the client saw a 500, the log said only
		// "internal", and the job row looked healthy.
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
	return map[string]any{
		"id": view.ID, "question": view.Question, "state": view.State,
		"method": view.Method, "plan": plan,
		// `error` is the operator's detail and `error_message` is the reader's
		// sentence. Both are derived here rather than in the client so the engine's
		// wording is never the thing a reader is shown: "research: report json:
		// unexpected end of JSON input" is not a sentence, and an error string is
		// the one place a credential turns up by accident.
		"error":           failureDetail(view),
		"error_message":   failureSentence(view),
		"plan_revision":   view.PlanRevision,
		"conversation_id": conversationID(view),
	}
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
