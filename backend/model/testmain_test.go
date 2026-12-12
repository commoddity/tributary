package model_test

import (
	"net"
	"net/http"
	"os"
	"testing"
)

type loopbackOnly struct{ inner http.RoundTripper }

func (l loopbackOnly) RoundTrip(req *http.Request) (*http.Response, error) {
	host := req.URL.Hostname()
	if host == "localhost" {
		return l.inner.RoundTrip(req)
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return l.inner.RoundTrip(req)
	}
	return nil, &nonLoopbackError{url: req.URL.Redacted()}
}

type nonLoopbackError struct{ url string }

func (e *nonLoopbackError) Error() string {
	return "model test reached " + e.url + ": a test may not call a paid endpoint"
}

func TestMain(m *testing.M) {
	http.DefaultTransport = loopbackOnly{inner: http.DefaultTransport}
	os.Exit(m.Run())
}
