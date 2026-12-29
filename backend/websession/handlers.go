package websession

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/auth"
)

const (
	// CookieName holds the opaque session id. It is the only thing the browser has.
	CookieName = "session"
	// stateCookie carries the CSRF state and PKCE verifier across the redirect.
	stateCookie = "auth_state"
	// returnCookie carries the path the reader was on, so a refresh lands back there.
	returnCookie = "auth_return"
	stateTTL     = 10 * time.Minute
)

// RecentConversations names the newest conversation a subject owns, so the shell
// can return a signed-in browser to where it left off. A nil reader simply omits
// the field, which leaves the shell on its default route.
type RecentConversations interface {
	LatestConversationID(ctx context.Context, owner string) (string, error)
}

// HandlerConfig configures the sign-in routes.
type HandlerConfig struct {
	Client *Client
	Store  SessionStore
	// Recent, when set, supplies the landing conversation for a signed-in browser.
	Recent RecentConversations
	Log    *slog.Logger
	// Secure marks the cookies Secure. Required whenever the app is served over
	// HTTPS; false is only correct for a local http origin.
	Secure bool
	// PostLogout is where the auth server returns the browser after sign-out.
	PostLogout string
	// Now is injectable for tests.
	Now func() time.Time
	// key signs the state cookie so a forged one cannot fix the verifier.
	key []byte
}

// Handlers serve the browser's sign-in, callback and sign-out.
type Handlers struct {
	cfg HandlerConfig
	log *slog.Logger
	now func() time.Time
}

// NewHandlers returns the routes. key signs the state cookie; a random key is
// generated when none is given, which is enough because the cookie only has to
// survive one redirect within one process.
func NewHandlers(cfg HandlerConfig) (*Handlers, error) {
	if cfg.Client == nil {
		return nil, errors.New("websession: client is required")
	}
	if cfg.Store == nil {
		return nil, errors.New("websession: store is required")
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if len(cfg.key) == 0 {
		var b [32]byte
		if _, err := rand.Read(b[:]); err != nil {
			return nil, err
		}
		cfg.key = b[:]
	}
	if cfg.Log == nil {
		cfg.Log = slog.New(slog.DiscardHandler)
	}
	return &Handlers{cfg: cfg, log: cfg.Log, now: cfg.Now}, nil
}

// Login sends the browser to the authorization server.
//
// `return_to` is a path on this app, never a URL: an open redirect here would
// let a crafted link send a freshly signed-in reader anywhere.
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	target, state, pending, err := h.cfg.Client.Begin(r.Context())
	if err != nil {
		h.log.ErrorContext(r.Context(), "login", "outcome", "error", "operation", "begin", "error", err.Error())
		http.Error(w, "sign-in is unavailable", http.StatusServiceUnavailable)
		return
	}
	h.setState(w, state+"|"+pending)
	if back := returnPath(r.URL.Query().Get("return_to")); back != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     returnCookie,
			Value:    back,
			Path:     "/",
			HttpOnly: true,
			Secure:   h.cfg.Secure,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   int(stateTTL.Seconds()),
		})
	}
	h.log.InfoContext(r.Context(), "login", "outcome", "redirect", "operation", "begin")
	http.Redirect(w, r, target, http.StatusFound)
}

// Callback exchanges the code, stores the tokens server-side and sets the
// session cookie.
func (h *Handlers) Callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		h.log.WarnContext(r.Context(), "callback", "outcome", "error", "operation", "authorize", "error_class", e)
		h.fail(w, r, "sign-in was refused")
		return
	}
	state, pending, ok := h.readState(r)
	if !ok {
		h.fail(w, r, "the sign-in request expired, try again")
		return
	}
	h.clearState(w)
	if !StateMatches(state, q.Get("state")) {
		h.log.WarnContext(r.Context(), "callback", "outcome", "error", "operation", "state", "error_class", "mismatch")
		h.fail(w, r, "sign-in could not be verified")
		return
	}
	code := q.Get("code")
	if code == "" {
		h.fail(w, r, "sign-in returned no code")
		return
	}

	tokens, err := h.cfg.Client.Exchange(r.Context(), code, Verifier(pending))
	if err != nil {
		h.log.ErrorContext(r.Context(), "callback", "outcome", "error", "operation", "exchange", "error", err.Error())
		h.fail(w, r, "sign-in could not be completed")
		return
	}
	if !nonceMatches(tokens.IDToken, Nonce(pending)) {
		h.log.WarnContext(r.Context(), "callback", "outcome", "error", "operation", "nonce", "error_class", "mismatch")
		h.fail(w, r, "sign-in could not be verified")
		return
	}
	subject := SubjectOf(tokens.AccessToken)
	if subject == "" {
		h.fail(w, r, "sign-in returned no subject")
		return
	}

	if old, err := r.Cookie(CookieName); err == nil {
		h.cfg.Store.Delete(old.Value)
	}
	id, err := h.cfg.Store.Create(subject, tokens)
	if err != nil {
		h.log.ErrorContext(r.Context(), "callback", "outcome", "error", "operation", "create_session", "error", err.Error())
		http.Error(w, "sign-in could not be completed", http.StatusInternalServerError)
		return
	}
	h.setSession(w, id)
	h.log.InfoContext(r.Context(), "callback", "outcome", "success", "operation", "exchange", "subject", subject)

	back := "/"
	if c, err := r.Cookie(returnCookie); err == nil {
		if p := returnPath(c.Value); p != "" {
			back = p
		}
		http.SetCookie(w, &http.Cookie{Name: returnCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	}
	http.Redirect(w, r, back, http.StatusFound)
}

// Logout drops the session and, when the server publishes one, the auth-server
// session too.
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil {
		h.cfg.Store.Delete(c.Value)
	}
	h.setSession(w, "")
	if target := h.cfg.Client.LogoutURL(r.Context(), h.cfg.PostLogout); target != "" {
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

// Session reports the signed-in caller, for the app shell to render.
func (h *Handlers) Session(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(CookieName)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	sess, err := h.cfg.Store.Get(c.Value)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	body := map[string]any{
		"subject":      sess.Subject,
		"email":        EmailOf(sess.Tokens.IDToken),
		"permissions":  PermissionsOf(sess.Tokens.AccessToken),
		"expires_at":   sess.Tokens.ExpiresAt.UTC().Format(time.RFC3339),
		"signed_in_at": sess.CreatedAt.UTC().Format(time.RFC3339),
	}
	if id := h.landingConversation(r.Context(), sess.Subject); id != "" {
		body["conversation_id"] = id
	}
	writeJSON(w, http.StatusOK, body)
}

func (h *Handlers) landingConversation(ctx context.Context, subject string) string {
	if h.cfg.Recent == nil {
		return ""
	}
	id, err := h.cfg.Recent.LatestConversationID(ctx, subject)
	if err != nil {
		return ""
	}
	return id
}

func (h *Handlers) Bearer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(CookieName)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		if !sameOrigin(r) {
			h.log.WarnContext(r.Context(), "session", "outcome", "rejected", "operation", "origin", "error_class", "cross_origin")
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross_origin", "message": "cross-origin request refused"})
			return
		}
		token, err := h.cfg.Store.AccessToken(r.Context(), c.Value)
		if err != nil {
			if errors.Is(err, ErrNoSession) {
				h.setSession(w, "")
			}
			next.ServeHTTP(w, r)
			return
		}
		r.Header.Set("Authorization", "Bearer "+token)
		next.ServeHTTP(w, r)
	})
}

