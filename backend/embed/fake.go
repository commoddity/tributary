package embed

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"strconv"
	"sync"
)

var _ Embedder = (*Fake)(nil)

// Fake is a deterministic Embedder for tests. It hashes the exact string a
// real client would send, so the same text always gives the same vector.
type Fake struct {
	Calls      [][]string
	QueryCalls []string
	Err        error

	instruction string
	mu          sync.Mutex
}

// NewFake returns a Fake that formats queries with instruction.
func NewFake(instruction string) *Fake {
	return &Fake{instruction: instruction}
}

// EmbedDocuments records texts, then returns Err or one hash vector per text.
func (f *Fake) EmbedDocuments(_ context.Context, texts []string) ([][]float32, error) {
	f.mu.Lock()
	f.Calls = append(f.Calls, append([]string(nil), texts...))
	err := f.Err
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		out[i] = hashVector(text)
	}
	return out, nil
}

// EmbedQuery records query, then returns Err or the hash vector of the formatted query.
func (f *Fake) EmbedQuery(_ context.Context, query string) ([]float32, error) {
	f.mu.Lock()
	f.QueryCalls = append(f.QueryCalls, query)
	err := f.Err
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	text, err := FormatQuery(f.instruction, query)
	if err != nil {
		return nil, err
	}
	return hashVector(text), nil
}

func hashVector(text string) []float32 {
	v := make([]float32, Dimensions)
	for i := range v {
		sum := sha256.Sum256([]byte(text + "\n" + strconv.Itoa(i)))
		v[i] = float32(int32(binary.BigEndian.Uint32(sum[:4]))) / float32(math.MaxInt32)
	}
	if err := normalize(v); err != nil {
		panic(err)
	}
	return v
}
