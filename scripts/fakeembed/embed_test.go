package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmbeddingsTwoInputs(t *testing.T) {
	body := []byte(`{"model":"fake-sample","input":["one","two"],"encoding_format":"float"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/embeddings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handleEmbeddings(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var out embedResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 2 {
		t.Fatalf("data len = %d, want 2", len(out.Data))
	}
	for i, item := range out.Data {
		if item.Index != i {
			t.Errorf("data[%d].index = %d", i, item.Index)
		}
		if err := vectorOK(item.Embedding); err != nil {
			t.Fatalf("data[%d]: %v", i, err)
		}
	}
}

func vectorsEqual(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestEmbeddingsDistinctInputs(t *testing.T) {
	body := []byte(`{"model":"fake-sample","input":["one","two"],"encoding_format":"float"}`)
	post := func() (embedResponse, int) {
		req := httptest.NewRequest(http.MethodPost, "/v1/embeddings", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleEmbeddings(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
		var out embedResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out, rec.Code
	}
	out, _ := post()
	if len(out.Data) != 2 {
		t.Fatalf("data len = %d, want 2", len(out.Data))
	}
	for i, item := range out.Data {
		if err := vectorOK(item.Embedding); err != nil {
			t.Fatalf("data[%d]: %v", i, err)
		}
	}
	if vectorsEqual(out.Data[0].Embedding, out.Data[1].Embedding) {
		t.Fatal("embeddings for distinct inputs must differ")
	}
	out2, _ := post()
	if !vectorsEqual(out.Data[0].Embedding, out2.Data[0].Embedding) {
		t.Fatal("same input must yield the same vector")
	}
}

func TestStats(t *testing.T) {
	getStats := func() map[string]int {
		req := httptest.NewRequest(http.MethodGet, "/stats", nil)
		rec := httptest.NewRecorder()
		handleStats(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("content-type = %q, want application/json", ct)
		}
		var m map[string]int
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	resetStats()
	m := getStats()
	if m["requests"] != 0 || m["inputs"] != 0 {
		t.Fatalf("initial stats = %+v, want requests=0 inputs=0", m)
	}
	body := []byte(`{"model":"fake-sample","input":["one","two"],"encoding_format":"float"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/embeddings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handleEmbeddings(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("post status = %d", rec.Code)
	}
	m = getStats()
	if m["requests"] != 1 || m["inputs"] != 2 {
		t.Fatalf("after first post = %+v, want requests=1 inputs=2", m)
	}
	bodyOne := []byte(`{"model":"fake-sample","input":["three"],"encoding_format":"float"}`)
	req = httptest.NewRequest(http.MethodPost, "/v1/embeddings", bytes.NewReader(bodyOne))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handleEmbeddings(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("second post status = %d", rec.Code)
	}
	m = getStats()
	if m["requests"] != 2 || m["inputs"] != 3 {
		t.Fatalf("after second post = %+v, want requests=2 inputs=3", m)
	}
	before := getStats()
	if before["requests"] != m["requests"] || before["inputs"] != m["inputs"] {
		t.Fatal("GET must not increment counters")
	}
}

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handleHealthz(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}
