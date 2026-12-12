package clarify

import (
	"sort"

	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

// ExpandedHit pairs a search hit with its expanded reading unit.
type ExpandedHit struct {
	Hit  search.Hit
	Unit reading.Unit
}

// Assemble numbers passages in stable chunk-id order.
func Assemble(expanded []ExpandedHit) []Passage {
	if len(expanded) == 0 {
		return nil
	}
	cp := append([]ExpandedHit(nil), expanded...)
	sort.Slice(cp, func(i, j int) bool {
		return primaryChunk(cp[i].Hit) < primaryChunk(cp[j].Hit)
	})
	out := make([]Passage, 0, len(cp))
	for i, e := range cp {
		out = append(out, Passage{
			Number:      i + 1,
			Text:        e.Unit.Text,
			Hit:         e.Hit,
			Unit:        e.Unit,
			DocumentID:  e.Hit.DocumentID,
			Title:       e.Hit.Title,
			Kind:        e.Hit.Kind,
			Source:      e.Hit.Source,
			SourceName:  e.Hit.SourceName,
			SourceURL:   e.Hit.SourceURL,
			Summary:     e.Hit.Summary,
			Authors:     append([]string(nil), e.Hit.Authors...),
			PublishedAt: e.Hit.PublishedAt,
			DeepLink:    e.Hit.DeepLink,
			SourceLink:  e.Hit.SourceLink,
			Locator:     e.Hit.Locator,
			Truncated:   e.Unit.Truncated,
		})
	}
	return out
}

func primaryChunk(h search.Hit) int64 {
	if len(h.ChunkIDs) == 0 {
		return 0
	}
	return h.ChunkIDs[0]
}
