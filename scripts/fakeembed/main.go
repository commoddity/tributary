// Fakeembed serves a minimal OpenAI-compatible /v1/embeddings endpoint for
// local sample-corpus pushes. It is not part of tributary serve.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/http"
)

const listenAddr = "127.0.0.1:8099"
const dimensions = 1024
const vecVal = float32(0.01)

func main() {
	log.SetOutput(io.Discard)
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealthz)
	mux.HandleFunc("/v1/embeddings", handleEmbeddings)
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatal(err)
	}
	if err := http.Serve(ln, mux); err != nil {
		log.Fatal(err)
	}
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

type embedRequest struct {
	Model          string   `json:"model"`
	Input          []string `json:"input"`
	EncodingFormat string   `json:"encoding_format"`
}

type embedItem struct {
	Index     int       `json:"index"`
	Embedding []float32 `json:"embedding"`
}

type embedResponse struct {
	Data []embedItem `json:"data"`
}

func handleEmbeddings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req embedRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if len(req.Input) == 0 {
		http.Error(w, "empty input", http.StatusBadRequest)
		return
	}
	resp := embedResponse{Data: make([]embedItem, len(req.Input))}
	for i := range req.Input {
		resp.Data[i] = embedItem{Index: i, Embedding: constantVector()}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func constantVector() []float32 {
	v := make([]float32, dimensions)
	for i := range v {
		v[i] = vecVal
	}
	return v
}

func vectorOK(v []float32) error {
	if len(v) != dimensions {
		return errors.New("wrong length")
	}
	var sum float64
	for _, x := range v {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return errors.New("non-finite")
		}
		sum += float64(x)
	}
	if sum == 0 {
		return errors.New("all zero")
	}
	return nil
}
