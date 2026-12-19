package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/search"
)

func (h *handler) getDocument(w http.ResponseWriter, r *http.Request) {
	id, ok := h.documentID(w, r)
	if !ok {
		return
	}
	if h.deps.Retriever == nil {
		h.reject(w, http.StatusServiceUnavailable, "document", "not_configured", "search is not configured")
		return
	}
	got, err := h.deps.Retriever.Fetch(r.Context(), search.FetchRequest{DocumentID: id, MaxChars: 0})
	if err != nil {
		h.writeErr(w, "document", err)
		return
	}
	doc := got.Document
	topics := make([]topicJSON, 0, len(doc.Topics))
	for _, topic := range doc.Topics {
		topics = append(topics, topicJSON{Slug: topic.Slug, Name: topic.Name, Category: topic.Category})
	}
	sections := make([]documentSectionJSON, 0, len(doc.Sections))
	for _, sec := range doc.Sections {
		sections = append(sections, documentSectionJSON{Ordinal: sec.Ordinal, Path: orEmpty(sec.Path), Title: sec.Title})
	}
	writeJSON(w, http.StatusOK, documentJSON{
		ID: doc.ID, Title: doc.Title, Kind: string(doc.Kind), Authors: orEmpty(doc.Authors),
		Source:      sourceJSON{ID: doc.Source.ID, Name: doc.Source.Name, URL: doc.Source.URL},
		PublishedAt: doc.PublishedAt, DatePrecision: string(doc.DatePrecision), Language: doc.Language, CanonicalURL: doc.CanonicalURL,
		MediaURL: doc.MediaURL, Topics: topics, Sections: sections,
	})
}

