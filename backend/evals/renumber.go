// Numbering the passages a judge reads.
//
// An answer's citation markers are dense and in reading order: the first passage the
// answer cites is [1], whether or not it was the model's slot 1. The model's own slot
// numbers are an internal vocabulary the reader never sees.
//
// That is right for a reader and wrong for a judge, unless the judge is given the
// numbering the answer used. Without it a judge reads the answer's "[1]" beside the
// model's slot-1 passage, attributes the claim to the wrong source, and reports an
// unfaithful answer that was in fact faithful. Measured on a 40-question set: 22 of 27
// faithfulness failures were potentially this artefact rather than a real defect.
package evals

import "sort"

// RenumberPassages returns the passages the answer actually cites, numbered as the
// answer numbers them and in the order it cites them.
//
// renumber maps a model slot to an answer marker. When it is empty the passages are
// returned unchanged, because a caller with no renumbering information is not
// describing a renumbered answer.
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
