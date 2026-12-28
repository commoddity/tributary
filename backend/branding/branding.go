// Package branding stores and serves the instance logo set an administrator
// uploads: a full-width mark, an icon and a favicon. The favicon always answers,
// falling back to the bundled mark.
package branding

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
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

//go:embed favicon-default.svg
var defaultFavicon []byte

// DefaultFavicon is the bundled mark served when no favicon has been uploaded.
func DefaultFavicon() []byte { return defaultFavicon }

// BrandingStore reads and writes the instance logo set.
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
	PublicLogo    http.Handler
	PublicFavicon http.Handler
	PublicMeta    http.Handler
	PublicOGImage http.Handler
	PublicRobots  http.Handler
	PutAdmin      http.Handler
	DelAdmin      http.Handler
}

// New builds the branding handlers. The public routes serve the stored bytes or a
// bundled fallback; the admin routes require admin:manage at the router.
func New(d Deps) Handlers {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	h := &handler{store: d.Store, log: logx.WithComponent(d.Log.Handler(), "branding")}
	return Handlers{
		PublicLogo:    http.HandlerFunc(h.getLogo),
		PublicFavicon: http.HandlerFunc(h.getFavicon),
		PublicMeta:    http.HandlerFunc(h.getMeta),
		PublicOGImage: http.HandlerFunc(h.getOGImage),
		PublicRobots:  http.HandlerFunc(h.getRobots),
		PutAdmin:      http.HandlerFunc(h.putLogo),
		DelAdmin:      http.HandlerFunc(h.deleteLogo),
	}
}

type uploadBody struct {
	FullLogo        *string `json:"full_logo"`
	IconLogo        *string `json:"icon_logo"`
	FaviconLogo     *string `json:"favicon_logo"`
	OGImage         *string `json:"og_image"`
	SiteName        *string `json:"site_name"`
	SiteDescription *string `json:"site_description"`
	Indexable       *bool   `json:"indexable"`
}

const maxUploadBodyBytes = 3 * MaxLogoBytes * 2

