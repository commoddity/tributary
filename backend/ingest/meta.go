package ingest

import (
	"maps"
	"slices"
	"time"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
)

func metadataMatches(meta store.DocumentMeta, doc contract.Document) bool {
	if meta.Kind != doc.Kind || meta.Title != doc.Title {
		return false
	}
	if !slices.Equal(meta.Authors, doc.Authors) {
		return false
	}
	if meta.Source.ID != doc.Source.ID || meta.Source.Name != doc.Source.Name || meta.Source.URL != doc.Source.URL {
		return false
	}
	if !optionalTimeEq(meta.PublishedAt, doc.PublishedAt) || !meta.UpdatedAt.Equal(doc.UpdatedAt.UTC()) {
		return false
	}
	if meta.DatePrecision != doc.DatePrecision {
		return false
	}
	if !optionalStringEq(meta.Language, doc.Language) ||
		!optionalStringEq(meta.CanonicalURL, doc.CanonicalURL) ||
		!optionalStringEq(meta.MediaURL, doc.MediaURL) ||
		!optionalIntEq(meta.DurationS, doc.DurationS) ||
		!optionalStringEq(meta.Summary, doc.Summary) {
		return false
	}
	if meta.IsJournalism != doc.IsJournalism {
		return false
	}
	return topicsMatch(meta.Topics, doc.Topics)
}

func optionalTimeEq(a, b *time.Time) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Equal(b.UTC())
}

func optionalStringEq(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func optionalIntEq(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func topicsMatch(a, b []contract.Topic) bool {
	if len(a) != len(b) {
		return false
	}
	ma := make(map[string]contract.Topic, len(a))
	for _, t := range a {
		ma[t.Slug] = t
	}
	mb := make(map[string]contract.Topic, len(b))
	for _, t := range b {
		mb[t.Slug] = t
	}
	return maps.EqualFunc(ma, mb, func(x, y contract.Topic) bool {
		return x.Name == y.Name && x.Category == y.Category
	})
}

func chunkHashes(chunks []store.StoredChunk) []string {
	out := make([]string, len(chunks))
	for i, c := range chunks {
		out[i] = c.ContentHash
	}
	return out
}

func splitHashes(chunks []chunk.Chunk) []string {
	out := make([]string, len(chunks))
	for i, c := range chunks {
		out[i] = c.ContentHash
	}
	return out
}
