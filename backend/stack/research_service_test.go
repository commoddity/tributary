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

func TestNewResearchService_capturesATraceOnlyWhenTheFlagIsOn(t *testing.T) {
	st, err := store.Open(context.Background(), "postgres://u:p@127.0.0.1:1/none?sslmode=disable")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	tests := []struct {
		name  string
		debug bool
	}{
		{name: "off", debug: false},
		{name: "on", debug: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, svcErr := NewResearchService(config.Config{SearchKeep: 12, DebugResearchExport: tt.debug},
				st, nil, &model.Chain{}, slog.DiscardHandler)
			if svcErr != nil {
				t.Fatalf("wire the service: %v", svcErr)
			}
			if tt.debug && svc.Trace == nil {
				t.Fatal("the flag is on and nothing is recorded, so a bundle would have no trace")
			}
			if !tt.debug && svc.Trace != nil {
				t.Fatal("the flag is off and a trace sink is installed, so every run pays for it")
			}
			if tt.debug && svc.Clarifier.Trace == nil {
				t.Fatal("a clarification records nothing, so a bundle cannot say what a follow-up read")
			}
			if !tt.debug && svc.Clarifier.Trace != nil {
				t.Fatal("a clarification records with the flag off, so a follow-up pays for a trace nobody reads")
			}
		})
	}
}
