package corpus

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func localFetcher(t *testing.T, deny []string) *Fetcher {
	t.Helper()
	return NewFetcher(FetchOptions{DenyHosts: deny, Timeout: 2 * time.Second})
}

func TestFetchCheckHost(t *testing.T) {
	f := localFetcher(t, []string{"example.org", "files.example"})
	tests := []struct {
		name string
		url  string
		want string // substring of the expected refusal
	}{
		{"ftp scheme", "ftp://example.net/x", "scheme"},
		{"loopback", "http://127.0.0.1/x", "loopback"},
		{"private 10", "http://10.0.0.5/x", "private"},
		{"private 192", "http://192.168.1.1/x", "private"},
		{"link local", "http://169.254.169.254/latest", "private"},
		{"cgnat", "http://100.64.0.1/x", "private"},
		{"denied host", "https://example.org/a", "denied"},
		{"denied subdomain", "https://cdn.files.example/a", "denied"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := f.Get(context.Background(), tt.url, 1024)
			if err == nil {
				t.Fatalf("Get(%q) succeeded, want refusal", tt.url)
			}
			if !strings.Contains(strings.ToLower(err.Error()), tt.want) {
				t.Fatalf("err = %q, want mention of %q", err, tt.want)
			}
		})
	}
}

func TestFetchOversizeBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", 5000)))
	}))
	defer srv.Close()

	// A test server is loopback, so bypass the dial guard and exercise the
	// size bound directly through the reader.
	_, err := readAllLimited(strings.NewReader(strings.Repeat("x", 5000)), 100)
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("readAllLimited err = %v, want an exceeds error", err)
	}
}

func TestFetchCrossHostRedirect(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer target.Close()

	// The redirect target's host differs from the original, which is what the
	// CheckRedirect policy refuses. Construct the policy's inputs directly so
	// the test does not need a public host.
	f := localFetcher(t, nil)
	via := []*http.Request{{URL: mustURL(t, "https://origin.example/a")}}
	req := &http.Request{URL: mustURL(t, target.URL+"/b")}
	if err := f.client.CheckRedirect(req, via); err == nil {
		t.Fatal("want a refusal for a cross-host redirect")
	}
}

func TestFetchErrorStatus(t *testing.T) {
	e := &FetchError{Status: 404, Host: "example.org"}
	if !strings.Contains(e.Error(), "404") {
		t.Fatalf("message = %q", e.Error())
	}
}

func TestBookURLServesAFile(t *testing.T) {
	// A library CDN commonly serves files as application/octet-stream, so a
	// generic type must fall back to the extension. A declared HTML type is a
	// page and must be refused: that is the mistake this guards.
	tests := []struct {
		name   string
		path   string
		ctype  string
		wantOK bool
	}{
		{"epub with epub type", "/b.epub", "application/epub+zip", true},
		{"pdf with pdf type", "/b.pdf", "application/pdf", true},
		{"epub served as octet-stream", "/b.epub", "application/octet-stream", true},
		{"pdf with no type", "/b.pdf", "", true},
		{"epub served as html", "/b.epub", "text/html; charset=utf-8", false},
		{"no extension with html", "/book", "text/html", false},
		{"no extension and no type", "/book", "", false},
		{"catalogue page", "/books/1234", "text/html", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := bookURLServesAFile(tt.path, tt.ctype)
			if tt.wantOK && err != nil {
				t.Fatalf("want accepted, got %v", err)
			}
			if !tt.wantOK && err == nil {
				t.Fatal("want a refusal")
			}
		})
	}
}

func TestSameSite(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"example.org", "example.org", true},
		{"www.example.org", "example.org", true},
		{"example.org", "www.example.org", true},
		{"WWW.Example.ORG", "example.org", true},
		{"example.org", "evil.example.org", false},
		{"example.org", "static.example.org", false},
		{"example.org", "example.com", false},
		{"www.example.org", "static.example.org", false},
	}
	for _, tt := range cases {
		if got := sameSite(tt.a, tt.b); got != tt.want {
			t.Fatalf("sameSite(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestIsPublicIP(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"8.8.8.8", true},
		{"127.0.0.1", false},
		{"10.1.2.3", false},
		{"192.168.0.1", false},
		{"172.16.0.1", false},
		{"169.254.169.254", false},
		{"100.64.0.1", false},
		{"::1", false},
		{"fe80::1", false},
	}
	for _, tt := range tests {
		if got := isPublicIP(parseIP(t, tt.in)); got != tt.want {
			t.Fatalf("isPublicIP(%s) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func parseIP(t *testing.T, s string) net.IP {
	t.Helper()
	ip := net.ParseIP(s)
	if ip == nil {
		t.Fatalf("bad ip %q", s)
	}
	return ip
}

func mustURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
