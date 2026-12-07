//go:build integration

package mcp_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/mcp"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/router"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
)

const queryInstruction = "Given a research question, retrieve passages that answer it"

func TestMCPSample(t *testing.T) {
	st, provider := openMCPDB(t)
	ingestMCPFiles(t, st, provider, []string{
		"articles/pg-21040-pigeons.json",
		"books/pg-6737.json",
	})
	ts := httptest.NewServer(mcpHandler(t, st))
	t.Cleanup(ts.Close)
	cs := mcpClient(t, ts.URL)
	res, err := cs.CallTool(t.Context(), &sdkmcp.CallToolParams{
		// Scope to this test's own provider. The local DB is shared, so an
		// unfiltered search ranks whatever else is in it — a real corpus on a
		// developer machine outranks the two sample documents and the test
		// fails for a reason that has nothing to do with the MCP server.
		Name: "search", Arguments: map[string]any{"query": "Triburcio", "provider": provider},
	})
	if err != nil {
		t.Fatal(err)
	}
	var body searchWire
	decodeIntegration(t, res, &body)
	if res.IsError || len(body.Results) == 0 || body.Results[0].Title != "The Pigeons" || !strings.Contains(body.Results[0].URL, "#:~:text=") {
		t.Fatalf("search %#v err=%v", body, res.IsError)
	}
	bookID, err := st.FindDocument(t.Context(), provider, "pg-6737")
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(bookID, 10)
	res, err = cs.CallTool(t.Context(), &sdkmcp.CallToolParams{
		Name: "fetch", Arguments: map[string]any{"id": id, "max_chars": 500},
	})
	if err != nil {
		t.Fatal(err)
	}
	var page fetchWire
	decodeIntegration(t, res, &page)
	if res.IsError || page.Text == "" || page.NextOffset == nil || *page.NextOffset != 500 {
		t.Fatalf("fetch page1 %#v err=%v", page, res.IsError)
	}
	first := page.Text
	res, err = cs.CallTool(t.Context(), &sdkmcp.CallToolParams{
		Name: "fetch", Arguments: map[string]any{"id": id, "max_chars": 500, "offset": 500},
	})
	if err != nil {
		t.Fatal(err)
	}
	decodeIntegration(t, res, &page)
	if res.IsError || page.Text == "" || page.Text == first {
		t.Fatalf("fetch page2 %#v err=%v", page, res.IsError)
	}
	res, err = cs.CallTool(t.Context(), &sdkmcp.CallToolParams{Name: "list_facets", Arguments: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{"fiction", "book", "article", "1912-01", "1921-01"} {
		if !strings.Contains(text, needle) {
			t.Fatalf("facets missing %s: %s", needle, text)
		}
	}
}

func mcpHandler(t *testing.T, st *store.Store) http.Handler {
	t.Helper()
	srv := server.New(server.Options{
		Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	router.MountMCP(srv, mcp.Options{
		Retriever: search.New(st, embed.NewFake(queryInstruction), nil, search.Settings{
			BM25Limit: 100, VectorLimit: 100, RRFK: 60, Keep: 12,
			MaxPerDocument: 3, MaxPerSource: 4, MaxQueryBytes: 2000,
		}),
		Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		Keep:   12, Name: "tributary", Instructions: instructions,
		Log: slog.New(slog.DiscardHandler),
	})
	return srv.Handler()
}

func mcpClient(t *testing.T, base string) *sdkmcp.ClientSession {
	t.Helper()
	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test", Version: "v0.0.0"}, nil)
	cs, err := client.Connect(t.Context(), &sdkmcp.StreamableClientTransport{
		Endpoint:   base + "/mcp",
		HTTPClient: &http.Client{Transport: integrationBearer{token: "dev-token"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

type integrationBearer struct {
	token string
}

func (b integrationBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

func decodeIntegration(t *testing.T, res *sdkmcp.CallToolResult, dst any) {
	t.Helper()
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		t.Fatal(err)
	}
}

func openMCPDB(t *testing.T) (*store.Store, string) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable"
	}
	st, err := store.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	provider := "it" + hex.EncodeToString(buf)
	var previous int64
	active, err := st.ActiveEmbeddingSet(t.Context())
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	if err == nil {
		previous = active.ID
	}
	t.Cleanup(func() {
		cctx := context.Background()
		if err := st.WithinTx(cctx, func(q db.Querier) error {
			if err := q.DeleteDocumentsByProvider(cctx, provider); err != nil {
				return err
			}
			if err := q.DeleteSourcesByProvider(cctx, provider); err != nil {
				return err
			}
			return q.DeleteProviderBySlug(cctx, provider)
		}); err != nil {
			t.Errorf("discard provider %s: %v", provider, err)
		}
		if previous != 0 {
			if err := st.ActivateEmbeddingSet(cctx, previous); err != nil {
				t.Errorf("restore active embedding set: %v", err)
			}
		}
	})
	return st, provider
}

func ingestMCPFiles(t *testing.T, st *store.Store, provider string, files []string) {
	t.Helper()
	active, err := st.ActiveEmbeddingSet(t.Context())
	model, label := "search-sample", "search-sample"
	if err == nil {
		model, label = active.ModelID, active.EndpointLabel
	} else if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	raws := make([]json.RawMessage, len(files))
	for i, rel := range files {
		raws[i], _ = loadMCPSample(t, rel, provider)
	}
	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake(queryInstruction), MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	res, err := p.Upsert(t.Context(), raws)
	if err != nil {
		t.Fatal(err)
	}
	for i, doc := range res.Documents {
		if doc.Status != "created" || doc.EmbeddingState != "embedded" {
			t.Fatalf("%s: %+v", files[i], doc)
		}
	}
}

func loadMCPSample(t *testing.T, rel, provider string) (json.RawMessage, contract.Document) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "samples", rel))
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	body["provider"] = provider
	rewritten, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	doc, verr := contract.Validate(rewritten, 10_000_000)
	if verr != nil {
		t.Fatalf("%s: %v", rel, verr)
	}
	return rewritten, contract.Normalize(doc)
}
