package ingest_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/router"
	"github.com/commoddity/tributary/backend/server"
)

func TestHandlers(t *testing.T) {
	token := "canary-token"
	fake := &ingest.FakeService{}
	srv := server.New(server.Options{Auth: authtest.DevToken(token), Handler: slog.NewJSONHandler(io.Discard, nil)})
	router.MountIngest(srv, ingest.Deps{
		Service: fake, MaxDocuments: 100, MaxRequestBytes: 64, MaxDocumentBytes: 10_000_000,
		Log: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	h := srv.Handler()

	put := func(auth string, body []byte, ct string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "http://test/v1/documents", bytes.NewReader(body))
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}

	w := put("", []byte(`{"documents":[]}`), "application/json")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("no token code=%d", w.Code)
	}
	if fake.Called != 0 {
		t.Fatal("pipeline called without auth")
	}
	w = put("wrong", []byte(`{"documents":[]}`), "application/json")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("bad token code=%d", w.Code)
	}
	big := strings.Repeat("x", 80)
	w = put(token, []byte(`{"documents":[`+big+`}]`), "application/json")
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("big body code=%d", w.Code)
	}
	w = put(token, []byte(`{"documents":[{}]}`), "text/plain")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("content type code=%d", w.Code)
	}
	w = put(token, []byte(`{"documents":[{}]}`), "application/json")
	if w.Code != http.StatusOK {
		t.Fatalf("nil pipeline code=%d body=%s", w.Code, w.Body.String())
	}
}
