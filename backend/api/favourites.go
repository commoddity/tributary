package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
)

// DocumentBrowser lists corpus documents for the right panel's browse and
// favourites tabs. *store.Store satisfies it.
type DocumentBrowser interface {
	ListDocumentsBrowse(ctx context.Context, q store.DocumentBrowseQuery) (store.DocumentBrowsePage, error)
	ListFavourites(ctx context.Context, owner string, sort string, page, per int) (store.DocumentBrowsePage, error)
	AddFavourite(ctx context.Context, owner string, documentID int64) error
	RemoveFavourite(ctx context.Context, owner string, documentID int64) error
}

const (
	browseDefaultLimit  = 32
	browseMaxLimit      = 64
	maxBrowseQueryBytes = 256
)

func knownBrowseKind(s string) bool {
	switch contract.Kind(s) {
	case contract.KindArticle, contract.KindPodcastEpisode, contract.KindVideo,
		contract.KindBook, contract.KindReport, contract.KindDocumentary, contract.KindOther:
		return true
	default:
		return false
	}
}

type browseDocumentJSON struct {
	ID            int64      `json:"id"`
	Title         string     `json:"title"`
	Authors       []string   `json:"authors"`
	Kind          string     `json:"kind"`
	SourceName    string     `json:"source_name"`
	PublishedAt   *time.Time `json:"published_at"`
	DatePrecision string     `json:"date_precision,omitempty"`
	CanonicalURL  string     `json:"canonical_url,omitempty"`
	MediaURL      string     `json:"media_url,omitempty"`
	FavouritedAt  *time.Time `json:"favourited_at,omitempty"`
}

type browseResponse struct {
	Documents []browseDocumentJSON `json:"documents"`
	Total     int64                `json:"total"`
	Page      int                  `json:"page"`
	PerPage   int                  `json:"per_page"`
}

func (h *handler) getDocuments(w http.ResponseWriter, r *http.Request) {
	if h.deps.Documents == nil {
		h.reject(w, http.StatusServiceUnavailable, "documents", "not_configured", "document browsing is not configured")
		return
	}
	q := r.URL.Query()
	page := 1
	if raw := q.Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			h.reject(w, http.StatusBadRequest, "documents", "invalid_page", "page is invalid")
			return
		}
		page = n
	}
	per := browseDefaultLimit
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > browseMaxLimit {
			h.reject(w, http.StatusBadRequest, "documents", "invalid_limit", "limit is out of range")
			return
		}
		per = n
	}
	var kinds []string
	for _, kind := range q["kind"] {
		if !knownBrowseKind(kind) {
			h.reject(w, http.StatusBadRequest, "documents", "invalid_kind", "kind is invalid")
			return
		}
		kinds = append(kinds, kind)
	}
	text := strings.TrimSpace(q.Get("q"))
	if len(text) > maxBrowseQueryBytes {
		h.reject(w, http.StatusBadRequest, "documents", "query_too_long", "query is too long")
		return
	}
	sortKey, ok := parseBrowseSort(w, h, "documents", q.Get("sort"))
	if !ok {
		return
	}
	got, err := h.deps.Documents.ListDocumentsBrowse(r.Context(), store.DocumentBrowseQuery{
		Text: text, Kinds: kinds, Sort: sortKey, Page: page, PerPage: per,
	})
	if err != nil {
		h.writeStoreErr(w, "documents", err)
		return
	}
	writeJSON(w, http.StatusOK, toBrowseResponse(got, page, per))
}

func (h *handler) getFavourites(w http.ResponseWriter, r *http.Request) {
	if h.deps.Documents == nil {
		h.reject(w, http.StatusServiceUnavailable, "favourites", "not_configured", "favourites are not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, http.StatusUnauthorized, "favourites", "unauthorized", "missing identity")
		return
	}
	q := r.URL.Query()
	page := 1
	if raw := q.Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			h.reject(w, http.StatusBadRequest, "favourites", "invalid_page", "page is invalid")
			return
		}
		page = n
	}
	per := browseDefaultLimit
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > browseMaxLimit {
			h.reject(w, http.StatusBadRequest, "favourites", "invalid_limit", "limit is out of range")
			return
		}
		per = n
	}
	sortKey, ok := parseBrowseSort(w, h, "favourites", q.Get("sort"))
	if !ok {
		return
	}
	got, err := h.deps.Documents.ListFavourites(r.Context(), id.Subject, sortKey, page, per)
	if err != nil {
		h.writeStoreErr(w, "favourites", err)
		return
	}
	writeJSON(w, http.StatusOK, toBrowseResponse(got, page, per))
}

