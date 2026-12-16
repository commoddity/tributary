package search

import (
	"errors"
	"fmt"
	"strings"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/reading"
)

var errMissingChunkText = errors.New("missing")

// Assemble copies hits and fills Locator, DeepLink, and Citation.
func Assemble(hits []Hit, rows []store.ChunkText, metas map[int64]store.ReadingDoc, deny []string, omitReader bool) ([]Hit, error) {
	byID := make(map[int64]store.ChunkText, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	out := make([]Hit, len(hits))
	for i, hit := range hits {
		parts := make([]string, len(hit.ChunkIDs))
		for j, id := range hit.ChunkIDs {
			row, ok := byID[id]
			if !ok {
				return nil, fmt.Errorf("search: chunk text: %w", errMissingChunkText)
			}
			parts[j] = row.Text
			if j == 0 {
				if hit.ReproducedWork == "" && row.ReproducedWork != "" {
					hit.ReproducedWork = row.ReproducedWork
					hit.ReproducedAuthors = append([]string(nil), row.ReproducedAuthors...)
				}
			}
		}
		meta, ok := metas[hit.DocumentID]
		if !ok {
			return nil, fmt.Errorf("search: document meta: %w", errMissingChunkText)
		}
		span := hitSpan(hit)
		passage := strings.Join(parts, "\n\n")
		var chunkID int64
		if len(hit.ChunkIDs) > 0 {
			chunkID = hit.ChunkIDs[0]
		}
		span.ReproducedWork = hit.ReproducedWork
		span.ReproducedAuthors = hit.ReproducedAuthors
		links := reading.Link(reading.LinkInput{
			Kind: meta.Kind, Title: meta.Title, CanonicalURL: meta.CanonicalURL, MediaURL: meta.MediaURL,
			DocumentID: hit.DocumentID, SectionPath: span.SectionPath, Passage: passage,
			StartChar: span.StartChar, EndChar: span.EndChar, StartMs: span.StartMs, EndMs: span.EndMs,
			ChunkID: chunkID, DenyHosts: deny, OmitReaderLink: omitReader,
			ReproducedWork: span.ReproducedWork, ReproducedAuthors: span.ReproducedAuthors,
		})
		hit.Title = meta.Title
		hit.Kind = meta.Kind
		hit.Authors = meta.Authors
		hit.SourceName = meta.SourceName
		hit.SourceURL = meta.SourceURL
		hit.Summary = meta.Summary
		hit.PublishedAt = meta.PublishedAt
		hit.DatePrecision = meta.DatePrecision
		hit.CanonicalURL = meta.CanonicalURL
		hit.Passage = passage
		hit.Locator = reading.LocatorFrom(hit.DocumentID, span)
		hit.DeepLink = links.DeepLink
		hit.Citation = links.Citation
		hit.SourceLink = links.SourceLink
		out[i] = hit
	}
	return out, nil
}

func hitSpan(hit Hit) reading.Span {
	var span reading.Span
	if hit.StartMS != nil || hit.EndMS != nil {
		span = reading.Span{StartMs: hit.StartMS, EndMs: hit.EndMS}
	} else {
		span = reading.Span{
			SectionPath: append([]string{}, hit.SectionPath...),
			StartChar:   hit.StartChar,
			EndChar:     hit.EndChar,
		}
	}
	span.ReproducedWork = hit.ReproducedWork
	span.ReproducedAuthors = append([]string(nil), hit.ReproducedAuthors...)
	return span
}
