package reading

import (
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/idna"

	"github.com/commoddity/tributary/backend/contract"
)

// Locator is the citation position carried on a unit and a hit.
type Locator struct {
	DocumentID        int64    `json:"document_id"`
	SectionPath       []string `json:"section_path,omitempty"`
	StartMs           *int64   `json:"start_ms,omitempty"`
	EndMs             *int64   `json:"end_ms,omitempty"`
	StartChar         *int     `json:"char_start,omitempty"`
	EndChar           *int     `json:"char_end,omitempty"`
	ReproducedWork    string   `json:"reproduced_work,omitempty"`
	ReproducedAuthors []string `json:"reproduced_authors,omitempty"`
}

type LinkInput struct {
	Kind              contract.Kind
	Title             string
	CanonicalURL      string
	MediaURL          string
	DocumentID        int64
	SectionPath       []string
	Passage           string
	StartChar         *int
	EndChar           *int
	StartMs           *int64
	EndMs             *int64
	ChunkID           int64
	DenyHosts         []string
	OmitReaderLink    bool
	ReproducedWork    string
	ReproducedAuthors []string
}

type Links struct {
	DeepLink   string
	Citation   string
	SourceLink string
}

// Link resolves one citation.
//
// The server, not the UI, decides every outbound link, so the source link is
// resolved here and never assembled from a raw document URL in a view.
func Link(in LinkInput) Links {
	cite := citation(in)
	if in.Kind == contract.KindBook || in.Kind == contract.KindReport {
		deep := readerLink(in)
		if in.OmitReaderLink {
			deep = ""
		}
		return Links{DeepLink: deep, Citation: cite, SourceLink: sourceLink(in)}
	}
	raw, timed := sourceURL(in)
	u, ok := absoluteURL(raw)
	if !ok || hostDenied(u.Hostname(), in.DenyHosts) {
		return Links{Citation: cite}
	}
	if timed {
		deep := withTime(u, in)
		return Links{DeepLink: deep, Citation: cite, SourceLink: u.String()}
	}
	deep := withTextFragment(u, in.Passage)
	return Links{DeepLink: deep, Citation: cite, SourceLink: u.String()}
}

// sourceLink is the outbound link for a kind whose deep link is not the
// original. A deny-listed host yields nothing rather than a blocked URL.
func sourceLink(in LinkInput) string {
	raw, _ := sourceURL(in)
	u, ok := absoluteURL(raw)
	if !ok || hostDenied(u.Hostname(), in.DenyHosts) {
		return ""
	}
	return u.String()
}

// LocatorFrom copies span onto a document id.
func LocatorFrom(documentID int64, span Span) Locator {
	return Locator{
		DocumentID:        documentID,
		SectionPath:       span.SectionPath,
		StartMs:           span.StartMs,
		EndMs:             span.EndMs,
		StartChar:         span.StartChar,
		EndChar:           span.EndChar,
		ReproducedWork:    span.ReproducedWork,
		ReproducedAuthors: span.ReproducedAuthors,
	}
}

func citation(in LinkInput) string {
	if in.Kind != contract.KindBook && in.Kind != contract.KindReport {
		return ""
	}
	line := in.Title
	if len(in.SectionPath) > 0 {
		line += " — " + strings.Join(in.SectionPath, " > ")
	}
	if in.ReproducedWork != "" {
		line += " (reproducing " + in.ReproducedWork
		if len(in.ReproducedAuthors) > 0 {
			line += ", " + strings.Join(in.ReproducedAuthors, ", ")
		}
		line += ")"
	}
	return line
}

