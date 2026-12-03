// Fakeembed serves a minimal OpenAI-compatible /v1/embeddings endpoint for
// local sample-corpus pushes. It is not part of tributary serve.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
)

const defaultListenAddr = "127.0.0.1:8099"
const dimensions = 1024

var statsMu sync.Mutex
var statsRequests int
var statsInputs int

func main() {
	log.SetOutput(io.Discard)
	addr := os.Getenv("FAKEEMBED_LISTEN")
	if addr == "" {
		addr = defaultListenAddr
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealthz)
	mux.HandleFunc("/stats", handleStats)
	mux.HandleFunc("/v1/embeddings", handleEmbeddings)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	if err := http.Serve(ln, mux); err != nil {
		log.Fatal(err)
	}
}

func resetStats() {
	statsMu.Lock()
	statsRequests = 0
	statsInputs = 0
	statsMu.Unlock()
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	statsMu.Lock()
	out := map[string]int{"requests": statsRequests, "inputs": statsInputs}
	statsMu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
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
	for i, text := range req.Input {
		resp.Data[i] = embedItem{Index: i, Embedding: hashVector(text)}
	}
	statsMu.Lock()
	statsRequests++
	statsInputs += len(req.Input)
	statsMu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func hashVector(text string) []float32 {
	v := make([]float32, dimensions)
	for i := range v {
		sum := sha256.Sum256([]byte(text + "\n" + strconv.Itoa(i)))
		v[i] = float32(int32(binary.BigEndian.Uint32(sum[:4]))) / float32(math.MaxInt32)
	}
	if err := normalize(v); err != nil {
		panic(err)
	}
	return v
}

func normalize(v []float32) error {
	var sum float64
	for _, x := range v {
		f := float64(x)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return errors.New("non-finite")
		}
		sum += f * f
	}
	if sum == 0 {
		return errors.New("zero norm")
	}
	n := math.Sqrt(sum)
	for i := range v {
		v[i] = float32(float64(v[i]) / n)
	}
	return nil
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
