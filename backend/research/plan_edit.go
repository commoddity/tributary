package research

import "slices"

func markReaderAdditionsFromStored(stored, incoming Plan) Plan {
	was := make(map[string]bool, len(stored.Concepts))
	for _, concept := range stored.Concepts {
		was[concept.ID] = concept.AddedByReader
	}
	out := incoming
	out.Concepts = slices.Clone(incoming.Concepts)
	for i := range out.Concepts {
		flag, known := was[out.Concepts[i].ID]
		out.Concepts[i].AddedByReader = flag || !known
	}
	return out
}
