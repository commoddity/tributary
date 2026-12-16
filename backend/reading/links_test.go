package reading_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/reading"
)

func TestLink(t *testing.T) {
	ms := int64(12_500)
	tests := []struct {
		name         string
		in           reading.LinkInput
		wantLink     string
		wantCite     string
		wantSource   string
		wantNoSource bool
	}{
		{
			name: "encodes hyphen comma and ampersand",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "https://example.com/a",
				Passage:      "a-b, c & d",
			},
			wantLink: "https://example.com/a#:~:text=a%2Db%2C%20c%20%26%20d",
		},
		{
			name: "short passage is one term",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "https://example.com/a",
				Passage:      "alpha beta",
			},
			wantLink: "https://example.com/a#:~:text=alpha%20beta",
		},
		{
			name: "long passage is two terms",
			in: reading.LinkInput{
				Kind:         contract.KindOther,
				CanonicalURL: "https://example.com/a#old",
				Passage:      "one two three four five six seven eight nine ten eleven twelve thirteen",
			},
			wantLink: "https://example.com/a#:~:text=one%20two%20three%20four%20five%20six,eight%20nine%20ten%20eleven%20twelve%20thirteen",
		},
		{
			name: "youtube watch uses t",
			in: reading.LinkInput{
				Kind:     contract.KindVideo,
				MediaURL: "https://www.youtube.com/watch?v=abc&t=99",
				StartMs:  &ms,
			},
			wantLink: "https://www.youtube.com/watch?t=12&v=abc",
		},
		{
			name: "youtu.be uses t",
			in: reading.LinkInput{
				Kind:     contract.KindDocumentary,
				MediaURL: "https://youtu.be/abc",
				StartMs:  &ms,
			},
			wantLink: "https://youtu.be/abc?t=12",
		},
		{
			name: "youtube embed uses start",
			in: reading.LinkInput{
				Kind:     contract.KindVideo,
				MediaURL: "https://www.youtube.com/embed/abc?start=99&rel=1",
				StartMs:  &ms,
			},
			wantLink: "https://www.youtube.com/embed/abc?rel=1&start=12",
		},
		{
			name: "vimeo uses hash t",
			in: reading.LinkInput{
				Kind:     contract.KindVideo,
				MediaURL: "https://vimeo.com/123#chapter",
				StartMs:  &ms,
			},
			wantLink: "https://vimeo.com/123#t=12",
		},
		{
			name: "podcast on youtube uses hash t",
			in: reading.LinkInput{
				Kind:     contract.KindPodcastEpisode,
				MediaURL: "https://www.youtube.com/watch?v=abc",
				StartMs:  &ms,
			},
			wantLink: "https://www.youtube.com/watch?v=abc#t=12",
		},
		{
			name: "denied host",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "https://example.com/a",
				Passage:      "alpha",
				DenyHosts:    []string{"example.com"},
			},
			wantLink: "",
		},
		{
			name: "denied subdomain",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "https://files.example.com/a",
				Passage:      "alpha",
				DenyHosts:    []string{"example.com"},
			},
			wantLink: "",
		},
		{
			name: "denied host with a trailing dot",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "https://www.example.com./a",
				Passage:      "alpha",
				DenyHosts:    []string{"example.com"},
			},
			wantLink: "",
		},
		{
			name: "denied host written as unicode and punycode",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "https://xn--e1afmkfd.xn--p1ai/a",
				Passage:      "alpha",
				DenyHosts:    []string{"пример.рф"},
			},
			wantLink: "",
		},
		{
			name: "file url is not a deep link",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "file://localhost/secret",
				Passage:      "alpha",
			},
			wantLink: "",
		},
		{
			name: "javascript url with a host is not a deep link",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "javascript://example.com/%0Aalert(1)",
				Passage:      "alpha",
			},
			wantLink: "",
		},
		{
			name: "host that only shares a suffix still links",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "https://notexample.com/a",
				Passage:      "alpha",
				DenyHosts:    []string{"example.com"},
			},
			wantLink: "https://notexample.com/a#:~:text=alpha",
		},
		{
			name: "book citation and reader path",
			in: reading.LinkInput{
				Kind:         contract.KindBook,
				Title:        "Rivers",
				CanonicalURL: "https://example.com/book",
				DocumentID:   42,
				SectionPath:  []string{"Part I", "Chapter 2"},
				StartChar:    intPtr(10),
				EndChar:      intPtr(80),
				ChunkID:      5,
			},
			wantLink: "/read/42?char_end=80&char_start=10&chunk_id=5&section=Part+I&section=Chapter+2",
			wantCite: "Rivers — Part I > Chapter 2",
		},
		{
			name: "omit reader link",
			in: reading.LinkInput{
				Kind:           contract.KindReport,
				Title:          "Rivers",
				DocumentID:     42,
				SectionPath:    []string{"Part I", "Chapter 2"},
				OmitReaderLink: true,
			},
			wantLink: "",
			wantCite: "Rivers — Part I > Chapter 2",
		},
		{
			name: "article source link equals its deep link",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "https://example.com/b",
				Passage:      "alpha beta",
			},
			wantLink:   "https://example.com/b#:~:text=alpha%20beta",
			wantSource: "https://example.com/b",
		},
		{
			name: "book source link is the downloadable url",
			in: reading.LinkInput{
				Kind:         contract.KindBook,
				Title:        "A Book",
				CanonicalURL: "https://example.com/book.epub",
				DocumentID:   9,
				SectionPath:  []string{"Chapter 1"},
			},
			wantLink:   "/read/9?section=Chapter+1",
			wantCite:   "A Book — Chapter 1",
			wantSource: "https://example.com/book.epub",
		},
		{
			name: "deny-listed host yields no source link",
			in: reading.LinkInput{
				Kind:         contract.KindBook,
				Title:        "A Book",
				CanonicalURL: "https://denied.example/book.epub",
				DocumentID:   9,
				DenyHosts:    []string{"denied.example"},
			},
			wantLink:     "/read/9",
			wantCite:     "A Book",
			wantNoSource: true,
		},
		{
			name: "invalid canonical url",
			in: reading.LinkInput{
				Kind:         contract.KindArticle,
				CanonicalURL: "://bad",
				Passage:      "alpha",
			},
			wantLink: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			links := reading.Link(tt.in)
			if links.DeepLink != tt.wantLink {
				t.Fatalf("link = %q, want %q", links.DeepLink, tt.wantLink)
			}
			if links.Citation != tt.wantCite {
				t.Fatalf("citation = %q, want %q", links.Citation, tt.wantCite)
			}
			if tt.wantSource != "" && links.SourceLink != tt.wantSource {
				t.Fatalf("source link = %q, want %q", links.SourceLink, tt.wantSource)
			}
			if tt.wantNoSource && links.SourceLink != "" {
				t.Fatalf("deny-listed host produced a source link: %s", links.SourceLink)
			}
			if tt.in.Kind == contract.KindBook && strings.Contains(links.DeepLink, "example.com") {
				t.Fatalf("book deep link used the canonical url: %s", links.DeepLink)
			}
		})
	}
}

func TestLocatorFrom(t *testing.T) {
	start, end := 3, 9
	span := reading.Span{SectionPath: []string{"A"}, StartChar: &start, EndChar: &end}
	got := reading.LocatorFrom(7, span)
	if got.DocumentID != 7 || !samePath(got.SectionPath, []string{"A"}) || got.StartChar == nil || *got.StartChar != 3 || *got.EndChar != 9 {
		t.Fatalf("locator = %#v", got)
	}
	if got.StartMs != nil || got.EndMs != nil {
		t.Fatal("text locator has media times")
	}
}

func TestCitation_separatesContainerFromSource(t *testing.T) {
	in := reading.LinkInput{
		Kind: contract.KindBook, Title: "Curriculum", DocumentID: 4,
		SectionPath:    []string{"Stage 2", "Chapter 13"},
		ReproducedWork: "The State and Revolution", ReproducedAuthors: []string{"V. I. Lenin"},
	}
	got := reading.Link(in)
	want := "Curriculum — Stage 2 > Chapter 13 (reproducing The State and Revolution, V. I. Lenin)"
	if got.Citation != want {
		t.Fatalf("citation = %q, want %q", got.Citation, want)
	}
}
