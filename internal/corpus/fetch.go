package corpus

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// defaultMaxHostFailures is how many transport failures a host may produce
// before its remaining items are skipped for this run.
const defaultMaxHostFailures = 3

// ErrHostSkipped reports that a host failed too often and its items are being
// skipped for the rest of the run.
var ErrHostSkipped = errors.New("host skipped after repeated failures")

// noteFailure counts a transport failure and reports whether the host should now
// be skipped. A 404 or a 5xx is not counted: the host answered, which proves it
// is reachable.
func (f *Fetcher) noteFailure(host string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failures[host]++
	return f.failures[host] >= f.maxFails
}

// noteSuccess clears a host's count, so a transient blip does not accumulate
// toward the skip threshold across an otherwise healthy run.
func (f *Fetcher) noteSuccess(host string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.failures, host)
}

// skipped reports whether a host has already failed too often.
func (f *Fetcher) skipped(host string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.failures[host] >= f.maxFails
}

// redirect may cross. Publishers routinely redirect between an apex domain and
// its `www` host, and refusing that makes an ordinary site unfetchable.
//
// The rule is deliberately narrow: the names must be equal, or differ only by a
// leading `www.`. Anything else is a different site and stays refused, because a
// page must not be able to point the fetch at an arbitrary host.
func sameSite(a, b string) bool {
	a = strings.ToLower(strings.TrimSuffix(a, "."))
	b = strings.ToLower(strings.TrimSuffix(b, "."))
	if a == b {
		return true
	}
	return strings.TrimPrefix(a, "www.") == strings.TrimPrefix(b, "www.")
}

// Fetcher is the guarded HTTP client the importer uses for url locators. Every
// guard here exists because the importer is the one process that talks to the
// open web; the server never fetches.
type Fetcher struct {
	client      *http.Client
	deny        []string
	timeout     time.Duration
	dialTimeout time.Duration
	maxBody     int64
	userAgent   string

	// mu guards failures. A host that keeps failing is skipped for the rest of
	// the run: a dead domain holds many items, and each would otherwise pay a
	// full dial timeout.
	mu       sync.Mutex
	failures map[string]int
	maxFails int
}

// FetchOptions configures a Fetcher.
type FetchOptions struct {
	// DenyHosts is the outbound deny list, already normalised.
	DenyHosts []string
	// Timeout bounds one request end to end.
	Timeout time.Duration
	// MaxBody bounds a response body.
	MaxBody int64
	// DialTimeout bounds the connection alone, separate from Timeout. A dead
	// host never accepts a connection, so this is the number that decides how
	// long a whole import waits on it: the request timeout applies to a live
	// server that is slow to answer, not to one that never answers.
	DialTimeout time.Duration
	// MaxHostFailures is how many consecutive transport failures a host may
	// produce before the rest of its items are skipped for this run. A dead
	// domain would otherwise cost one full dial timeout per item, and a corpus
	// can hold dozens from the same host.
	MaxHostFailures int
}

const (
	defaultFetchTimeout = 30 * time.Second
	defaultDialTimeout  = 8 * time.Second
	defaultMaxBody      = 64 << 20
)

// NewFetcher builds a client that refuses private and loopback addresses, obeys
// the deny list, bounds time and size, and does not follow a redirect off the
// original host.
func NewFetcher(opts FetchOptions) *Fetcher {
	if opts.Timeout <= 0 {
		opts.Timeout = defaultFetchTimeout
	}
	if opts.MaxBody <= 0 {
		opts.MaxBody = defaultMaxBody
	}
	if opts.DialTimeout <= 0 {
		opts.DialTimeout = defaultDialTimeout
	}
	if opts.DialTimeout > opts.Timeout {
		opts.DialTimeout = opts.Timeout
	}
	if opts.MaxHostFailures <= 0 {
		opts.MaxHostFailures = defaultMaxHostFailures
	}
	f := &Fetcher{
		deny:        opts.DenyHosts,
		timeout:     opts.Timeout,
		dialTimeout: opts.DialTimeout,
		maxBody:     opts.MaxBody,
		userAgent:   "tributary-import/1",
		failures:    map[string]int{},
		maxFails:    opts.MaxHostFailures,
	}
	f.client = &http.Client{
		Timeout: opts.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return fmt.Errorf("stopped after 3 redirects")
			}
			if len(via) > 0 && !sameSite(req.URL.Hostname(), via[0].URL.Hostname()) {
				return fmt.Errorf("refusing cross-host redirect to %s", req.URL.Hostname())
			}
			return f.checkHost(req.URL)
		},
		Transport: &http.Transport{
			DialContext:           f.guardedDial,
			TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
			ResponseHeaderTimeout: opts.Timeout,
		},
	}
	return f
}

