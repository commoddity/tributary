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
			Number:            i + 1,
			Text:              e.Unit.Text,
			Hit:               e.Hit,
			Unit:              e.Unit,
			DocumentID:        e.Hit.DocumentID,
			Title:             e.Hit.Title,
			Kind:              e.Hit.Kind,
			Source:            e.Hit.Source,
			SourceName:        e.Hit.SourceName,
			SourceURL:         e.Hit.SourceURL,
			Summary:           e.Hit.Summary,
			Authors:           append([]string(nil), e.Hit.Authors...),
			PublishedAt:       e.Hit.PublishedAt,
			DatePrecision:     e.Hit.DatePrecision,
			DeepLink:          e.Hit.DeepLink,
			SourceLink:        e.Hit.SourceLink,
			Locator:           passageLocator(e),
			Truncated:         e.Unit.Truncated,
			ReproducedWork:    reproducedWork(e),
			ReproducedAuthors: reproducedAuthors(e),
		})
	}
	return out
}

func passageLocator(e ExpandedHit) reading.Locator {
	if e.Unit.Truncated && carriesSpan(e.Unit.Locator) {
		return e.Unit.Locator
	}
	return e.Hit.Locator
}

func carriesSpan(l reading.Locator) bool {
	return l.StartChar != nil || l.StartMs != nil
}

func primaryChunk(h search.Hit) int64 {
	if len(h.ChunkIDs) == 0 {
		return 0
	}
	return h.ChunkIDs[0]
}

func reproducedWork(e ExpandedHit) string {
	if e.Hit.ReproducedWork != "" {
		return e.Hit.ReproducedWork
	}
	if e.Hit.Locator.ReproducedWork != "" {
		return e.Hit.Locator.ReproducedWork
	}
	if e.Unit.Locator.ReproducedWork != "" {
		return e.Unit.Locator.ReproducedWork
	}
	return e.Unit.ReproducedWork
}

func reproducedAuthors(e ExpandedHit) []string {
	for _, authors := range [][]string{
		e.Hit.ReproducedAuthors,
		e.Hit.Locator.ReproducedAuthors,
		e.Unit.Locator.ReproducedAuthors,
		e.Unit.ReproducedAuthors,
	} {
		if len(authors) > 0 {
			return append([]string(nil), authors...)
		}
	}
	return nil
}