func (h *handler) getLogo(w http.ResponseWriter, r *http.Request) {
	variant := r.URL.Query().Get("variant")
	if variant == "" {
		variant = "full"
	}
	if variant != "full" && variant != "icon" {
		writeError(w, http.StatusBadRequest, "invalid_variant", "variant must be full or icon")
		return
	}
	tone, err := ParseTone(r.URL.Query().Get("tone"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_tone", err.Error())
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
	writeImage(w, logo.ContentType, ApplyTone(logo.Data, logo.ContentType, tone))
}

func (h *handler) getFavicon(w http.ResponseWriter, r *http.Request) {
	tone, err := ParseTone(r.URL.Query().Get("tone"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_tone", err.Error())
		return
	}
	data, contentType := defaultFavicon, "image/svg+xml"
	if h.store != nil {
		if b, err := h.store.GetInstanceBranding(r.Context()); err == nil && b.Favicon != nil {
			data, contentType = b.Favicon.Data, b.Favicon.ContentType
		} else if err != nil && !errors.Is(err, store.ErrBrandingNotFound) {
			h.log.ErrorContext(r.Context(), "branding", "outcome", "error", "operation", "get_favicon", "error_class", "internal")
		}
	}
	writeImage(w, contentType, ApplyTone(data, contentType, tone))
}

func (h *handler) getMeta(w http.ResponseWriter, r *http.Request) {
	meta := MetaFor(h.readBranding(r.Context()))
	writeJSON(w, http.StatusOK, meta)
}

func (h *handler) getOGImage(w http.ResponseWriter, r *http.Request) {
	b := h.readBranding(r.Context())
	if b.OGImage != nil {
		writeImage(w, b.OGImage.ContentType, b.OGImage.Data)
		return
	}
	if len(b.Full.Data) > 0 {
		writeImage(w, b.Full.ContentType, b.Full.Data)
		return
	}
	writeImage(w, "image/svg+xml", defaultFavicon)
}

func (h *handler) getRobots(w http.ResponseWriter, r *http.Request) {
	b := h.readBranding(r.Context())
	body := RobotsFor(b.Indexable)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

func (h *handler) readBranding(ctx context.Context) store.InstanceBranding {
	if h.store == nil {
		return store.InstanceBranding{}
	}
	b, err := h.store.GetInstanceBranding(ctx)
	if err == nil {
		return b
	}
	if !errors.Is(err, store.ErrBrandingNotFound) {
		h.log.ErrorContext(ctx, "branding", "outcome", "error", "operation", "get_branding", "error_class", "internal")
	}
	return store.InstanceBranding{}
}

func writeImage(w http.ResponseWriter, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", imageETag(contentType, data))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func imageETag(contentType string, data []byte) string {
	sum := sha256.Sum256(append([]byte(contentType), data...))
	return `"` + hex.EncodeToString(sum[:16]) + `"`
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
	if body.FullLogo == nil && body.IconLogo == nil && body.FaviconLogo == nil &&
		body.OGImage == nil && body.SiteName == nil && body.SiteDescription == nil &&
		body.Indexable == nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "send at least one branding field")
		return
	}
	name, description := derefOr(body.SiteName, ""), derefOr(body.SiteDescription, "")
	if err := ValidateSiteText(name, description); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_site_text", err.Error())
		return
	}

	next, err := h.storedBranding(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	hasPair := len(next.Full.Data) > 0 && len(next.Icon.Data) > 0
	if body.FullLogo != nil || body.IconLogo != nil || !hasPair {
		full, err := decodeAndValidate(derefOr(body.FullLogo, ""))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_logo", "full_logo: "+err.Error())
			return
		}
		icon, err := decodeAndValidate(derefOr(body.IconLogo, ""))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_logo", "icon_logo: "+err.Error())
			return
		}
		next.Full, next.Icon = full, icon
	}
	if body.FaviconLogo != nil {
		if *body.FaviconLogo == "" {
			next.Favicon = nil
		} else {
			favicon, err := decodeAndValidate(*body.FaviconLogo)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid_logo", "favicon_logo: "+err.Error())
				return
			}
			next.Favicon = &favicon
		}
	}
	if body.OGImage != nil {
		if *body.OGImage == "" {
			next.OGImage = nil
		} else {
			og, err := decodeAndValidate(*body.OGImage)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid_logo", "og_image: "+err.Error())
				return
			}
			next.OGImage = &og
		}
	}
	if body.SiteName != nil {
		next.SiteName = strings.TrimSpace(*body.SiteName)
	}
	if body.SiteDescription != nil {
		next.SiteDescription = strings.TrimSpace(*body.SiteDescription)
	}
	if body.Indexable != nil {
		next.Indexable = *body.Indexable
	}
	if err := h.store.SaveInstanceBranding(r.Context(), next); err != nil {
		h.log.ErrorContext(r.Context(), "branding", "outcome", "error", "operation", "save_logo", "error_class", "internal")
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	h.audit(r, "save_branding", "ok")
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) storedBranding(ctx context.Context) (store.InstanceBranding, error) {
	current, err := h.store.GetInstanceBranding(ctx)
	if errors.Is(err, store.ErrBrandingNotFound) {
		return store.InstanceBranding{}, nil
	}
	if err != nil {
		h.log.ErrorContext(ctx, "branding", "outcome", "error", "operation", "get_logo", "error_class", "internal")
		return store.InstanceBranding{}, err
	}
	return current, nil
}

func derefOr(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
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

// ValidateAndSanitize checks the logo bytes against PNG, WebP, ICO and sanitized
// SVG and returns the detected content type plus the bytes to store.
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
	case validICO(data):
		return "image/x-icon", data, nil
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg", data, nil
	}
	sanitized, ok := sanitizeSVG(data)
	if !ok {
		return "", nil, errors.New("logo must be PNG, WebP, JPEG, ICO or SVG")
	}
	return "image/svg+xml", sanitized, nil
}

func validPNG(data []byte) bool {
	return len(data) >= 12 && string(data[len(data)-8:len(data)-4]) == "IEND"
}

func validICO(data []byte) bool {
	if len(data) < 22 {
		return false
	}
	if data[0] != 0 || data[1] != 0 || data[2] != 1 || data[3] != 0 {
		return false
	}
	count := int(data[4]) | int(data[5])<<8
	if count < 1 || len(data) < 6+16*count {
		return false
	}
	entry := data[6:]
	offset := int(entry[8]) | int(entry[9])<<8 | int(entry[10])<<16 | int(entry[11])<<24
	size := int(entry[12]) | int(entry[13])<<8 | int(entry[14])<<16 | int(entry[15])<<24
	return size > 0 && offset > 0 && offset+size <= len(data)
}

func sanitizeSVG(data []byte) ([]byte, bool) {
	dec := svgDecoder(data)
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

func svgDecoder(data []byte) *xml.Decoder {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	dec.Entity = map[string]string{}
	dec.CharsetReader = latin1Reader
	return dec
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
