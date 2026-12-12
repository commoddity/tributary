package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestScoreQuestions_unresolvedHitsKeepTheirRank(t *testing.T) {
	questions := []evals.Question{{
		ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral,
		Gold: []evals.GoldItem{{Provider: "sample", ExternalID: "wanted"}},
	}}
	ranked := map[string][]evals.Retrieved{
		"q1": {
			{DocumentID: 11},
			{DocumentID: 12},
			{DocumentID: 13},
			{DocumentID: 14, Provider: "sample", ExternalID: "wanted"},
		},
	}
	score := evals.ScoreQuestions(questions, ranked)

	closeTo(t, "mrr", score.MRR, 0.25)
	closeTo(t, "ndcg", score.NDCG, 1.0/2.321928094887362)
}
