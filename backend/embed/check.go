package embed

import (
	"context"
	"errors"
	"fmt"
	"math"
)

// MinCompatibleCosine is the lowest per-pair cosine at which two endpoints may share an embedding set.
const MinCompatibleCosine = 0.99

// Compatible reports whether a minimum pair cosine allows two endpoints to share a set.
func Compatible(minCosine float64) bool {
	return minCosine >= MinCompatibleCosine
}

// Cosine returns the cosine similarity of a and b in float64.
func Cosine(a, b []float32) (float64, error) {
	if len(a) != len(b) {
		return 0, errors.New("embed: vector length mismatch")
	}
	na, err := l2(a)
	if err != nil {
		return 0, err
	}
	nb, err := l2(b)
	if err != nil {
		return 0, err
	}
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	return dot / (na * nb), nil
}

// Check embeds docs (one EmbedDocuments call per side) and each query (EmbedQuery)
// through local and bulk, and returns the minimum cosine over all pairs.
// It does not touch the database.
func Check(ctx context.Context, local, bulk Embedder, docs, queries []string) (float64, error) {
	if len(docs)+len(queries) == 0 {
		return 0, errors.New("embed: check has no texts")
	}
	minCosine := math.Inf(1)
	pair := func(a, b []float32) error {
		c, err := Cosine(a, b)
		if err != nil {
			return err
		}
		minCosine = min(minCosine, c)
		return nil
	}
	if len(docs) > 0 {
		lv, err := local.EmbedDocuments(ctx, docs)
		if err != nil {
			return 0, fmt.Errorf("embed: check local documents: %w", err)
		}
		bv, err := bulk.EmbedDocuments(ctx, docs)
		if err != nil {
			return 0, fmt.Errorf("embed: check bulk documents: %w", err)
		}
		if len(lv) != len(docs) || len(bv) != len(docs) {
			return 0, errors.New("embed: check got the wrong number of vectors")
		}
		for i := range docs {
			if err := pair(lv[i], bv[i]); err != nil {
				return 0, fmt.Errorf("embed: check document %d: %w", i, err)
			}
		}
	}
	for i, q := range queries {
		lv, err := local.EmbedQuery(ctx, q)
		if err != nil {
			return 0, fmt.Errorf("embed: check local query %d: %w", i, err)
		}
		bv, err := bulk.EmbedQuery(ctx, q)
		if err != nil {
			return 0, fmt.Errorf("embed: check bulk query %d: %w", i, err)
		}
		if err := pair(lv, bv); err != nil {
			return 0, fmt.Errorf("embed: check query %d: %w", i, err)
		}
	}
	return minCosine, nil
}