func readerLink(in LinkInput) string {
	u := url.URL{Path: "/read/" + strconv.FormatInt(in.DocumentID, 10)}
	q := url.Values{}
	for _, section := range in.SectionPath {
		q.Add("section", section)
	}
	if in.StartChar != nil {
		q.Set("char_start", strconv.Itoa(*in.StartChar))
	}
	if in.EndChar != nil {
		q.Set("char_end", strconv.Itoa(*in.EndChar))
	}
	if in.StartMs != nil {
		q.Set("start_ms", strconv.FormatInt(*in.StartMs, 10))
	}
	if in.EndMs != nil {
		q.Set("end_ms", strconv.FormatInt(*in.EndMs, 10))
	}
	if in.ChunkID > 0 {
		q.Set("chunk_id", strconv.FormatInt(in.ChunkID, 10))
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func sourceURL(in LinkInput) (string, bool) {
	switch in.Kind {
	case contract.KindVideo, contract.KindDocumentary, contract.KindPodcastEpisode:
		if in.MediaURL != "" {
			return in.MediaURL, true
		}
		return in.CanonicalURL, true
	default:
		return in.CanonicalURL, false
	}
}

func absoluteURL(raw string) (*url.URL, bool) {
	if raw == "" {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, false
	}
	if normalizeHost(u.Hostname()) == "" {
		return nil, false
	}
	return u, true
}

func hostDenied(host string, deny []string) bool {
	host = normalizeHost(host)
	if host == "" {
		return false
	}
	for _, entry := range deny {
		entry = normalizeHost(entry)
		if entry == "" {
			continue
		}
		if host == entry || strings.HasSuffix(host, "."+entry) {
			return true
		}
	}
	return false
}

func normalizeHost(host string) string {
	host = strings.TrimRight(host, ".")
	if host == "" {
		return ""
	}
	ascii, err := idna.Lookup.ToASCII(host)
	if err != nil {
		return strings.ToLower(host)
	}
	return strings.ToLower(strings.TrimRight(ascii, "."))
}

func withTime(u *url.URL, in LinkInput) string {
	sec, ok := mediaSeconds(in.StartMs)
	if !ok {
		stripTime(u)
		return u.String()
	}
	if in.Kind != contract.KindPodcastEpisode {
		if param, known := youtubeParam(strings.ToLower(u.Hostname()), u.Path); known {
			q := u.Query()
			q.Del("t")
			q.Del("start")
			q.Set(param, strconv.Itoa(sec))
			u.RawQuery = q.Encode()
			u.Fragment = ""
			u.RawFragment = ""
			return u.String()
		}
	}
	u.Fragment = "t=" + strconv.Itoa(sec)
	u.RawFragment = ""
	return u.String()
}

func stripTime(u *url.URL) {
	u.Fragment = ""
	u.RawFragment = ""
	q := u.Query()
	q.Del("t")
	q.Del("start")
	u.RawQuery = q.Encode()
}

func mediaSeconds(ms *int64) (int, bool) {
	if ms == nil {
		return 0, false
	}
	sec := int(*ms / 1000)
	if sec < 0 {
		sec = 0
	}
	return sec, true
}

func youtubeParam(host, path string) (string, bool) {
	switch host {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com", "youtube-nocookie.com", "www.youtube-nocookie.com":
		if path == "/embed" || strings.HasPrefix(path, "/embed/") {
			return "start", true
		}
		return "t", true
	case "youtu.be":
		return "t", true
	default:
		return "", false
	}
}

func withTextFragment(u *url.URL, passage string) string {
	u.Fragment = ""
	u.RawFragment = ""
	base := u.String()
	frag := textFragment(passage)
	if frag == "" {
		return base
	}
	return base + "#" + frag
}

func textFragment(passage string) string {
	words := strings.Fields(passage)
	if len(words) == 0 {
		return ""
	}
	if len(words) <= 12 {
		plain := strings.Join(words, " ")
		enc := encodeTerm(plain)
		if len(enc) <= 300 || len(words) < 12 {
			return ":~:text=" + enc
		}
	}
	start := strings.Join(words[:6], " ")
	end := strings.Join(words[len(words)-6:], " ")
	return ":~:text=" + encodeTerm(start) + "," + encodeTerm(end)
}

func encodeTerm(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if rawFragmentByte(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hexDigit(c >> 4))
		b.WriteByte(hexDigit(c & 0x0f))
	}
	return b.String()
}

func rawFragmentByte(c byte) bool {
	if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
		return true
	}
	switch c {
	case '!', '$', '\'', '(', ')', '*', '+', '.', '/', ':', ';', '=', '?', '@', '_', '~':
		return true
	default:
		return false
	}
}

func hexDigit(c byte) byte {
	const digits = "0123456789ABCDEF"
	return digits[c]
}
