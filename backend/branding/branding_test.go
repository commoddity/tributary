package branding_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/branding"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/server"
)

type fakeStore struct {
	saved   *store.InstanceBranding
	cleared bool
	empty   bool
	err     error
}

func (f *fakeStore) GetInstanceBranding(context.Context) (store.InstanceBranding, error) {
	if f.err != nil {
		return store.InstanceBranding{}, f.err
	}
	if f.saved == nil || f.empty {
		return store.InstanceBranding{}, store.ErrBrandingNotFound
	}
	return *f.saved, nil
}

func (f *fakeStore) SaveInstanceBranding(_ context.Context, b store.InstanceBranding) error {
	if f.err != nil {
		return f.err
	}
	f.saved = &b
	return nil
}

func (f *fakeStore) ClearInstanceBranding(context.Context) error {
	if f.err != nil {
		return f.err
	}
	f.cleared = true
	f.saved = nil
	return nil
}

func newServer(t *testing.T, st branding.BrandingStore) *server.Server {
	t.Helper()
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler,
		Auth:    authtest.Token("admin-token", auth.AdminManage),
	})
	h := branding.New(branding.Deps{Store: st})
	srv.HandlePublic("GET /v1/branding/logo", h.PublicLogo)
	srv.HandlePublic("GET /v1/branding/favicon", h.PublicFavicon)
	srv.HandlePublic("GET /v1/branding/meta", h.PublicMeta)
	srv.HandlePublic("GET /v1/branding/og-image", h.PublicOGImage)
	srv.HandlePublic("GET /robots.txt", h.PublicRobots)
	srv.Handle("PUT /v1/admin/branding/logo", auth.AdminManage, h.PutAdmin)
	srv.Handle("DELETE /v1/admin/branding/logo", auth.AdminManage, h.DelAdmin)
	return srv
}

func pngBytes() []byte {
	b := make([]byte, 24)
	copy(b, "\x89PNG\r\n\x1a\n")
	copy(b[8:], []byte{0, 0, 0, 13})
	copy(b[16:], []byte("IEND"))
	return b
}

func dataURL(contentType string, data []byte) string {
	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func upload(t *testing.T, srv *server.Server, full, icon string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"full_logo": full, "icon_logo": icon})
	req := httptest.NewRequest(http.MethodPut, "/v1/admin/branding/logo", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer admin-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestBrandingUploadAndServe(t *testing.T) {
	st := &fakeStore{}
	srv := newServer(t, st)
	rec := upload(t, srv, dataURL("image/png", pngBytes()), dataURL("image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("upload status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if st.saved == nil {
		t.Fatal("branding was not saved")
	}
	if st.saved.Full.ContentType != "image/png" {
		t.Fatalf("full content type = %q, want image/png", st.saved.Full.ContentType)
	}
	if st.saved.Icon.ContentType != "image/svg+xml" {
		t.Fatalf("icon content type = %q, want image/svg+xml", st.saved.Icon.ContentType)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/branding/logo?variant=full", nil)
	got := httptest.NewRecorder()
	srv.Handler().ServeHTTP(got, req)
	if got.Code != http.StatusOK {
		t.Fatalf("serve status = %d", got.Code)
	}
	if ct := got.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("served content type = %q", ct)
	}
	if got.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff header")
	}
	if got.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("cache header = %q, want no-cache so a replaced logo is revalidated", got.Header().Get("Cache-Control"))
	}
	if got.Header().Get("ETag") == "" {
		t.Fatal("missing ETag, so a revalidation cannot tell one image version from another")
	}

	iconReq := httptest.NewRequest(http.MethodGet, "/v1/branding/logo?variant=icon", nil)
	iconRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(iconRec, iconReq)
	if ct := iconRec.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("icon content type = %q", ct)
	}
}

