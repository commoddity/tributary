package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHealthProbe(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ok.Close()
	if err := healthProbe(ok.Client(), ok.URL); err != nil {
		t.Fatalf("healthProbe(ok) = %v, want nil", err)
	}

	notReady := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer notReady.Close()
	if err := healthProbe(notReady.Client(), notReady.URL); err == nil {
		t.Fatal("healthProbe(not ready) = nil, want error")
	}
}

func TestRunHealthProbe(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ok.Close()
	tmp := t.TempDir()
	stdout, err := os.Create(filepath.Join(tmp, "out"))
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := os.Create(filepath.Join(tmp, "err"))
	if err != nil {
		t.Fatal(err)
	}
	if code := runHealthProbe([]string{ok.URL}, stdout, stderr); code != 0 {
		t.Fatalf("runHealthProbe(ok) = %d, want 0", code)
	}
}