func parseBrowseSort(w http.ResponseWriter, h *handler, operation, raw string) (string, bool) {
	switch raw {
	case "", "date_desc", "date_asc", "author", "publication", "title":
		return store.DocumentBrowseSort(raw), true
	default:
		h.reject(w, http.StatusBadRequest, operation, "invalid_sort", "sort is invalid")
		return "", false
	}
}

type favouriteBody struct {
	DocumentID int64 `json:"document_id"`
}

func (h *handler) putFavourite(w http.ResponseWriter, r *http.Request) {
	if h.deps.Documents == nil {
		h.reject(w, http.StatusServiceUnavailable, "favourites", "not_configured", "favourites are not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, http.StatusUnauthorized, "favourites", "unauthorized", "missing identity")
		return
	}
	body, ok := h.decodeFavouriteBody(w, r)
	if !ok {
		return
	}
	if err := h.deps.Documents.AddFavourite(r.Context(), id.Subject, body.DocumentID); err != nil {
		h.writeStoreErr(w, "favourites", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"document_id": body.DocumentID, "favourited": true})
}

func (h *handler) deleteFavouriteByID(w http.ResponseWriter, r *http.Request) {
	if h.deps.Documents == nil {
		h.reject(w, http.StatusServiceUnavailable, "favourites", "not_configured", "favourites are not configured")
		return
	}
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		h.reject(w, http.StatusUnauthorized, "favourites", "unauthorized", "missing identity")
		return
	}
	docID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || docID < 1 {
		h.reject(w, http.StatusBadRequest, "favourites", "invalid_document_id", "document id is invalid")
		return
	}
	if err := h.deps.Documents.RemoveFavourite(r.Context(), id.Subject, docID); err != nil {
		h.writeStoreErr(w, "favourites", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"document_id": docID, "favourited": false})
}

func (h *handler) decodeFavouriteBody(w http.ResponseWriter, r *http.Request) (favouriteBody, bool) {
	var body favouriteBody
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil {
		h.reject(w, http.StatusRequestEntityTooLarge, "favourites", "too_large", "request body too large")
		return favouriteBody{}, false
	}
	if len(raw) == 0 {
		h.reject(w, http.StatusBadRequest, "favourites", "invalid_body", "document_id is required")
		return favouriteBody{}, false
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil || body.DocumentID < 1 {
		h.reject(w, http.StatusBadRequest, "favourites", "invalid_body", "document_id is invalid")
		return favouriteBody{}, false
	}
	return body, true
}

func (h *handler) writeStoreErr(w http.ResponseWriter, operation string, err error) {
	h.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", "internal", "error", err.Error())
	writeAPIError(w, http.StatusInternalServerError, "internal", "internal error")
}

func toBrowseResponse(page store.DocumentBrowsePage, pageNo, per int) browseResponse {
	docs := make([]browseDocumentJSON, 0, len(page.Documents))
	for _, d := range page.Documents {
		docs = append(docs, browseDocumentJSON{
			ID: d.ID, Title: d.Title, Authors: append([]string{}, d.Authors...),
			Kind: string(d.Kind), SourceName: d.SourceName,
			PublishedAt:   d.PublishedAt,
			DatePrecision: string(d.DatePrecision),
			CanonicalURL:  d.CanonicalURL,
			MediaURL:      d.MediaURL,
			FavouritedAt:  d.FavouritedAt,
		})
	}
	return browseResponse{Documents: docs, Total: page.Total, Page: pageNo, PerPage: per}
}
