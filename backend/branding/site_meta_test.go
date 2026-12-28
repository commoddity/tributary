package branding_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/branding"
	"github.com/commoddity/tributary/backend/database/store"
)

func TestSiteMetaFallsBackToTheProductName(t *testing.T) {
	srv := newServer(t, &fakeStore{empty: true})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/meta", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		ImagePath   string `json:"image_path"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Name != branding.DefaultSiteName {
		t.Fatalf("name = %q, want the product default", body.Name)
	}
	if body.Description == "" {
		t.Fatal("the default description is empty")
	}
	if body.ImagePath != "/v1/branding/favicon" {
		t.Fatalf("image path = %q, want the bundled mark", body.ImagePath)
	}
}

func TestSiteMetaServesTheStoredName(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full:            store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon:            store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
		SiteName:        "Field Notes",
		SiteDescription: "A library of primary sources.",
	}}
	srv := newServer(t, st)

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/meta", nil))
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		ImagePath   string `json:"image_path"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Name != "Field Notes" {
		t.Fatalf("name = %q", body.Name)
	}
	if body.Description != "A library of primary sources." {
		t.Fatalf("description = %q", body.Description)
	}
	if body.ImagePath != "/v1/branding/logo?variant=full" {
		t.Fatalf("image path = %q, want the uploaded full logo", body.ImagePath)
	}
}

func TestSiteMetaPrefersTheUploadedOGImage(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full:            store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon:            store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
		SiteName:        "Field Notes",
		OGImage:         &store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		SiteDescription: "",
	}}
	srv := newServer(t, st)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/meta", nil))
	var body struct {
		Description string `json:"description"`
		ImagePath   string `json:"image_path"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.ImagePath != "/v1/branding/og-image" {
		t.Fatalf("image path = %q, want the uploaded OG image", body.ImagePath)
	}
	if body.Description == "" {
		t.Fatal("a stored name with no description should still describe itself")
	}
}

func TestOGImageServesTheUploadedImage(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full:    store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon:    store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
		OGImage: &store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
	}}
	srv := newServer(t, st)

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/og-image", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("content type = %q", ct)
	}
	if rec.Body.String() != string(pngBytes()) {
		t.Fatal("the uploaded image was not served unchanged")
	}
}

func TestOGImageFallsBackToTheFullLogo(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full: store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon: store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
	}}
	srv := newServer(t, st)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/og-image", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Body.String() != string(pngBytes()) {
		t.Fatal("the fallback did not serve the full logo")
	}
}

func TestBrandingSavesTheSiteNameAlone(t *testing.T) {
	st := &fakeStore{}
	srv := newServer(t, st)
	if rec := upload(t, srv, dataURL("image/png", pngBytes()), dataURL("image/svg+xml", []byte(monochromeSVG))); rec.Code != http.StatusNoContent {
		t.Fatalf("first upload status = %d: %s", rec.Code, rec.Body.String())
	}

	rec := putBranding(t, srv, map[string]string{
		"site_name":        "Field Notes",
		"site_description": "A library of primary sources.",
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("name-only upload status = %d: %s", rec.Code, rec.Body.String())
	}
	if st.saved.SiteName != "Field Notes" {
		t.Fatalf("site name = %q", st.saved.SiteName)
	}
	if st.saved.SiteDescription != "A library of primary sources." {
		t.Fatalf("description = %q", st.saved.SiteDescription)
	}
	if st.saved.Full.ContentType != "image/png" {
		t.Fatalf("the stored logo was replaced: %q", st.saved.Full.ContentType)
	}
}

func TestBrandingRefusesAnOverlongSiteName(t *testing.T) {
	st := &fakeStore{}
	srv := newServer(t, st)
	if rec := upload(t, srv, dataURL("image/png", pngBytes()), dataURL("image/svg+xml", []byte(monochromeSVG))); rec.Code != http.StatusNoContent {
		t.Fatalf("first upload status = %d", rec.Code)
	}

	rec := putBranding(t, srv, map[string]string{"site_name": strings.Repeat("x", 81)})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 for a name over the limit", rec.Code)
	}
	if st.saved.SiteName != "" {
		t.Fatalf("a refused name was stored: %q", st.saved.SiteName)
	}
}

func TestBrandingClearsTheSiteName(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full:     store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon:     store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
		SiteName: "Field Notes",
	}}
	srv := newServer(t, st)
	rec := putBranding(t, srv, map[string]string{"site_name": ""})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if st.saved.SiteName != "" {
		t.Fatalf("site name = %q, want it cleared", st.saved.SiteName)
	}
}

func TestSiteNameIsTrimmed(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full: store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon: store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
	}}
	srv := newServer(t, st)
	rec := putBranding(t, srv, map[string]string{"site_name": "  Field Notes  "})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	if st.saved.SiteName != "Field Notes" {
		t.Fatalf("site name = %q, want it trimmed", st.saved.SiteName)
	}
}

func TestRobotsRefusesEveryPathWhenNotIndexable(t *testing.T) {
	srv := newServer(t, &fakeStore{empty: true})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Disallow: /") {
		t.Fatalf("robots.txt does not refuse every path:\n%s", body)
	}
	if strings.Contains(body, "Allow: /") {
		t.Fatalf("robots.txt still allows a path:\n%s", body)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content type = %q", ct)
	}
}

func TestRobotsAllowsEverythingWhenIndexable(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full:      store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon:      store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
		Indexable: true,
	}}
	srv := newServer(t, st)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	if !strings.Contains(rec.Body.String(), "Allow: /") {
		t.Fatalf("an indexable instance still refuses:\n%s", rec.Body.String())
	}
}

func TestMetaReportsTheIndexableSetting(t *testing.T) {
	srv := newServer(t, &fakeStore{empty: true})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/meta", nil))
	var body struct {
		Indexable bool `json:"indexable"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Indexable {
		t.Fatal("a fresh instance reports itself as indexable")
	}
}

func TestBrandingTogglesIndexable(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full: store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon: store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
	}}
	srv := newServer(t, st)

	body, _ := json.Marshal(map[string]any{"indexable": true})
	req := httptest.NewRequest(http.MethodPut, "/v1/admin/branding/logo", strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer admin-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if !st.saved.Indexable {
		t.Fatal("the indexable setting was not stored")
	}
	if st.saved.Full.ContentType != "image/png" {
		t.Fatalf("toggling the setting dropped the logo: %q", st.saved.Full.ContentType)
	}
}

func TestSiteMetaCarriesTheBrandingVersion(t *testing.T) {
	srv := newServer(t, &fakeStore{saved: &store.InstanceBranding{
		Full:      store.BrandingLogo{Data: []byte("logo"), ContentType: "image/png"},
		Icon:      store.BrandingLogo{Data: []byte("icon"), ContentType: "image/png"},
		SiteName:  "Field Notes",
		UpdatedAt: time.Unix(1700000000, 0),
	}})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/meta", nil))
	var body struct {
		FaviconVersion string `json:"favicon_version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.FaviconVersion == "" {
		t.Fatal("a stored branding must carry a version, or the shell cannot name a fresh icon URL")
	}

	empty := newServer(t, &fakeStore{empty: true})
	rec = httptest.NewRecorder()
	empty.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/meta", nil))
	body.FaviconVersion = ""
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.FaviconVersion != "" {
		t.Fatalf("an unbranded instance has no version, got %q", body.FaviconVersion)
	}
}
