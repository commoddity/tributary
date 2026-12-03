package api_test

import (
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/commoddity/tributary/internal/api"
	"github.com/commoddity/tributary/internal/auth/authtest"
	"github.com/commoddity/tributary/internal/ingest"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
)

func TestRoutesMatchSpec(t *testing.T) {
	tests := []struct {
		name     string
		spec     string
		patterns []string
		wantErr  bool
	}{
		{
			name:     "drops a path",
			spec:     "paths:\n  /healthz:\n    get: {}\n",
			patterns: []string{"GET /healthz", "GET /readyz"},
			wantErr:  true,
		},
		{
			name:     "match",
			spec:     "paths:\n  /healthz:\n    get: {}\n  /readyz:\n    get: {}\n",
			patterns: []string{"GET /readyz", "GET /healthz"},
			wantErr:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := api.CheckRoutes([]byte(tt.spec), tt.patterns)
			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatal(err)
			}
		})
	}

	t.Run("committed spec", func(t *testing.T) {
		spec, err := os.ReadFile("../../openapi/tributary.yaml")
		if err != nil {
			t.Fatal(err)
		}
		srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
		ingest.Register(srv, ingest.Deps{Service: &ingest.FakeService{}, MaxDocuments: 1, MaxRequestBytes: 1, MaxDocumentBytes: 1})
		api.Register(srv, api.Deps{Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Keep: 12})
		api.RegisterRuntime(srv, api.RuntimeDeps{})
		api.RegisterChat(srv, api.ChatDeps{Store: &store.Store{}, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}})
		if err := api.CheckRoutes(spec, srv.Patterns()); err != nil {
			t.Fatal(err)
		}
	})
}