func TestBrandingFallsBackWhenUnset(t *testing.T) {
	srv := newServer(t, &fakeStore{empty: true})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/logo", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestBrandingRejectsInvalidUploads(t *testing.T) {
	png := dataURL("image/png", pngBytes())
	svg := dataURL("image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	tests := []struct {
		name       string
		full, icon string
	}{
		{"missing icon", png, ""},
		{"missing full", "", svg},
		{"not a data url", "not-base64", svg},
		{"unsupported type", dataURL("text/plain", []byte("hello")), svg},
		{"oversize full", dataURL("image/png", append(pngBytes(), make([]byte, branding.MaxLogoBytes)...)), svg},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newServer(t, &fakeStore{})
			rec := upload(t, srv, tt.full, tt.icon)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestBrandingSanitizesSVG(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script><path d="M0 0" onclick="alert(2)" /></svg>`)
	ct, out, err := branding.ValidateAndSanitize(svg)
	if err != nil {
		t.Fatalf("sanitize: %v", err)
	}
	if ct != "image/svg+xml" {
		t.Fatalf("content type = %q", ct)
	}
	lower := strings.ToLower(string(out))
	if strings.Contains(lower, "<script") || strings.Contains(lower, "onclick") {
		t.Fatalf("script or event handler survived: %s", out)
	}
}

func TestBrandingSVGPreservesNamespaces(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" xml:space="preserve" viewBox="0 0 10 10"><defs><linearGradient id="g"/></defs><g transform="translate(1 1)"><path d="M0 0" style="fill: red"/><use xlink:href="#g"/></g></svg>`)
	_, out, err := branding.ValidateAndSanitize(svg)
	if err != nil {
		t.Fatalf("sanitize: %v", err)
	}
	got := string(out)
	if strings.Contains(got, "xmlns:_xmlns=") || strings.Contains(got, "_xmlns:xlink=") {
		t.Fatalf("namespace declaration corrupted: %s", got)
	}
	if !strings.Contains(got, `xmlns="http://www.w3.org/2000/svg"`) {
		t.Fatalf("default SVG namespace missing: %s", got)
	}
	if !strings.Contains(got, `xmlns:xlink="http://www.w3.org/1999/xlink"`) {
		t.Fatalf("xlink namespace missing: %s", got)
	}
	if !strings.Contains(got, `xlink:href="#g"`) {
		t.Fatalf("xlink attribute missing: %s", got)
	}
	if !strings.Contains(got, `xml:space="preserve"`) {
		t.Fatalf("xml:space attribute missing: %s", got)
	}
	if strings.Count(got, `xmlns="http://www.w3.org/2000/svg"`) != 1 {
		t.Fatalf("repeated default namespace on child elements: %s", got)
	}
}

func TestBrandingClearAndPermissions(t *testing.T) {
	st := &fakeStore{}
	srv := newServer(t, st)
	del := httptest.NewRequest(http.MethodDelete, "/v1/admin/branding/logo", nil)
	del.Header.Set("Authorization", "Bearer admin-token")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, del)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("clear status = %d", rec.Code)
	}
	if !st.cleared {
		t.Fatal("clear was not recorded")
	}

	noAuth := httptest.NewRequest(http.MethodDelete, "/v1/admin/branding/logo", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, noAuth)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated clear = %d, want 401", rec.Code)
	}
}

func TestBrandingStoreErrorIsNotLeaked(t *testing.T) {
	srv := newServer(t, &fakeStore{err: errors.New("connection refused: secret detail")})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/logo", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret detail") {
		t.Fatalf("raw error leaked: %s", rec.Body.String())
	}
}

func TestReplacedLogoChangesItsETag(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full: store.BrandingLogo{Data: []byte("first"), ContentType: "image/png"},
		Icon: store.BrandingLogo{Data: []byte("icon"), ContentType: "image/svg+xml"},
	}}
	srv := newServer(t, st)

	etag := func() string {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/logo?variant=full", nil))
		return rec.Header().Get("ETag")
	}
	before := etag()
	st.saved.Full = store.BrandingLogo{Data: []byte("second"), ContentType: "image/png"}
	after := etag()
	if before == "" || after == "" {
		t.Fatal("a served logo needs an ETag")
	}
	if before == after {
		t.Fatalf("a replaced logo kept the ETag %s, so a revalidation would serve the old bytes", before)
	}
}