// Get downloads ref into memory, bounded by limit.
// Get downloads ref into memory, bounded by limit. A redirect that changes host
// is refused: a page is not allowed to move the fetch somewhere else.
func (f *Fetcher) Get(ctx context.Context, ref string, limit int64) ([]byte, error) {
	return f.get(ctx, ref, limit, f.client)
}

// GetBookFile downloads a book's EPUB or PDF, following redirects including
// cross-host ones.
//
// A publisher commonly 302s a book URL to object storage, so refusing the hop
// would make most books unimportable. It is safe here in a way a general page
// fetch is not: the caller has already checked, with BookDownloadURL, that the
// destination serves an EPUB or PDF, and the destination host still has to pass
// the private-address guard.
func (f *Fetcher) GetBookFile(ctx context.Context, ref string, limit int64) ([]byte, error) {
	client := &http.Client{
		Timeout: f.timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("stopped after 5 redirects")
			}
			return f.checkHost(req.URL)
		},
		Transport: f.client.Transport,
	}
	return f.get(ctx, ref, limit, client)
}

// get is the shared download path for both clients.
func (f *Fetcher) get(ctx context.Context, ref string, limit int64, client *http.Client) ([]byte, error) {
	u, err := url.Parse(ref)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}
	if err := f.checkHost(u); err != nil {
		return nil, err
	}
	host := u.Hostname()
	if f.skipped(host) {
		return nil, fmt.Errorf("%w: %s", ErrHostSkipped, host)
	}
	if limit <= 0 || limit > f.maxBody {
		limit = f.maxBody
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", f.userAgent)

	resp, err := client.Do(req)
	if err != nil {
		// A transport failure means the host never answered. Count it so a dead
		// domain costs one dial timeout rather than one per item.
		if f.noteFailure(host) {
			return nil, fmt.Errorf("fetch %s: %w (host will be skipped for the rest of this run)", host, err)
		}
		return nil, fmt.Errorf("fetch %s: %w", host, err)
	}
	f.noteSuccess(host)
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &FetchError{Status: resp.StatusCode, Host: host}
	}
	if resp.ContentLength > limit {
		return nil, fmt.Errorf("%s exceeds %d bytes", host, limit)
	}
	buf, err := readAllLimited(resp.Body, limit)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", host, err)
	}
	// A caching layer can strip Content-Encoding while leaving the body
	// compressed, in which case the transport has already declined to inflate
	// it. Sniffing the container here keeps compressed bytes out of extraction.
	decoded, err := decodeBody(buf, resp.Header.Get("Content-Encoding"))
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", host, err)
	}
	return decoded, nil
}

// FetchError reports a non-2xx response. A 404 during a fetch is a per-item
// failure; it never deletes a stored document.
type FetchError struct {
	Status int
	Host   string
}

func (e *FetchError) Error() string {
	return fmt.Sprintf("fetch %s: status %d", e.Host, e.Status)
}

// checkHost refuses a scheme other than http(s), a denied host, and a literal
// private or loopback address.
func (f *Fetcher) checkHost(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("refusing scheme %q", u.Scheme)
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return fmt.Errorf("refusing url with no host")
	}
	for _, d := range f.deny {
		dn := strings.ToLower(strings.TrimSpace(d))
		if dn == "" {
			continue
		}
		if host == dn || strings.HasSuffix(host, "."+dn) {
			return fmt.Errorf("refusing denied host %s", host)
		}
	}
	if ip := net.ParseIP(host); ip != nil && !isPublicIP(ip) {
		return fmt.Errorf("refusing private or loopback address %s", host)
	}
	return nil
}

