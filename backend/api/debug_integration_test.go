//go:build integration

package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/server"
)

func TestDebugExportBundleFromTheRealStore(t *testing.T) {
	st, provider := openAPISearchDB(t)
	ingestAPIFiles(t, st, provider, []string{"articles/pg-21040-pigeons.json"})
	widenUsage(t, st)

	ctx := t.Context()
	owner := "dev"
	question := "what does alpha mean"
	job, err := st.CreateResearchJob(ctx, owner, question, "literature-review", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	conv, err := st.StartResearchThread(ctx, owner, question)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.LinkResearchJob(ctx, job.ID, conv); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cctx := context.Background()
		_, _ = st.ExecForTest(cctx, "DELETE FROM conversations WHERE id = $1", conv)
		_, _ = st.ExecForTest(cctx, "DELETE FROM research_jobs WHERE id = $1", job.ID)
		_, _ = st.ExecForTest(cctx, "DELETE FROM usage_reservations WHERE request_id = $1", job.RequestID)
	})

	chunkID, documentID := firstChunk(t, st, provider)
	if err := st.SaveEvidence(ctx, job.ID, store.Evidence{
		ChunkID: chunkID, DocumentID: documentID, SubQuestion: "sq1",
		Quote: "Alpha bravo delta.", Note: "the term's first use", Title: "Pigeons",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveTrace(ctx, job.ID, "planning", "", 0, "plan",
		json.RawMessage(`{"prompt":"the plan prompt","answer":"{}"}`)); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveTrace(ctx, job.ID, "harvesting", "sq1", 1, "query",
		json.RawMessage(`{"query":"alpha","returned":1}`)); err != nil {
		t.Fatal(err)
	}

	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	svc := &research.Service{Engine: &research.Engine{}, Store: st}
	chat := api.ClarifyDeps{
		Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		Prompts: prompts.Loader{}, Debug: svc, DebugEnabled: true,
	}
	server.Mount(srv, server.Deps{Chat: &chat})

	req := httptest.NewRequest(http.MethodGet, "/v1/conversations/"+conv.String()+"/debug.json", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}

	var bundle struct {
		Meta struct {
			Conversation string `json:"conversation_id"`
			Knobs        struct {
				Harvest struct {
					MaxToolCalls int `json:"MaxToolCalls"`
				} `json:"harvest"`
			} `json:"knobs"`
		} `json:"meta"`
		Conversation struct {
			ID       string `json:"id"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		} `json:"conversation"`
		Jobs []struct {
			ID       string `json:"id"`
			Question string `json:"question"`
			Evidence []struct {
				ChunkID  int64  `json:"chunk_id"`
				FullText string `json:"full_text"`
			} `json:"evidence"`
			Trace []struct {
				Kind    string          `json:"kind"`
				Payload json.RawMessage `json:"payload"`
			} `json:"trace"`
		} `json:"jobs"`
		Prompts []struct {
			File    string `json:"file"`
			Version string `json:"version"`
			Text    string `json:"text"`
		} `json:"prompts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}

	if bundle.Meta.Conversation != conv.String() || bundle.Conversation.ID != conv.String() {
		t.Fatalf("meta=%+v conversation=%+v", bundle.Meta, bundle.Conversation)
	}
	if len(bundle.Conversation.Messages) == 0 {
		t.Fatal("the bundle has no conversation turns")
	}
	if len(bundle.Jobs) != 1 || bundle.Jobs[0].Question != question {
		t.Fatalf("jobs = %+v", bundle.Jobs)
	}
	evidence := bundle.Jobs[0].Evidence
	if len(evidence) != 1 {
		t.Fatalf("evidence = %d rows", len(evidence))
	}
	if evidence[0].FullText == "" {
		t.Fatal("the evidence row did not carry the chunk body the model read")
	}
	if evidence[0].ChunkID != chunkID {
		t.Fatalf("evidence chunk = %d, want %d: the wire name changed", evidence[0].ChunkID, chunkID)
	}
	if len(bundle.Jobs[0].Trace) != 2 {
		t.Fatalf("trace = %d rows", len(bundle.Jobs[0].Trace))
	}
	if bundle.Jobs[0].Trace[1].Kind != "query" {
		t.Fatalf("trace order = %+v", bundle.Jobs[0].Trace)
	}
	if len(bundle.Prompts) == 0 || bundle.Prompts[0].Version == "" {
		t.Fatalf("prompts = %+v", bundle.Prompts)
	}
}

func TestDebugExportRefusesAnotherOwnersThread(t *testing.T) {
	st, _ := openAPISearchDB(t)
	ctx := t.Context()
	owner := "debug-owner-" + uuid.NewString()
	conv, err := st.StartResearchThread(ctx, owner, "a question")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = st.ExecForTest(context.Background(), "DELETE FROM conversations WHERE id = $1", conv)
	})

	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	chat := api.ClarifyDeps{
		Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		Prompts: prompts.Loader{}, Debug: &research.Service{Engine: &research.Engine{}, Store: st},
		DebugEnabled: true,
	}
	server.Mount(srv, server.Deps{Chat: &chat})

	req := httptest.NewRequest(http.MethodGet, "/v1/conversations/"+conv.String()+"/debug.json", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code=%d body=%s: another subject's thread was served", rec.Code, rec.Body.String())
	}
}
