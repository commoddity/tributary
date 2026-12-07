package evals_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/evals"
)

// TestExternalSearch_mapsItems checks the mapping the retrieval metrics depend on:
// the endpoint's order is the rank, and each item becomes a provider/external-id
// pair.
func TestExternalSearch_mapsItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		var req evals.ExternalSearchRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Query == "" {
			t.Errorf("request body = %v, err = %v", req, err)
		}
		_, _ = w.Write([]byte(`{"items":[
			{"provider":"sample","external_id":"pg-7166","score":0.9},
			{"provider":"sample","external_id":"pg-6737","score":0.4}
		]}`))
	}))
	defer srv.Close()

	adapter := evals.NewExternalSearch(evals.ExternalSearchSettings{
		URL: srv.URL, Timeout: 5 * time.Second,
	})
	items, err := adapter.Search(t.Context(), "what does the novel argue?")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	if items[0].ExternalID != "pg-7166" || items[1].ExternalID != "pg-6737" {
		t.Fatalf("items lost their order: %+v", items)
	}
}

// TestExternalSearch_errors checks that a failing adapter is reported as that
// question's failure rather than silently scoring zero, which would read as the
// operator's search finding nothing.
func TestExternalSearch_errors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{
			name: "non-2xx",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadGateway)
			},
			want: "502",
		},
		{
			name: "malformed body",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"items": "not a list"}`))
			},
			want: "parse",
		},
		{
			name: "item with no id",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"items":[{"provider":"sample"}]}`))
			},
			want: "external_id",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()
			adapter := evals.NewExternalSearch(evals.ExternalSearchSettings{
				URL: srv.URL, Timeout: 5 * time.Second,
			})
			_, err := adapter.Search(t.Context(), "q")
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want it to mention %q", err, tt.want)
			}
		})
	}
}

// TestExternalSearch_timeout checks the bound: a hung endpoint must fail the
// question rather than hang the run.
func TestExternalSearch_timeout(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		<-block
	}))
	defer func() {
		close(block)
		srv.Close()
	}()
	adapter := evals.NewExternalSearch(evals.ExternalSearchSettings{
		URL: srv.URL, Timeout: 50 * time.Millisecond,
	})
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if _, err := adapter.Search(ctx, "q"); err == nil {
		t.Fatal("expected a timeout")
	}
}

// TestExternalSearch_neverRecordsItsAddress is the private-material rule: the
// endpoint likely identifies the operator's own search, so neither the URL nor an
// API key may reach a report or a log line.
func TestExternalSearch_neverRecordsItsAddress(t *testing.T) {
	const secret = "https://search.example.test/private?key=sk-super-secret"
	adapter := evals.NewExternalSearch(evals.ExternalSearchSettings{
		URL: secret, Timeout: time.Second, APIKey: "sk-super-secret",
	})
	// A client that cannot dial is enough: the assertion is about what the adapter
	// is willing to say, not about a successful call.
	if _, err := adapter.Search(t.Context(), "q"); err == nil {
		t.Fatal("expected a dial failure")
	}
	// Describe is what a report or a log would print.
	desc := adapter.Describe()
	if strings.Contains(desc, "sk-super-secret") || strings.Contains(desc, "private") {
		t.Fatalf("Describe leaked the endpoint: %q", desc)
	}
}
