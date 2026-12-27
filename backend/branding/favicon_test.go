package branding_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/branding"
	"github.com/commoddity/tributary/backend/database/store"
)

const (
	monochromeSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0h10v10H0z"/></svg>`
	styledSVG     = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path style="stroke: rgb(0,0,0); fill: none; stroke-width: 2" d="M0 0h10"/></svg>`
	twoColourSVG  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path fill="#000000" d="M0 0h5v5H0z"/><path fill="#ff0000" d="M5 5h5v5H5z"/></svg>`
)

func TestParseTone(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    branding.Tone
		wantErr bool
	}{
		{name: "empty is auto", value: "", want: branding.ToneAuto},
		{name: "auto", value: "auto", want: branding.ToneAuto},
		{name: "light", value: "light", want: branding.ToneLight},
		{name: "dark", value: "dark", want: branding.ToneDark},
		{name: "case insensitive", value: " DARK ", want: branding.ToneDark},
		{name: "unknown", value: "sepia", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := branding.ParseTone(tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("tone = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApplyToneRecoloursOneColourSVG(t *testing.T) {
	tests := []struct {
		name     string
		svg      string
		tone     branding.Tone
		want     []string
		wantNone []string
	}{
		{
			name:     "auto carries both inks",
			svg:      monochromeSVG,
			tone:     branding.ToneAuto,
			want:     []string{"fill:#000000", "@media (prefers-color-scheme:dark)", "fill:#ffffff"},
			wantNone: []string{"fill=\"#000000\""},
		},
		{
			name:     "light is black only",
			svg:      monochromeSVG,
			tone:     branding.ToneLight,
			want:     []string{"fill:#000000"},
			wantNone: []string{"prefers-color-scheme", "#ffffff"},
		},
		{
			name:     "dark is white only",
			svg:      monochromeSVG,
			tone:     branding.ToneDark,
			want:     []string{"fill:#ffffff"},
			wantNone: []string{"prefers-color-scheme", "#000000"},
		},
		{
			name:     "a style declaration is rewritten",
			svg:      styledSVG,
			tone:     branding.ToneDark,
			want:     []string{"fill:#ffffff", "stroke-width: 2"},
			wantNone: []string{"rgb(0,0,0)", "stroke: rgb"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(branding.ApplyTone([]byte(tt.svg), "image/svg+xml", tt.tone))
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Fatalf("output lacks %q:\n%s", want, got)
				}
			}
			for _, unwanted := range tt.wantNone {
				if strings.Contains(got, unwanted) {
					t.Fatalf("output still holds %q:\n%s", unwanted, got)
				}
			}
			if !strings.Contains(got, `class="za-tone"`) {
				t.Fatalf("output does not tag the toned element:\n%s", got)
			}
		})
	}
}

func TestApplyToneLeavesAnythingElseAlone(t *testing.T) {
	tests := []struct {
		name        string
		data        []byte
		contentType string
	}{
		{name: "a raster image", data: pngBytes(), contentType: "image/png"},
		{name: "two inks", data: []byte(twoColourSVG), contentType: "image/svg+xml"},
		{name: "an unreadable colour", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path fill="rebeccapurple" d="M0 0"/></svg>`), contentType: "image/svg+xml"},
		{name: "not markup", data: []byte("not an svg"), contentType: "image/svg+xml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := branding.ApplyTone(tt.data, tt.contentType, branding.ToneDark)
			if string(got) != string(tt.data) {
				t.Fatalf("bytes changed:\n got %s\nwant %s", got, tt.data)
			}
		})
	}
}

func TestFaviconServesTheBundledMarkWhenUnset(t *testing.T) {
	srv := newServer(t, &fakeStore{empty: true})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/favicon", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("content type = %q", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "prefers-color-scheme:dark") {
		t.Fatalf("the default favicon does not follow the colour scheme:\n%s", body)
	}
	if !strings.Contains(body, "fill:#000000") || !strings.Contains(body, "fill:#ffffff") {
		t.Fatalf("the default favicon does not carry both inks:\n%s", body)
	}
}

func TestFaviconServesTheStoredMark(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full:    store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
		Icon:    store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
		Favicon: &store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
	}}
	srv := newServer(t, st)

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/favicon?tone=dark", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "fill:#ffffff") || strings.Contains(body, "prefers-color-scheme") {
		t.Fatalf("tone=dark did not pin white ink:\n%s", body)
	}
}

func TestLogoRouteHonoursTone(t *testing.T) {
	st := &fakeStore{saved: &store.InstanceBranding{
		Full: store.BrandingLogo{Data: []byte(monochromeSVG), ContentType: "image/svg+xml"},
		Icon: store.BrandingLogo{Data: pngBytes(), ContentType: "image/png"},
	}}
	srv := newServer(t, st)

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/branding/logo?variant=full&tone=dark", nil))
	if !strings.Contains(rec.Body.String(), "fill:#ffffff") {
		t.Fatalf("logo did not take the dark ink:\n%s", rec.Body.String())
	}

	raster := httptest.NewRecorder()
	srv.Handler().ServeHTTP(raster, httptest.NewRequest(http.MethodGet, "/v1/branding/logo?variant=icon&tone=dark", nil))
	if raster.Body.String() != string(pngBytes()) {
		t.Fatal("a raster icon was rewritten")
	}

	bad := httptest.NewRecorder()
	srv.Handler().ServeHTTP(bad, httptest.NewRequest(http.MethodGet, "/v1/branding/logo?variant=full&tone=sepia", nil))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("unknown tone status = %d, want 400", bad.Code)
	}
}

func TestBrandingUploadsEachFieldAlone(t *testing.T) {
	st := &fakeStore{}
	srv := newServer(t, st)
	if rec := upload(t, srv, dataURL("image/png", pngBytes()), dataURL("image/svg+xml", []byte(monochromeSVG))); rec.Code != http.StatusNoContent {
		t.Fatalf("first upload status = %d: %s", rec.Code, rec.Body.String())
	}

	rec := putBranding(t, srv, map[string]string{"favicon_logo": dataURL("image/svg+xml", []byte(twoColourSVG))})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("favicon-only upload status = %d: %s", rec.Code, rec.Body.String())
	}
	if st.saved.Favicon == nil {
		t.Fatal("the favicon was not saved")
	}
	if st.saved.Full.ContentType != "image/png" {
		t.Fatalf("the stored full logo was replaced: %q", st.saved.Full.ContentType)
	}

	rec = putBranding(t, srv, map[string]string{"favicon_logo": ""})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("clearing the favicon status = %d: %s", rec.Code, rec.Body.String())
	}
	if st.saved.Favicon != nil {
		t.Fatal("the favicon was not cleared")
	}
	if st.saved.Full.ContentType != "image/png" {
		t.Fatalf("clearing the favicon dropped the logo: %q", st.saved.Full.ContentType)
	}
}

func TestBrandingRefusesAFaviconWithoutALogoPair(t *testing.T) {
	srv := newServer(t, &fakeStore{empty: true})
	rec := putBranding(t, srv, map[string]string{"favicon_logo": dataURL("image/svg+xml", []byte(monochromeSVG))})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestBrandingAcceptsAnSVGThatDeclaresANonUTF8Charset(t *testing.T) {
	tests := []struct {
		name string
		svg  string
	}{
		{
			name: "iso-8859-1",
			svg:  `<?xml version="1.0" encoding="iso-8859-1"?><svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h10"/></svg>`,
		},
		{
			name: "windows-1252",
			svg:  `<?xml version="1.0" encoding="windows-1252"?><svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h10"/></svg>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ct, out, err := branding.ValidateAndSanitize([]byte(tt.svg))
			if err != nil {
				t.Fatalf("an exported SVG was refused: %v", err)
			}
			if ct != "image/svg+xml" {
				t.Fatalf("content type = %q", ct)
			}
			if !strings.Contains(string(out), "<svg") {
				t.Fatalf("the sanitized output lost its root: %s", out)
			}
		})
	}
}

func TestBrandingAcceptsJPEG(t *testing.T) {
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00}
	ct, _, err := branding.ValidateAndSanitize(jpeg)
	if err != nil {
		t.Fatal(err)
	}
	if ct != "image/jpeg" {
		t.Fatalf("content type = %q, want image/jpeg", ct)
	}
}

func TestBrandingAcceptsICO(t *testing.T) {
	ico := []byte{0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x10, 0x10, 0x00, 0x00, 0x01, 0x00, 0x20, 0x00, 0x02, 0x00, 0x00, 0x00, 0x16, 0x00, 0x00, 0x00, 0xff, 0xff}
	ct, _, err := branding.ValidateAndSanitize(ico)
	if err != nil {
		t.Fatal(err)
	}
	if ct != "image/x-icon" {
		t.Fatalf("content type = %q, want image/x-icon", ct)
	}
}

func TestBundledFaviconMatchesTheWebAsset(t *testing.T) {
	web, err := os.ReadFile("../../frontend/src/assets/tributary-icon.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(branding.DefaultFavicon()) != string(web) {
		t.Fatal("backend/branding/favicon-default.svg has drifted from frontend/src/assets/tributary-icon.svg")
	}
}

func putBranding(t *testing.T, srv interface {
	Handler() http.Handler
}, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(fields)
	req := httptest.NewRequest(http.MethodPut, "/v1/admin/branding/logo", strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer admin-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}
