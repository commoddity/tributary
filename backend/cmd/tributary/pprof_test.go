package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/server"
)

func TestServePprofIsOffByDefault(t *testing.T) {
	enabled, addr, err := parseServeArgs(nil)
	if err != nil {
		t.Fatalf("parseServeArgs: %v", err)
	}
	if enabled {
		t.Fatal("pprof is enabled without the flag")
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Fatalf("default pprof addr = %q, want loopback", addr)
	}
}

func TestServePprofFlagEnables(t *testing.T) {
	enabled, addr, err := parseServeArgs([]string{"serve", "--pprof", "--pprof-addr", "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("parseServeArgs: %v", err)
	}
	if !enabled {
		t.Fatal("--pprof did not enable profiling")
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Fatalf("enabled pprof addr = %q, want loopback", addr)
	}
}

func TestServePprofRejectsMalformedAddr(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := server.StartPprof(ctx, "not-an-addr", logx.NewHandler(discardWriter{}, slog.LevelInfo)); err == nil {
		t.Fatal("malformed pprof addr was accepted")
	}
}

func TestPprofEndpointsAreServedWhenEnabled(t *testing.T) {
	h := httptest.NewServer(server.PprofHandler())
	defer h.Close()
	for _, path := range []string{"/debug/pprof/", "/debug/pprof/goroutine?debug=1", "/debug/pprof/heap"} {
		resp, err := http.Get(h.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status = %d", path, resp.StatusCode)
		}
	}
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }
