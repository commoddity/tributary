// The record a clarification leaves in the debug bundle: what it was given, how
// much of it fitted, and which instruction answered. A bundle without this cannot
// tell a follow-up that read four passages from one that read fifty-seven.

package research

import "github.com/commoddity/tributary/backend/clarify"

type clarifyRecord struct {
	Question         string  `json:"question"`
	PromptVersion    string  `json:"prompt_version"`
	Cited            int     `json:"cited"`
	Candidates       int     `json:"candidates"`
	Supplied         int     `json:"supplied"`
	Omitted          int     `json:"omitted"`
	UsedTokens       int     `json:"used_tokens"`
	BudgetTokens     int     `json:"budget_tokens"`
	Keep             int     `json:"search_keep"`
	SuppliedChunkIDs []int64 `json:"supplied_chunk_ids"`
}

func suppliedChunks(passages []clarify.Passage) []int64 {
	out := make([]int64, 0, len(passages))
	for _, p := range passages {
		if id := p.Unit.ChunkID; id != 0 {
			out = append(out, id)
		}
	}
	return out
}
