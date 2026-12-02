package chunk_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/chunk"
)

var update = flag.Bool("update", false, "rewrite golden files")

type goldenWord struct {
	Text    string `json:"text"`
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
}

type goldenChunk struct {
	Ordinal        int          `json:"ordinal"`
	Header         string       `json:"header"`
	Text           string       `json:"text"`
	SearchText     string       `json:"search_text"`
	TokenCount     int          `json:"token_count"`
	ContentHash    string       `json:"content_hash"`
	ChunkerVersion string       `json:"chunker_version"`
	SectionPath    []string     `json:"section_path"`
	SectionIndex   *int         `json:"section_index"`
	StartChar      *int         `json:"start_char"`
	EndChar        *int         `json:"end_char"`
	StartMs        *int64       `json:"start_ms"`
	EndMs          *int64       `json:"end_ms"`
	SegmentStart   *int         `json:"segment_start"`
	SegmentEnd     *int         `json:"segment_end"`
	Words          []goldenWord `json:"words"`
}

func goldenView(chunks []chunk.Chunk) []goldenChunk {
	out := make([]goldenChunk, len(chunks))
	for i, c := range chunks {
		g := goldenChunk{
			Ordinal: c.Ordinal, Header: c.Header, Text: c.Text, SearchText: c.SearchText,
			TokenCount: c.TokenCount, ContentHash: c.ContentHash, ChunkerVersion: c.ChunkerVersion,
			SectionPath: c.SectionPath, SectionIndex: c.SectionIndex, StartChar: c.StartChar, EndChar: c.EndChar,
			StartMs: c.StartMs, EndMs: c.EndMs, SegmentStart: c.SegmentStart, SegmentEnd: c.SegmentEnd,
		}
		if c.Words != nil {
			g.Words = make([]goldenWord, len(c.Words))
			for j, w := range c.Words {
				g.Words[j] = goldenWord{Text: w.Text, StartMs: w.StartMs, EndMs: w.EndMs}
			}
		}
		out[i] = g
	}
	return out
}

func TestGolden(t *testing.T) {
	inputs := []string{
		filepath.Join("..", "contract", "testdata", "accept", "article.json"),
		filepath.Join("..", "contract", "testdata", "accept", "book.json"),
		filepath.Join("..", "contract", "testdata", "accept", "transcript.json"),
	}
	more, err := filepath.Glob(filepath.Join("testdata", "input", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	inputs = append(inputs, more...)
	for _, in := range inputs {
		name := filepath.Base(in)
		t.Run(strings.TrimSuffix(name, ".json"), func(t *testing.T) {
			chunks, err := chunk.Split(loadDocument(t, in), defaultConfig)
			if err != nil {
				t.Fatalf("Split: %v", err)
			}
			got, err := json.MarshalIndent(goldenView(chunks), "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')
			path := filepath.Join("testdata", "golden", name)
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read golden: %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("%s differs from the chunker output; rerun with -update and review the diff", path)
			}
		})
	}
}
