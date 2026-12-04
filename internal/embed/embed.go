// Package embed turns document and query text into L2-normalized
// Qwen3-Embedding-0.6B vectors over an OpenAI-compatible /embeddings
// endpoint, and checks that two endpoints agree before they share an
// embedding set.
package embed

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
)

// Dimensions is the only vector length the schema stores.
const Dimensions = 1024

// Embedder returns one L2-normalized vector per input, in input order.
// Documents are embedded as given; queries are formatted with FormatQuery first.
type Embedder interface {
	EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error)
	EmbedQuery(ctx context.Context, query string) ([]float32, error)
}

// FormatQuery returns the instructed query text: "Instruct: <instruction>\nQuery: <query>".
func FormatQuery(instruction, query string) (string, error) {
	if strings.TrimSpace(instruction) == "" || strings.ContainsAny(instruction, "\r\n") {
		return "", errors.New("embed: invalid query instruction")
	}
	if strings.TrimSpace(query) == "" {
		return "", errors.New("embed: empty query")
	}
	return "Instruct: " + instruction + "\nQuery: " + query, nil
}

var errBadVector = errors.New("embed: vector is zero or not finite")

// errWrongDimensions reports a configured width the schema cannot store. It is
// a startup error, not a response error, because the width is chosen in config.
var errWrongDimensions = fmt.Errorf("embed: dimensions must be %d, the only width the schema stores", Dimensions)

// normalize scales v to unit L2 norm in place.
func normalize(v []float32) error {
	n, err := l2(v)
	if err != nil {
		return err
	}
	for i := range v {
		v[i] = float32(float64(v[i]) / n)
	}
	return nil
}

func l2(v []float32) (float64, error) {
	var sum float64
	for _, x := range v {
		f := float64(x)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, errBadVector
		}
		sum += f * f
	}
	if sum == 0 {
		return 0, errBadVector
	}
	return math.Sqrt(sum), nil
}