func (h *handler) getContent(w http.ResponseWriter, r *http.Request) {
	id, ok := h.documentID(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	var section []string
	filtered := false
	if parts := q["section"]; len(parts) > 0 {
		filtered = true
		if len(parts) > maxSectionValues {
			h.reject(w, http.StatusBadRequest, "content", "invalid_section", "section is invalid")
			return
		}
		total := 0
		for _, raw := range parts {
			if len(raw) > maxSectionBytes {
				h.reject(w, http.StatusBadRequest, "content", "invalid_section", "section is invalid")
				return
			}
			total += len(raw)
			section = append(section, raw)
		}
		if total > maxSectionBytes {
			h.reject(w, http.StatusBadRequest, "content", "invalid_section", "section is invalid")
			return
		}
	}
	offset := 0
	if q.Has("offset") {
		n, err := strconv.Atoi(q.Get("offset"))
		if err != nil || n < 0 {
			h.reject(w, http.StatusBadRequest, "content", "invalid_offset", "offset is invalid")
			return
		}
		offset = n
	}
	maxChars := defaultMaxChars
	if q.Has("max_chars") {
		n, err := strconv.Atoi(q.Get("max_chars"))
		if err != nil || n < 1 || n > maxMaxChars {
			h.reject(w, http.StatusBadRequest, "content", "invalid_max_chars", "max_chars is invalid")
			return
		}
		maxChars = n
	}
	if h.deps.Retriever == nil {
		h.reject(w, http.StatusServiceUnavailable, "content", "not_configured", "search is not configured")
		return
	}
	req := search.FetchRequest{DocumentID: id, Offset: offset, MaxChars: maxChars}
	if filtered {
		req.Section = section
	}
	if q.Has("section_ordinal") {
		n, err := strconv.Atoi(q.Get("section_ordinal"))
		if err != nil || n < 0 {
			h.reject(w, http.StatusBadRequest, "content", "invalid_section", "section is invalid")
			return
		}
		req.SectionOrdinal = &n
	}
	got, err := h.deps.Retriever.Fetch(r.Context(), req)
	if err != nil {
		h.writeErr(w, "content", err)
		return
	}
	shown, err := policy.Present(h.deps.Policy, policy.Passage{
		Text: got.Text, CanonicalURL: got.Document.CanonicalURL, DeepLink: got.DeepLink,
	})
	if err != nil {
		h.reject(w, http.StatusInternalServerError, "content", "internal", "internal error")
		return
	}
	var path *[]string
	if (filtered || req.SectionOrdinal != nil) && got.Section != nil {
		copied := append([]string{}, got.Section...)
		path = &copied
	}
	body := shown.Body()
	pageStarts := rebaseParagraphStarts(got.Text, body, got.ParagraphStarts)
	starts := clipParagraphStarts(pageStarts, len([]rune(body)))
	pageHeadingStarts := rebaseHeadingStarts(got.Text, body, got.HeadingStarts)
	headingStarts := clipHeadingStarts(pageStarts, pageHeadingStarts, len([]rune(body)))
	writeJSON(w, http.StatusOK, contentJSON{
		DocumentID: id, Section: path, Offset: got.Offset, Text: body,
		NextOffset: got.NextOffset, Truncated: shown.Truncated(), DeepLink: shown.DeepLink(),
		SourceLink: got.SourceLink, ParagraphStarts: starts, HeadingStarts: headingStarts,
	})
}

func rebaseParagraphStarts(pageText, body string, starts []int) []int {
	if len(starts) == 0 || body == pageText {
		return starts
	}
	if body == "" {
		return nil
	}
	byteIdx := strings.Index(pageText, body)
	if byteIdx < 0 {
		return nil
	}
	shift := len([]rune(pageText[:byteIdx]))
	bodyLen := len([]rune(body))
	out := make([]int, 0, len(starts))
	for _, n := range starts {
		if n < shift || n >= shift+bodyLen {
			continue
		}
		out = append(out, n-shift)
	}
	if len(out) == 0 || out[0] != 0 {
		out = append([]int{0}, out...)
	}
	return out
}

func rebaseHeadingStarts(pageText, body string, starts []int) []int {
	if len(starts) == 0 || body == pageText {
		return starts
	}
	if body == "" {
		return nil
	}
	byteIdx := strings.Index(pageText, body)
	if byteIdx < 0 {
		return nil
	}
	shift := len([]rune(pageText[:byteIdx]))
	bodyLen := len([]rune(body))
	var out []int
	for _, n := range starts {
		if n < shift || n >= shift+bodyLen {
			continue
		}
		out = append(out, n-shift)
	}
	return out
}

func clipParagraphStarts(starts []int, bodyLen int) *[]int {
	if len(starts) == 0 || bodyLen == 0 {
		return nil
	}
	out := make([]int, 0, len(starts))
	prev := -1
	for _, n := range starts {
		if n < 0 || n >= bodyLen || n <= prev {
			return nil
		}
		prev = n
		out = append(out, n)
	}
	if len(out) < 2 || out[0] != 0 {
		return nil
	}
	return &out
}

func clipHeadingStarts(paragraphStarts, headingStarts []int, bodyLen int) *[]int {
	if len(headingStarts) == 0 || bodyLen == 0 {
		return nil
	}
	valid := map[int]bool{}
	for _, n := range paragraphStarts {
		if n >= 0 && n < bodyLen {
			valid[n] = true
		}
	}
	var out []int
	prev := -1
	for _, n := range headingStarts {
		if n < 0 || n >= bodyLen || n <= prev || !valid[n] {
			continue
		}
		prev = n
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil
	}
	return &out
}

func (h *handler) documentID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.reject(w, http.StatusNotFound, "document", "not_found", "document not found")
		return 0, false
	}
	return id, true
}

type documentJSON struct {
	ID            int64                 `json:"id"`
	Title         string                `json:"title"`
	Kind          string                `json:"kind"`
	Authors       []string              `json:"authors"`
	Source        sourceJSON            `json:"source"`
	PublishedAt   *time.Time            `json:"published_at"`
	DatePrecision string                `json:"date_precision,omitempty"`
	Language      string                `json:"language"`
	CanonicalURL  string                `json:"canonical_url"`
	MediaURL      string                `json:"media_url"`
	Topics        []topicJSON           `json:"topics"`
	Sections      []documentSectionJSON `json:"sections"`
}

type documentSectionJSON struct {
	Ordinal int      `json:"ordinal"`
	Path    []string `json:"path"`
	Title   string   `json:"title"`
}

type contentJSON struct {
	DocumentID      int64     `json:"document_id"`
	Section         *[]string `json:"section"`
	Offset          int       `json:"offset"`
	Text            string    `json:"text"`
	NextOffset      *int      `json:"next_offset,omitempty"`
	Truncated       bool      `json:"truncated"`
	DeepLink        string    `json:"deep_link"`
	SourceLink      string    `json:"source_link,omitempty"`
	ParagraphStarts *[]int    `json:"paragraph_starts,omitempty"`
	HeadingStarts   *[]int    `json:"heading_starts,omitempty"`
}

type topicJSON struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type sourceJSON struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}
