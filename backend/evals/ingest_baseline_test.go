package evals

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/corpus"
)

func TestSurveyFixtureBaseline(t *testing.T) {
	cases := []struct {
		file         string
		sections     int
		barePaths    int
		chapters     int
		apparatus    int
		chars        int
		gateFails    bool
		wantShapes   []string
		pagePerFile  float64
		fragmented   bool
		navInSpine   bool
		namedReachOK bool
	}{
		{
			file: "endnotes-tail.epub", sections: 3, barePaths: 0, chapters: 3,
			apparatus: 1, chars: 83, wantShapes: []string{"apparatus"}, namedReachOK: true,
		},
		{
			file: "nav-titles.epub", sections: 2, barePaths: 0, chapters: 2,
			chars: 23, namedReachOK: true,
		},
		{
			file: "ncx-titles.epub", sections: 2, barePaths: 0, chapters: 2,
			chars: 23, namedReachOK: true,
		},
		{
			file: "single-document.epub", sections: 3, barePaths: 0, chapters: 3,
			chars: 1581, namedReachOK: true,
		},
		{
			file: "toc-range.epub", sections: 3, barePaths: 2, chapters: 1,
			chars: 47, gateFails: true, wantShapes: []string{"bare-paths", "bare-labels"},
		},
	}
	for _, tt := range cases {
		t.Run(tt.file, func(t *testing.T) {
			path := filepath.Join("..", "corpus", "testdata", "epubs", tt.file)
			item := corpus.Item{
				Line: 1, Kind: contract.KindBook, Locator: corpus.LocatorFile,
				File: path, Title: tt.file,
			}
			body, err := corpus.Extract(context.Background(), item, corpus.Options{})
			if err != nil {
				t.Fatalf("Extract: %v", err)
			}
			score := ScoreIngest(body)
			if score.Sections != tt.sections {
				t.Errorf("sections = %d, want %d", score.Sections, tt.sections)
			}
			if score.BarePaths != tt.barePaths {
				t.Errorf("bare paths = %d, want %d", score.BarePaths, tt.barePaths)
			}
			if score.ChaptersFound != tt.chapters {
				t.Errorf("chapters = %d, want %d", score.ChaptersFound, tt.chapters)
			}
			if score.Apparatus != tt.apparatus {
				t.Errorf("apparatus = %d, want %d", score.Apparatus, tt.apparatus)
			}
			if score.Chars != tt.chars {
				t.Errorf("chars = %d, want %d", score.Chars, tt.chars)
			}
			if score.NamedReachable != tt.namedReachOK {
				t.Errorf("named reachable = %v, want %v", score.NamedReachable, tt.namedReachOK)
			}
			if score.PagePerFileShare != tt.pagePerFile {
				t.Errorf("page per file = %v, want %v", score.PagePerFileShare, tt.pagePerFile)
			}
			if score.Fragmented != tt.fragmented {
				t.Errorf("fragmented = %v, want %v", score.Fragmented, tt.fragmented)
			}
			if score.NavInSpine != tt.navInSpine {
				t.Errorf("nav in spine = %v, want %v", score.NavInSpine, tt.navInSpine)
			}
			if got := SurveyGateFails(score); got != tt.gateFails {
				t.Errorf("gate fails = %v, want %v", got, tt.gateFails)
			}
			if got := ShapeFlags(score); !slices.Equal(got, tt.wantShapes) {
				t.Errorf("shapes = %v, want %v", got, tt.wantShapes)
			}
		})
	}
}
