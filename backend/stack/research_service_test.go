package stack

import (
	"context"
	"log/slog"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

// A clarification is served by the service's Clarifier, and an unwired one answers
// every request with "this job has no report" after the route has already sent 200.
// That reached the reader as a question that vanished with no error at all.
func TestNewResearchService_wiresTheClarifier(t *testing.T) {
	st, err := store.Open(context.Background(), "postgres://u:p@127.0.0.1:1/none?sslmode=disable")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	chain := &model.Chain{}
	svc, svcErr := NewResearchService(config.Config{SearchKeep: 12}, st, nil, chain, slog.DiscardHandler)
	if svcErr != nil {
		t.Fatalf("wire the service: %v", svcErr)
	}

	if svc.Clarifier.Store == nil {
		t.Fatal("clarifier has no store, so every clarification reports no report")
	}
	if svc.Clarifier.Engine == nil {
		t.Fatal("clarifier has no engine, so no answer is ever drafted")
	}
}

func TestNewResearchService_alwaysCapturesATrace(t *testing.T) {
	st, err := store.Open(context.Background(), "postgres://u:p@127.0.0.1:1/none?sslmode=disable")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	svc, svcErr := NewResearchService(config.Config{SearchKeep: 12},
		st, nil, &model.Chain{}, slog.DiscardHandler)
	if svcErr != nil {
		t.Fatalf("wire the service: %v", svcErr)
	}
	if svc.Trace == nil {
		t.Fatal("nothing is recorded, so an admin bundle would have no trace")
	}
	if svc.Clarifier.Trace == nil {
		t.Fatal("a clarification records nothing, so a bundle cannot say what a follow-up read")
	}
}
