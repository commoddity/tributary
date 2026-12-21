// Package branding stores and serves the instance logo pair uploaded by an
// administrator. The full-width and icon-only variants are stored together in
// Postgres; an unset instance serves 404 so the web app keeps its bundled logo.
package branding

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
)

// MaxLogoBytes is the largest accepted logo file in bytes.
const MaxLogoBytes = 256 * 1024

// BrandingStore reads and writes the instance logo pair.
type BrandingStore interface {
	GetInstanceBranding(ctx context.Context) (store.InstanceBranding, error)
	SaveInstanceBranding(ctx context.Context, b store.InstanceBranding) error
	ClearInstanceBranding(ctx context.Context) error
}

// Deps wires the branding handlers.
type Deps struct {
	Store BrandingStore
	Log   *slog.Logger
}

// StoreAdapter adapts *store.Store to BrandingStore.
type StoreAdapter struct{ Store *store.Store }

func (a StoreAdapter) GetInstanceBranding(ctx context.Context) (store.InstanceBranding, error) {
	return a.Store.GetInstanceBranding(ctx)
}

func (a StoreAdapter) SaveInstanceBranding(ctx context.Context, b store.InstanceBranding) error {
	return a.Store.SaveInstanceBranding(ctx, b)
}

func (a StoreAdapter) ClearInstanceBranding(ctx context.Context) error {
	return a.Store.ClearInstanceBranding(ctx)
}

type handler struct {
	store BrandingStore
	log   *slog.Logger
}

// Handlers are the branding routes, bound by the router.
type Handlers struct {
	PublicLogo http.Handler
	PutAdmin   http.Handler
	DelAdmin   http.Handler
}

// New builds the branding handlers. The public logo route serves the stored
// bytes; the admin routes require admin:manage at the router.
func New(d Deps) Handlers {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	h := &handler{store: d.Store, log: logx.WithComponent(d.Log.Handler(), "branding")}
	return Handlers{
		PublicLogo: http.HandlerFunc(h.getLogo),
		PutAdmin:   http.HandlerFunc(h.putLogo),
		DelAdmin:   http.HandlerFunc(h.deleteLogo),
	}
}

type uploadBody struct {
	FullLogo string `json:"full_logo"`
	IconLogo string `json:"icon_logo"`
}

const maxUploadBodyBytes = 2 * MaxLogoBytes * 2

func (h *handler) getLogo(w http.ResponseWriter, r *http.Request) {
	variant := r.URL.Query().Get("variant")
	if variant == "" {
		variant = "full"
	}
	if variant != "full" && variant != "icon" {
		writeError(w, http.StatusBadRequest, "invalid_variant", "variant must be full or icon")
		return
	}
	if h.store == nil {
		writeError(w, http.StatusNotFound, "branding_not_set", "the instance has no custom logo")
		return
	}
	b, err := h.store.GetInstanceBranding(r.Context())
	if errors.Is(err, store.ErrBrandingNotFound) {
		writeError(w, http.StatusNotFound, "branding_not_set", "the instance has no custom logo")
		return
	}
	if err != nil {
		h.log.ErrorContext(r.Context(), "branding", "outcome", "error", "operation", "get_logo", "error_class", "internal")
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	logo := b.Full
	if variant == "icon" {
		logo = b.Icon
	}
	w.Header().Set("Content-Type", logo.ContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(logo.Data)
}

func (h *handler) putLogo(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		writeError(w, http.StatusInternalServerError, "store_unavailable", "the branding store is not configured")
		return
	}
	var body uploadBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxUploadBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "body must be JSON")
		return
	}
	full, err := decodeAndValidate(body.FullLogo)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_logo", "full_logo: "+err.Error())
		return
	}
	icon, err := decodeAndValidate(body.IconLogo)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_logo", "icon_logo: "+err.Error())
		return
	}
	if err := h.store.SaveInstanceBranding(r.Context(), store.InstanceBranding{Full: full, Icon: icon}); err != nil {
		h.log.ErrorContext(r.Context(), "branding", "outcome", "error", "operation", "save_logo", "error_class", "internal")
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	h.audit(r, "save_branding", "ok")
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) deleteLogo(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		writeError(w, http.StatusInternalServerError, "store_unavailable", "the branding store is not configured")
		return
	}
	if err := h.store.ClearInstanceBranding(r.Context()); err != nil {
		h.log.ErrorContext(r.Context(), "branding", "outcome", "error", "operation", "clear_logo", "error_class", "internal")
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	h.audit(r, "clear_branding", "ok")
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) audit(r *http.Request, action, outcome string) {
	h.log.InfoContext(r.Context(), "branding", "action", action, "outcome", outcome)
}