// safeMethods never change state, so they are exempt from the origin check.
var safeMethods = map[string]bool{
	http.MethodGet: true, http.MethodHead: true, http.MethodOptions: true,
}

// sameOrigin reports whether r came from this app.
func sameOrigin(r *http.Request) bool {
	if safeMethods[r.Method] {
		return true
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" {
		return site == "same-origin" || site == "none"
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return u.Host == r.Host
}

// Sweep removes every session past its TTL. It is safe to call concurrently.
func (h *Handlers) Sweep() int { return h.cfg.Store.Sweep() }

// fail reports a refused sign-in by redirecting back to the app, because the
// callback is a full page load the browser is already following.
func (h *Handlers) fail(w http.ResponseWriter, r *http.Request, message string) {
	h.clearState(w)
	target := "/?auth_error=" + url.QueryEscape(message)
	http.Redirect(w, r, target, http.StatusFound)
}

// setState signs the state and pending values into one cookie.
func (h *Handlers) setState(w http.ResponseWriter, value string) {
	mac := h.sign(value)
	http.SetCookie(w, &http.Cookie{
		Name:     stateCookie,
		Value:    base64.RawURLEncoding.EncodeToString([]byte(value)) + "." + mac,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cfg.Secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(stateTTL.Seconds()),
	})
}

func (h *Handlers) readState(r *http.Request) (state, pending string, ok bool) {
	c, err := r.Cookie(stateCookie)
	if err != nil {
		return "", "", false
	}
	encoded, mac, found := strings.Cut(c.Value, ".")
	if !found {
		return "", "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", "", false
	}
	value := string(raw)
	if !hmac.Equal([]byte(mac), []byte(h.sign(value))) {
		return "", "", false
	}
	state, pending, found = strings.Cut(value, "|")
	return state, pending, found
}

func (h *Handlers) sign(value string) string {
	m := hmac.New(sha256.New, h.cfg.key)
	m.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (h *Handlers) clearState(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: stateCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
}

func (h *Handlers) setSession(w http.ResponseWriter, id string) {
	c := &http.Cookie{
		Name:     CookieName,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cfg.Secure,
		SameSite: http.SameSiteLaxMode,
	}
	if id == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func IsLoopback(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" {
		return false
	}
	host := u.Hostname()
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}
func returnPath(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return ""
	}
	if u, err := url.Parse(raw); err != nil || u.Scheme != "" || u.Host != "" {
		return ""
	}
	return raw
}

func nonceMatches(idToken, want string) bool {
	if idToken == "" || want == "" {
		return false
	}
	claims, ok := auth.DecodeClaims(idToken)
	return ok && claims.Nonce == want
}

// SubjectOf returns the token's sub claim.
func SubjectOf(token string) string {
	claims, ok := auth.DecodeClaims(token)
	if !ok {
		return ""
	}
	return claims.Subject
}

// EmailOf is the address the identity provider put in the ID token, or empty when it
// carried none. Rendering only: nothing authorises on it.
func EmailOf(idToken string) string {
	claims, ok := auth.DecodeClaims(idToken)
	if !ok {
		return ""
	}
	return strings.TrimSpace(claims.Email)
}

// PermissionsOf lists the permissions an access token carries, applying the same
// claim rule the validator uses. For rendering only: the API enforces them on
// every route, so a stale list here can hide a control but never grant one.
func PermissionsOf(token string) []string {
	claims, ok := auth.DecodeClaims(token)
	if !ok {
		return []string{}
	}
	perms := auth.PermissionsFrom(claims.Permissions, claims.Scope, claims.GrantType)
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		out = append(out, string(p))
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
