package model

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAGenkitCallEndsWhenItsContextEnds(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() { close(release); srv.Close() })

	backend := NewGenkitBackend(context.Background(), "test", srv.URL, "key")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := backend.Generate(ctx, "test-model", GenerateRequest{
			Messages: []Message{{Role: "user", Content: "q"}}, AllowShort: true,
		})
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a cancelled context must not look like a successful call")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the Genkit call ignored its context deadline and hung")
	}
}
