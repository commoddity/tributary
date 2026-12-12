package websession_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/websession"
)

// A cookie is attached by the browser automatically, so a state-changing request
// must prove it came from this app. These cases pin both halves: a cross-site POST
// with a valid cookie is refused, and the ordinary same-origin request still works.
func TestBearerRefusesACrossOriginMutation(t *testing.T) {
	t.Parallel()
	now := time.Now()
	store := websession.New(websession.Settings{Now: func() time.Time { return now }})
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken: "secret-token",
		ExpiresAt:   now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	h := newHandlersWithStore(t, store, &fakeAuthServer{})

	cases := []struct {
		name    string
		method  string
		headers map[string]string
		want    int
		reached bool
	}{
		{
			name:    "same-origin post reaches the route",
			method:  http.MethodPost,
			headers: map[string]string{"Sec-Fetch-Site": "same-origin"},
			want:    http.StatusOK,
			reached: true,
		},
		{
			name:    "cross-site post is refused",
			method:  http.MethodPost,
			headers: map[string]string{"Sec-Fetch-Site": "cross-site"},
			want:    http.StatusForbidden,
		},
		{
			name:    "origin header is used when sec-fetch-site is absent",
			method:  http.MethodPatch,
			headers: map[string]string{"Origin": "https://evil.example"},
			want:    http.StatusForbidden,
		},
		{
			name:    "a mutating request with no origin at all is refused",
			method:  http.MethodDelete,
			headers: nil,
			want:    http.StatusForbidden,
		},
		{
			name:    "a read is not blocked",
			method:  http.MethodGet,
			headers: map[string]string{"Sec-Fetch-Site": "cross-site"},
			want:    http.StatusOK,
			reached: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			reached := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				reached = true
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(c.method, "/v1/research", nil)
			req.Host = "app.example.test"
			req.AddCookie(&http.Cookie{Name: websession.CookieName, Value: id})
			for k, v := range c.headers {
				req.Header.Set(k, v)
			}

			rec := httptest.NewRecorder()
			h.Bearer(next).ServeHTTP(rec, req)

			if rec.Code != c.want {
				t.Fatalf("status %d, want %d: %s", rec.Code, c.want, rec.Body.String())
			}
			if reached != c.reached {
				t.Fatalf("reached the route = %v, want %v", reached, c.reached)
			}
		})
	}
}

// A bearer client has no cookie, so the origin rule must not touch it: the CLI
// and MCP server are the callers that never came from a browser.
func TestBearerLeavesABearerOnlyRequestAlone(t *testing.T) {
	t.Parallel()
	h := newHandlersWithStore(t, websession.New(websession.Settings{}), &fakeAuthServer{})

	reached := false
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		reached = true
		if got := r.Header.Get("Authorization"); got != "Bearer from-the-cli" {
			t.Fatalf("the CLI header was rewritten to %q", got)
		}
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/documents", nil)
	req.Header.Set("Authorization", "Bearer from-the-cli")
	h.Bearer(next).ServeHTTP(httptest.NewRecorder(), req)

	if !reached {
		t.Fatal("a bearer-only POST without an Origin was blocked")
	}
}
