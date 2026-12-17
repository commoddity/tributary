package stack

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

func TestNewResearchServiceRefusesABadMethodDirectory(t *testing.T) {
	st, err := store.Open(context.Background(), "postgres://u:p@127.0.0.1:1/none?sslmode=disable")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	missing := t.TempDir() + "/absent"
	svc, svcErr := NewResearchService(config.Config{SearchKeep: 12, ResearchMethodDirs: []string{missing}},
		st, nil, &model.Chain{}, slog.DiscardHandler)
	if svcErr == nil {
		t.Fatal("a missing method directory was accepted, so the three built-in names ran silently")
	}
	if svc != nil {
		t.Fatal("a refused configuration still returned a service")
	}
	if !strings.Contains(svcErr.Error(), missing) {
		t.Fatalf("the error does not name the path: %v", svcErr)
	}
}

func TestNewResearchServiceListsSimpleRetrieval(t *testing.T) {
	st, err := store.Open(context.Background(), "postgres://u:p@127.0.0.1:1/none?sslmode=disable")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	svc, svcErr := NewResearchService(config.Config{SearchKeep: 12}, st, nil, &model.Chain{}, slog.DiscardHandler)
	if svcErr != nil {
		t.Fatalf("wire the service: %v", svcErr)
	}
	if !slices.Contains(svc.MethodNames, "simple-retrieval") {
		t.Fatalf("method names = %v, want simple-retrieval", svc.MethodNames)
	}
}