func decodeAndValidate(encoded string) (store.BrandingLogo, error) {
	const prefix = "data:"
	if !strings.HasPrefix(encoded, prefix) {
		return store.BrandingLogo{}, errors.New("must be a data URL")
	}
	comma := strings.IndexByte(encoded, ',')
	if comma < 0 {
		return store.BrandingLogo{}, errors.New("data URL has no payload")
	}
	meta := encoded[len(prefix):comma]
	if !strings.Contains(meta, ";base64") {
		return store.BrandingLogo{}, errors.New("data URL must be base64 encoded")
	}
	payload, err := base64.StdEncoding.DecodeString(encoded[comma+1:])
	if err != nil {
		return store.BrandingLogo{}, errors.New("payload is not valid base64")
	}
	if len(payload) > MaxLogoBytes {
		return store.BrandingLogo{}, errors.New("logo is larger than 256 KiB")
	}
	contentType, sanitized, err := ValidateAndSanitize(payload)
	if err != nil {
		return store.BrandingLogo{}, err
	}
	return store.BrandingLogo{Data: sanitized, ContentType: contentType}, nil
}

// ValidateAndSanitize checks the logo bytes against PNG, WebP and sanitized SVG
// and returns the detected content type plus the bytes to store.
func ValidateAndSanitize(data []byte) (string, []byte, error) {
	if len(data) == 0 {
		return "", nil, errors.New("logo is empty")
	}
	if len(data) > MaxLogoBytes {
		return "", nil, errors.New("logo is larger than 256 KiB")
	}
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		if !validPNG(data) {
			return "", nil, errors.New("PNG is malformed")
		}
		return "image/png", data, nil
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp", data, nil
	}
	sanitized, ok := sanitizeSVG(data)
	if !ok {
		return "", nil, errors.New("logo must be PNG, WebP or SVG")
	}
	return "image/svg+xml", sanitized, nil
}

func validPNG(data []byte) bool {
	return len(data) >= 12 && string(data[len(data)-8:len(data)-4]) == "IEND"
}

func sanitizeSVG(data []byte) ([]byte, bool) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	dec.Entity = map[string]string{}
	var out bytes.Buffer
	enc := xml.NewEncoder(&out)
	sawRoot := false
	skipDepth := 0
	for {
		tok, err := dec.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, false
		}
		switch t := tok.(type) {
		case xml.Directive, xml.ProcInst, xml.Comment:
			continue
		case xml.StartElement:
			lower := strings.ToLower(t.Name.Local)
			if lower == "svg" {
				sawRoot = true
			}
			if skipDepth > 0 {
				skipDepth++
				continue
			}
			if isDisallowedElement(lower) {
				skipDepth = 1
				continue
			}
			t = normalizeElement(t)
			t.Attr = filterAttrs(t.Attr)
			if err := enc.EncodeToken(t); err != nil {
				return nil, false
			}
		case xml.EndElement:
			if skipDepth > 0 {
				skipDepth--
				continue
			}
			t = xml.EndElement{Name: xml.Name{Local: normalizeName(t.Name)}}
			if err := enc.EncodeToken(t); err != nil {
				return nil, false
			}
		case xml.CharData:
			if skipDepth > 0 {
				continue
			}
			if err := enc.EncodeToken(t); err != nil {
				return nil, false
			}
		}
	}
	if !sawRoot {
		return nil, false
	}
	if err := enc.Flush(); err != nil {
		return nil, false
	}
	return out.Bytes(), true
}

func normalizeName(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}

func normalizeElement(t xml.StartElement) xml.StartElement {
	t.Name = xml.Name{Local: normalizeName(t.Name)}
	for i, attr := range t.Attr {
		attr.Name = xml.Name{Local: normalizeName(attr.Name)}
		t.Attr[i] = attr
	}
	return t
}

func isDisallowedElement(name string) bool {
	switch name {
	case "script", "foreignobject", "iframe", "object", "embed", "animate", "set", "handler":
		return true
	default:
		return false
	}
}

func filterAttrs(attrs []xml.Attr) []xml.Attr {
	kept := attrs[:0]
	for _, attr := range attrs {
		name := strings.ToLower(attr.Name.Local)
		value := strings.ToLower(strings.TrimSpace(attr.Value))
		if strings.HasPrefix(name, "on") {
			continue
		}
		if (name == "href" || name == "xlink:href" || name == "src") &&
			(strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "javascript:") || strings.HasPrefix(value, "//")) {
			continue
		}
		kept = append(kept, attr)
	}
	return kept
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}