// guardedDial resolves the host, refuses a private result, then dials the
// resolved address so the check cannot be bypassed by a second lookup.
func (f *Fetcher) guardedDial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", host, err)
	}
	for _, ip := range ips {
		if !isPublicIP(ip.IP) {
			return nil, fmt.Errorf("refusing private or loopback address for %s", host)
		}
	}
	var lastErr error
	for _, ip := range ips {
		d := net.Dialer{Timeout: f.dialTimeout}
		conn, err := d.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no address for %s", host)
	}
	return nil, lastErr
}

// isPublicIP reports whether ip is routable on the public internet for our
// purposes: not loopback, private, link-local, multicast or unspecified.
func isPublicIP(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return false
	}
	// 100.64.0.0/10 carrier-grade NAT, which IsPrivate does not cover.
	if v4 := ip.To4(); v4 != nil && v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
		return false
	}
	return true
}

// readAllLimited reads r fully, failing if it exceeds limit rather than
// silently truncating.
func readAllLimited(r io.Reader, limit int64) ([]byte, error) {
	buf, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(buf)) > limit {
		return nil, fmt.Errorf("response exceeds %d bytes", limit)
	}
	return buf, nil
}

// BookDownloadURL checks that a book's locator serves a downloadable EPUB or
// PDF. The contract cannot prove this; only a fetch can.
//
// It follows redirects, including cross-host ones, because a book URL on a
// publisher's site commonly 302s to object storage. That is safe in a way a
// general page fetch is not: the response must be an EPUB or PDF before it is
// accepted, so the redirect cannot smuggle an arbitrary page in.
//
// A CDN also commonly serves a file as application/octet-stream, or with no
// type, so a generic type defers to the path's extension.
func (f *Fetcher) BookDownloadURL(ctx context.Context, ref string) error {
	u, err := url.Parse(ref)
	if err != nil {
		return fmt.Errorf("parse url: %w", err)
	}
	if err := f.checkHost(u); err != nil {
		return err
	}

	client := &http.Client{
		Timeout: f.timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("stopped after 5 redirects")
			}
			// The destination must still be http(s) and not a private address.
			return f.checkHost(req.URL)
		},
		Transport: f.client.Transport,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, u.String(), nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", f.userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("check %s: %w", u.Hostname(), err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &FetchError{Status: resp.StatusCode, Host: u.Hostname()}
	}
	// Judge the path actually served, not the one requested.
	servedPath := u.Path
	if resp.Request != nil && resp.Request.URL != nil {
		servedPath = resp.Request.URL.Path
	}
	return bookURLServesAFile(servedPath, resp.Header.Get("Content-Type"))
}

// bookURLServesAFile reports whether a response is an EPUB or PDF.
//
// A CDN commonly serves a file as application/octet-stream, or with no type at
// all, so a generic type defers to the path's extension. A declared type that is
// neither generic nor epub/pdf is a refusal: that is the server saying the URL is
// a page, which is exactly what must not become a book's canonical URL.
func bookURLServesAFile(path, contentType string) error {
	ext := strings.ToLower(filepath.Ext(path))
	isFileExt := ext == ".epub" || ext == ".pdf"
	ct := strings.ToLower(strings.TrimSpace(contentType))

	if strings.Contains(ct, "epub") || strings.Contains(ct, "pdf") {
		return nil
	}
	if isFileExt && genericContentType(ct) {
		return nil
	}
	if !isFileExt && ct == "" {
		return fmt.Errorf("book url has no epub or pdf extension")
	}
	return fmt.Errorf("book url is not an epub or pdf (content type %q)", ct)
}

// genericContentType reports a type that tells us nothing about the payload, so
// the extension is the better evidence.
func genericContentType(ct string) bool {
	if ct == "" {
		return true
	}
	return strings.HasPrefix(ct, "application/octet-stream") ||
		strings.HasPrefix(ct, "binary/")
}
