package websession_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/websession"
)

func TestStoreRefreshesBeforeExpiryAndReusesTheNewToken(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	clock := &fakeClock{at: now}
	ref := &fakeRefresher{}
	store := websession.New(websession.Settings{
		Refresher: ref,
		Now:       clock.Now,
		Skew:      30 * time.Second,
	})

	id, err := store.Create("user-1", websession.Tokens{
		AccessToken:  "old",
		RefreshToken: "refresh-1",
		ExpiresAt:    now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	token, err := store.AccessToken(t.Context(), id)
	if err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	if token != "old" || ref.calls.Load() != 0 {
		t.Fatalf("got %q after %d refreshes, want the original with none", token, ref.calls.Load())
	}

	clock.at = now.Add(45 * time.Second)
	token, err = store.AccessToken(t.Context(), id)
	if err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	if token != "new-1" || ref.calls.Load() != 1 {
		t.Fatalf("got %q after %d refreshes, want new-1 after 1", token, ref.calls.Load())
	}

	token, err = store.AccessToken(t.Context(), id)
	if err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	if token != "new-1" || ref.calls.Load() != 1 {
		t.Fatalf("got %q after %d refreshes, want the cached new-1", token, ref.calls.Load())
	}
}

func TestStoreDropsTheSessionWhenTheRefreshIsRefused(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	ref := &fakeRefresher{err: errors.New("invalid_grant")}
	store := websession.New(websession.Settings{Refresher: ref, Now: func() time.Time { return now }})

	id, err := store.Create("user-1", websession.Tokens{
		AccessToken:  "old",
		RefreshToken: "spent",
		ExpiresAt:    now.Add(-time.Minute),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := store.AccessToken(t.Context(), id); !errors.Is(err, websession.ErrNoSession) {
		t.Fatalf("got %v, want ErrNoSession", err)
	}
	if _, err := store.Get(id); !errors.Is(err, websession.ErrNoSession) {
		t.Fatalf("session survived a refused refresh: %v", err)
	}
}

func TestStoreExpiresOnItsOwnTTL(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	clock := &fakeClock{at: now}
	store := websession.New(websession.Settings{Now: clock.Now, TTL: time.Hour})

	id, err := store.Create("user-1", websession.Tokens{AccessToken: "a", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	clock.at = now.Add(61 * time.Minute)
	if _, err := store.Get(id); !errors.Is(err, websession.ErrNoSession) {
		t.Fatalf("a session past its TTL survived: %v", err)
	}
}

func TestLoginRedirectsWithPKCEAndRefusesAnOpenRedirect(t *testing.T) {
	t.Parallel()
	srv := &fakeAuthServer{}
	h := newHandlers(t, srv)

	rec := httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodGet, "/v1/auth/login?return_to=%2Fresearch%2Fabc", nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status %d, want 302", rec.Code)
	}
	loc := rec.Header().Get("Location")
	for _, want := range []string{"code_challenge_method=S256", "code_challenge=", "state=", "nonce=", "client_id=tributary-web"} {
		if !strings.Contains(loc, want) {
			t.Fatalf("authorize URL is missing %s: %s", want, loc)
		}
	}
	if strings.Contains(loc, "secret") {
		t.Fatalf("authorize URL leaks the secret: %s", loc)
	}

	rec = httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodGet, "/v1/auth/login?return_to=https%3A%2F%2Fevil.example%2Fsteal", nil))
	for _, c := range rec.Result().Cookies() {
		if c.Name == "auth_return" {
			t.Fatalf("an absolute return_to was stored: %q", c.Value)
		}
	}
}

func TestLoginAsksForTheEmailScope(t *testing.T) {
	t.Parallel()
	h := newHandlers(t, &fakeAuthServer{})
	login := httptest.NewRecorder()
	h.Login(login, httptest.NewRequest(http.MethodGet, "/v1/auth/login", nil))
	scope := queryParam(t, login.Header().Get("Location"), "scope")
	if !strings.Contains(scope, "email") {
		t.Fatalf("scope %q does not ask for email", scope)
	}
}

func TestSessionReportsTheEmailFromTheIDToken(t *testing.T) {
	t.Parallel()
	store := websession.New(websession.Settings{})
	id, err := store.Create("auth0|reader", websession.Tokens{
		AccessToken: "access",
		IDToken:     fakeJWT(map[string]string{"email": "reader@example.test"}),
		ExpiresAt:   time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	h := newHandlersWithStore(t, store, &fakeAuthServer{})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: websession.CookieName, Value: id})
	h.Session(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Email      string `json:"email"`
		SignedInAt string `json:"signed_in_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Email != "reader@example.test" {
		t.Fatalf("email %q, want reader@example.test", body.Email)
	}
	if body.SignedInAt == "" {
		t.Fatal("signed_in_at is empty, so the account panel cannot show when the reader signed in")
	}
}

func TestARefreshKeepsTheIDTokenSoTheEmailSurvives(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	clock := &fakeClock{at: now}
	store := websession.New(websession.Settings{
		Refresher: &fakeRefresher{},
		Now:       clock.Now,
		Skew:      30 * time.Second,
	})
	idToken := fakeJWT(map[string]string{"email": "reader@example.test"})
	id, err := store.Create("auth0|reader", websession.Tokens{
		AccessToken:  "old",
		RefreshToken: "refresh-1",
		IDToken:      idToken,
		ExpiresAt:    now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := store.AccessToken(t.Context(), id); err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	sess, err := store.Get(id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if sess.Tokens.IDToken != idToken {
		t.Fatal("the refresh erased the ID token, so the email would disappear from the panel")
	}
}

func TestStoreKeepsTheIDTokenWhenRefreshOmitsIt(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	store := websession.New(websession.Settings{
		Refresher: &fakeRefresher{},
		Now:       func() time.Time { return now },
	})
	idToken := fakeJWT(map[string]string{"email": "reader@example.test"})
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken:  "old",
		RefreshToken: "refresh-1",
		IDToken:      idToken,
		ExpiresAt:    now.Add(-time.Minute),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := store.AccessToken(t.Context(), id); err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	sess, err := store.Get(id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if sess.Tokens.IDToken != idToken {
		t.Fatal("refresh dropped the ID token that carries the email")
	}
}

func TestCallbackSetsAnHttpOnlyLaxSessionAndLandsOnTheReturnPath(t *testing.T) {
	t.Parallel()
	srv := &fakeAuthServer{}
	h := newHandlers(t, srv)

	login := httptest.NewRecorder()
	h.Login(login, httptest.NewRequest(http.MethodGet, "/v1/auth/login?return_to=%2Fresearch%2Fabc", nil))
	loc := login.Header().Get("Location")
	state := queryParam(t, loc, "state")
	srv.nonce.Store(queryParam(t, loc, "nonce"))

	cb := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/callback?code=abc&state="+state, nil)
	for _, c := range login.Result().Cookies() {
		req.AddCookie(c)
	}
	h.Callback(cb, req)

	if cb.Code != http.StatusFound {
		t.Fatalf("status %d, want 302: %s", cb.Code, cb.Body.String())
	}
	if landed := cb.Header().Get("Location"); landed != "/research/abc" {
		t.Fatalf("landed on %q, want the return path", landed)
	}

	var session *http.Cookie
	for _, c := range cb.Result().Cookies() {
		if c.Name == websession.CookieName {
			session = c
		}
	}
	if session == nil || session.Value == "" {
		t.Fatal("callback set no session cookie")
	}
	if !session.HttpOnly {
		t.Error("the session cookie is readable by script; it must be HttpOnly")
	}
	if session.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", session.SameSite)
	}

	if _, err := h.Store.Get(session.Value); err != nil {
		t.Fatalf("the cookie names no session: %v", err)
	}
	if got := srv.secretSent.Load(); got == "" {
		t.Fatal("the token request carried no client_secret")
	}
}

func TestCallbackRejectsAMismatchedState(t *testing.T) {
	t.Parallel()
	h := newHandlers(t, &fakeAuthServer{})

	login := httptest.NewRecorder()
	h.Login(login, httptest.NewRequest(http.MethodGet, "/v1/auth/login", nil))

	cb := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/callback?code=abc&state=forged", nil)
	for _, c := range login.Result().Cookies() {
		req.AddCookie(c)
	}
	h.Callback(cb, req)

	if loc := cb.Header().Get("Location"); !strings.Contains(loc, "auth_error=") {
		t.Fatalf("a forged state landed on %q, want a refusal", loc)
	}
	for _, c := range cb.Result().Cookies() {
		if c.Name == websession.CookieName && c.Value != "" {
			t.Fatal("a refused callback still set a session cookie")
		}
	}
}

func TestCallbackRejectsAReplayedNonce(t *testing.T) {
	t.Parallel()
	srv := &fakeAuthServer{}
	srv.nonce.Store("some-other-nonce")
	h := newHandlers(t, srv)

	login := httptest.NewRecorder()
	h.Login(login, httptest.NewRequest(http.MethodGet, "/v1/auth/login", nil))
	state := queryParam(t, login.Header().Get("Location"), "state")

	cb := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/callback?code=abc&state="+state, nil)
	for _, c := range login.Result().Cookies() {
		req.AddCookie(c)
	}
	h.Callback(cb, req)

	if loc := cb.Header().Get("Location"); !strings.Contains(loc, "auth_error=") {
		t.Fatalf("a mismatched nonce landed on %q, want a refusal", loc)
	}
}

func TestBearerBridgesTheCookieToAHeaderAndClearsADeadOne(t *testing.T) {
	t.Parallel()
	now := time.Now()
	store := websession.New(websession.Settings{Now: func() time.Time { return now }})
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken: "token-from-the-cookie",
		ExpiresAt:   now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	h := newHandlersWithStore(t, store, &fakeAuthServer{})

	var seen string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("Authorization")
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/whoami", nil)
	req.AddCookie(&http.Cookie{Name: websession.CookieName, Value: id})
	h.Bearer(next).ServeHTTP(httptest.NewRecorder(), req)
	if seen != "Bearer token-from-the-cookie" {
		t.Fatalf("upstream saw %q", seen)
	}

	rec := httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/whoami", nil)
	req.AddCookie(&http.Cookie{Name: websession.CookieName, Value: "stale"})
	h.Bearer(next).ServeHTTP(rec, req)
	if seen != "" {
		t.Fatalf("a dead session reached upstream with %q", seen)
	}
	var cleared bool
	for _, c := range rec.Result().Cookies() {
		if c.Name == websession.CookieName && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Error("a dead session cookie was not cleared")
	}
}

func TestLogoutClearsTheSession(t *testing.T) {
	t.Parallel()
	store := websession.New(websession.Settings{})
	id, err := store.Create("user-1", websession.Tokens{AccessToken: "a", ExpiresAt: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	h := newHandlersWithStore(t, store, &fakeAuthServer{})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: websession.CookieName, Value: id})
	h.Logout(rec, req)

	if _, err := store.Get(id); !errors.Is(err, websession.ErrNoSession) {
		t.Fatal("signing out left the session on the server")
	}
	if rec.Code != http.StatusFound {
		t.Fatalf("status %d, want 302", rec.Code)
	}
}

// --- helpers ---

// fakeAuthServer serves discovery and the token endpoint. It records the secret
// so a test can prove the exchange was authenticated.
type fakeAuthServer struct {
	nonce      atomic.Value
	secretSent atomic.Value
}

func (f *fakeAuthServer) client(t *testing.T) *websession.Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 base + "/",
			"authorization_endpoint": base + "/authorize",
			"token_endpoint":         base + "/oauth/token",
			"end_session_endpoint":   base + "/oidc/logout",
		})
	})
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.secretSent.Store(r.PostForm.Get("client_secret"))
		nonce, _ := f.nonce.Load().(string)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  fakeJWT(map[string]string{"sub": "user-1"}),
			"refresh_token": "refresh-1",
			"id_token":      fakeJWT(map[string]string{"nonce": nonce}),
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	client, err := websession.NewClient(websession.ClientConfig{
		Issuer:       srv.URL + "/",
		ClientID:     "tributary-web",
		ClientSecret: "local-secret",
		Audience:     "https://api.example.test",
		RedirectURI:  "http://127.0.0.1:5173/v1/auth/callback",
		Scope:        "openid profile email offline_access",
	}, srv.Client(), nil)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

type testHandlers struct {
	*websession.Handlers
	Store *websession.Store
}

func newHandlers(t *testing.T, srv *fakeAuthServer) testHandlers {
	t.Helper()
	return newHandlersWithStore(t, websession.New(websession.Settings{}), srv)
}

func newHandlersWithStore(t *testing.T, store *websession.Store, srv *fakeAuthServer) testHandlers {
	t.Helper()
	h, err := websession.NewHandlers(websession.HandlerConfig{Client: srv.client(t), Store: store})
	if err != nil {
		t.Fatalf("NewHandlers: %v", err)
	}
	return testHandlers{Handlers: h, Store: store}
}

type fakeClock struct{ at time.Time }

func (c *fakeClock) Now() time.Time { return c.at }

type fakeRefresher struct {
	calls atomic.Int32
	err   error
}

func (f *fakeRefresher) Refresh(context.Context, string) (websession.Tokens, error) {
	n := f.calls.Add(1)
	if f.err != nil {
		return websession.Tokens{}, f.err
	}
	return websession.Tokens{
		AccessToken:  "new-" + itoa(n),
		RefreshToken: "refresh-" + itoa(n+1),
		ExpiresAt:    time.Now().Add(time.Hour),
	}, nil
}

func itoa(n int32) string { return strconv.FormatInt(int64(n), 10) }

func queryParam(t *testing.T, raw, name string) string {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return u.Query().Get(name)
}

func fakeJWT(claims map[string]string) string {
	b, _ := json.Marshal(claims)
	return "e30." + base64.RawURLEncoding.EncodeToString(b) + ".sig"
}

type fakeRecent struct {
	id  string
	err error
}

func (f fakeRecent) LatestConversationID(context.Context, string) (string, error) {
	return f.id, f.err
}

func TestSessionNamesTheConversationToLandOn(t *testing.T) {
	t.Parallel()
	store := websession.New(websession.Settings{})
	id, err := store.Create("auth0|reader", websession.Tokens{
		AccessToken: "access",
		ExpiresAt:   time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	h, err := websession.NewHandlers(websession.HandlerConfig{
		Client: (&fakeAuthServer{}).client(t),
		Store:  store,
		Recent: fakeRecent{id: "conv-1"},
	})
	if err != nil {
		t.Fatalf("NewHandlers: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: websession.CookieName, Value: id})
	h.Session(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		ConversationID string `json:"conversation_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.ConversationID != "conv-1" {
		t.Fatalf("conversation_id = %q, want conv-1", body.ConversationID)
	}
}

func TestSessionOmitsTheConversationWhenThereIsNone(t *testing.T) {
	t.Parallel()
	store := websession.New(websession.Settings{})
	id, err := store.Create("auth0|new", websession.Tokens{
		AccessToken: "access",
		ExpiresAt:   time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	h, err := websession.NewHandlers(websession.HandlerConfig{
		Client: (&fakeAuthServer{}).client(t),
		Store:  store,
		Recent: fakeRecent{id: ""},
	})
	if err != nil {
		t.Fatalf("NewHandlers: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: websession.CookieName, Value: id})
	h.Session(rec, req)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := body["conversation_id"]; ok {
		t.Fatal("conversation_id present for a subject with no conversations")
	}
}

func TestSessionSurvivesAConversationReadFailure(t *testing.T) {
	t.Parallel()
	store := websession.New(websession.Settings{})
	id, err := store.Create("auth0|reader", websession.Tokens{
		AccessToken: "access",
		ExpiresAt:   time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	h, err := websession.NewHandlers(websession.HandlerConfig{
		Client: (&fakeAuthServer{}).client(t),
		Store:  store,
		Recent: fakeRecent{err: context.Canceled},
	})
	if err != nil {
		t.Fatalf("NewHandlers: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: websession.CookieName, Value: id})
	h.Session(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: a landing lookup must not fail the session", rec.Code)
	}
}
