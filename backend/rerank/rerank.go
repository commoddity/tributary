package rerank

import (
	"context"
	"time"
)

const (
	ProviderNone          = "none"
	ProviderVoyage        = "voyage"
	ProviderDeepInfra     = "deepinfra"
	DefaultModel          = "rerank-3-lite"
	DefaultBaseURL        = "https://api.voyageai.com/v1"
	DefaultTimeout        = 3 * time.Second
	MaxTimeout            = 30 * time.Second
	DefaultMaxDocTokens   = 500
	DefaultMaxQueryTokens = 1000
	MinDocTokens          = 1
	MaxDocTokens          = 2000
	MinQueryTokens        = 1
	MaxQueryTokens        = 4000
	Degraded              = "rerank_degraded"
)

// Candidate is one passage sent to a reranker.
type Candidate struct {
	ChunkID int64
	Text    string
}

// Scored is one candidate's relevance score. The slice stays in input order.
type Scored struct {
	ChunkID int64
	Score   float64
}

// Reranker scores candidates for a query. It does not reorder them.
type Reranker interface {
	Rerank(ctx context.Context, query string, candidates []Candidate) ([]Scored, error)
}
