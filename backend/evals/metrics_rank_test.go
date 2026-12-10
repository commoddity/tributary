package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestScoreQuestions_unresolvedHitsKeepTheirRank is a regression test for a bug
// that made every recall figure too high: a hit outside the gold set has no
// external id, so keying it by the empty string made all such hits one item. The
// ranked list then collapsed and the relevant item appeared to rank higher than
// it really did.
func TestScoreQuestions_unresolvedHitsKeepTheirRank(t *testing.T) {
	questions := []evals.Question{{
		ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral,
		Gold: []evals.GoldItem{{Provider: "sample", ExternalID: "wanted"}},
	}}
	// Three unresolvable hits, then the gold document at rank 4.
	ranked := map[string][]evals.Retrieved{
		"q1": {
			{DocumentID: 11},
			{DocumentID: 12},
			{DocumentID: 13},
			{DocumentID: 14, Provider: "sample", ExternalID: "wanted"},
		},
	}
	score := evals.ScoreQuestions(questions, ranked)

	// The gold item is at rank 4, so MRR is 1/4. If the unresolved hits collapsed
	// into one, the gold item would appear at rank 2 and MRR would read 0.5.
	closeTo(t, "mrr", score.MRR, 0.25)
	// nDCG@10 = (1/log2(5)) / (1/log2(2)) — one relevant item at rank four.
	closeTo(t, "ndcg", score.NDCG, 1.0/2.321928094887362)
}
