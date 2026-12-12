// Numbering the passages a judge reads.
package evals

import "sort"

func RenumberPassages(passages []Passage, renumber map[int]int) []Passage {
	if len(renumber) == 0 {
		return passages
	}
	out := make([]Passage, 0, len(renumber))
	for _, p := range passages {
		marker, ok := renumber[p.Number]
		if !ok {
			continue
		}
		p.Number = marker
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}
