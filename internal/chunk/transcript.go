package chunk

import (
	"fmt"
	"strings"
	"time"

	"github.com/commoddity/tributary/internal/contract"
)

// splitSegments packs whole non-empty segments into windows measured from the
// first segment's start to the last segment's end. A segment longer than the
// window is its own chunk.
func splitSegments(doc contract.Document, window time.Duration) ([]Chunk, error) {
	var kept []int
	for i, s := range doc.Segments {
		if s.Text != "" {
			kept = append(kept, i)
		}
	}
	limit := window.Milliseconds()
	var chunks []Chunk
	for len(kept) > 0 {
		first := doc.Segments[kept[0]]
		n := 1
		for n < len(kept) && doc.Segments[kept[n]].EndMs-first.StartMs <= limit {
			n++
		}
		group := kept[:n]
		kept = kept[n:]
		last := doc.Segments[group[n-1]]
		texts := make([]string, 0, n)
		var words []contract.Word
		for _, i := range group {
			texts = append(texts, doc.Segments[i].Text)
			if w := doc.Segments[i].Words; w != nil {
				if words == nil {
					words = []contract.Word{}
				}
				words = append(words, w...)
			}
		}
		c := Chunk{
			StartMs:      ptr(first.StartMs),
			EndMs:        ptr(last.EndMs),
			SegmentStart: ptr(group[0]),
			SegmentEnd:   ptr(group[n-1] + 1),
			Words:        words,
		}
		hdr := header(doc, clock(first.StartMs)+"\u2013"+clock(last.EndMs))
		if err := finish(&c, len(chunks), hdr, strings.Join(texts, "\n\n")); err != nil {
			return nil, err
		}
		chunks = append(chunks, c)
	}
	return chunks, nil
}

// clock formats milliseconds as hh:mm:ss, truncated toward zero.
func clock(ms int64) string {
	sec := ms / 1000
	return fmt.Sprintf("%02d:%02d:%02d", sec/3600, sec/60%60, sec%60)
}
