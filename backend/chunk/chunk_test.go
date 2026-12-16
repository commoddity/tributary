package chunk_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
)

const (
	articleHeader = "article | A Short Article | Ada Lovelace | Example Gazette | 2020-01-02 | "
	bookHeader    = "book | A Sample Book | Ada Lovelace, Grace Hopper | Example Press | 2020-06-15 | Part I > Chapter 1"
)

var (
	defaultConfig = chunk.Config{MaxTokens: 400, Window: 90 * time.Second}
	hexHash       = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func loadDocument(t *testing.T, path string) contract.Document {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc, verr := contract.Validate(raw, 10_000_000)
	if verr != nil {
		t.Fatalf("Validate(%s): %v", path, verr)
	}
	return contract.Normalize(doc)
}

func fixture(t *testing.T, name string) contract.Document {
	t.Helper()
	return loadDocument(t, filepath.Join("..", "contract", "testdata", "accept", name))
}

func split(t *testing.T, doc contract.Document, cfg chunk.Config) []chunk.Chunk {
	t.Helper()
	chunks, err := chunk.Split(doc, cfg)
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	checkChunks(t, chunks, cfg.MaxTokens)
	return chunks
}

func hashOf(header, text string) string {
	sum := sha256.Sum256([]byte(chunk.Version + "\n" + header + "\n" + text))
	return hex.EncodeToString(sum[:])
}

func count(t *testing.T, text string) int {
	t.Helper()
	n, err := chunk.Count(text)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// checkChunks asserts the invariants every chunk holds.
func checkChunks(t *testing.T, chunks []chunk.Chunk, maxTokens int) {
	t.Helper()
	for i, c := range chunks {
		if c.Ordinal != i {
			t.Errorf("chunk %d: Ordinal = %d", i, c.Ordinal)
		}
		if c.ChunkerVersion != chunk.Version {
			t.Errorf("chunk %d: ChunkerVersion = %q", i, c.ChunkerVersion)
		}
		if c.SearchText != c.Header+"\n"+c.Text {
			t.Errorf("chunk %d: SearchText = %q", i, c.SearchText)
		}
		if c.ContentHash != hashOf(c.Header, c.Text) || !hexHash.MatchString(c.ContentHash) {
			t.Errorf("chunk %d: ContentHash = %q", i, c.ContentHash)
		}
		if c.TokenCount != count(t, c.Text) {
			t.Errorf("chunk %d: TokenCount = %d, want Count(Text)", i, c.TokenCount)
		}
		if c.SectionPath != nil && c.TokenCount > maxTokens {
			t.Errorf("chunk %d: TokenCount = %d > %d", i, c.TokenCount, maxTokens)
		}
	}
}

func intIs(p *int, want int) bool { return p != nil && *p == want }

func val[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

// withSections returns the article fixture with one empty-path section per text.
func withSections(t *testing.T, texts ...string) contract.Document {
	t.Helper()
	doc := fixture(t, "article.json")
	doc.Sections = nil
	for _, text := range texts {
		doc.Sections = append(doc.Sections, contract.Section{Path: []string{}, Title: "T", Text: text})
	}
	return contract.Normalize(doc)
}

// grow appends sentence to prefix, separated by a space, until the count
// exceeds limit.
func grow(t *testing.T, prefix, sentence string, limit int) string {
	t.Helper()
	p := prefix
	for p == "" || count(t, p) <= limit {
		if p != "" {
			p += " "
		}
		p += sentence
	}
	return p
}

// paragraph appends sentence until the count is at least 200, stopping
// before it would pass 280.
func paragraph(t *testing.T, sentence string) string {
	t.Helper()
	p := sentence
	for count(t, p) < 200 {
		next := p + " " + sentence
		if count(t, next) > 280 {
			break
		}
		p = next
	}
	return p
}

// checkCover asserts one section's chunks tile it without overlap and
// concatenate to its text.
func checkCover(t *testing.T, chunks []chunk.Chunk, text string) {
	t.Helper()
	joined, at := "", 0
	for i, c := range chunks {
		if !intIs(c.StartChar, at) {
			t.Fatalf("chunk %d starts at %v, want %d", i, val(c.StartChar), at)
		}
		if c.EndChar == nil {
			t.Fatalf("chunk %d has no end offset", i)
		}
		at = *c.EndChar
		joined += c.Text
	}
	if joined != text || at != len([]rune(text)) {
		t.Fatalf("chunks do not cover the section")
	}
}

const transcriptHeader = "podcast_episode | A Sample Episode |  | Example Radio | 2021-03-04 | 00:00:00\u201300:00:02"

func int64Is(p *int64, want int64) bool { return p != nil && *p == want }

// withSegments returns the transcript fixture with the given segments.
func withSegments(t *testing.T, segments ...contract.Segment) contract.Document {
	t.Helper()
	doc := fixture(t, "transcript.json")
	doc.Segments = segments
	return contract.Normalize(doc)
}

func seg(start, end int64, text string) contract.Segment {
	return contract.Segment{StartMs: start, EndMs: end, Text: text}
}

func TestSplitTranscript(t *testing.T) {
	t.Run("fixture is one window", func(t *testing.T) {
		doc := fixture(t, "transcript.json")
		chunks := split(t, doc, defaultConfig)
		if len(chunks) != 1 {
			t.Fatalf("got %d chunks", len(chunks))
		}
		c := chunks[0]
		if c.Header != transcriptHeader || c.Text != "Hello world.\n\nA second line." {
			t.Fatalf("got %q %q", c.Header, c.Text)
		}
		if !int64Is(c.StartMs, 0) || !int64Is(c.EndMs, 2500) || !intIs(c.SegmentStart, 0) || !intIs(c.SegmentEnd, 2) {
			t.Fatalf("locator %v %v %v %v", val(c.StartMs), val(c.EndMs), val(c.SegmentStart), val(c.SegmentEnd))
		}
		want := []contract.Word{{Text: "Hello", StartMs: 0, EndMs: 400}, {Text: "world.", StartMs: 400, EndMs: 900}}
		if !slices.Equal(c.Words, want) {
			t.Fatalf("Words = %+v", c.Words)
		}
		if c.SectionPath != nil || c.SectionIndex != nil || c.StartChar != nil || c.EndChar != nil {
			t.Fatalf("section fields set on a transcript chunk")
		}
		c.Words[0].Text = "changed"
		if doc.Segments[0].Words[0].Text != "Hello" {
			t.Fatalf("chunk words alias the document")
		}
	})
	gap := []contract.Segment{seg(0, 30000, "First."), seg(80000, 100000, "Second.")}
	tests := []struct {
		name     string
		segments []contract.Segment
		window   time.Duration
		spans    [][2]int64
		texts    []string
	}{
		{"gap splits at 90s", gap, 90 * time.Second, [][2]int64{{0, 30000}, {80000, 100000}}, []string{"First.", "Second."}},
		{"gap joins at 120s", gap, 120 * time.Second, [][2]int64{{0, 100000}}, []string{"First.\n\nSecond."}},
		{"long segment stays whole", []contract.Segment{seg(0, 150000, "Long.")}, 90 * time.Second, [][2]int64{{0, 150000}}, []string{"Long."}},
		{"span equal to window joins", []contract.Segment{seg(0, 40000, "A."), seg(40000, 80000, "B.")}, 90 * time.Second, [][2]int64{{0, 80000}}, []string{"A.\n\nB."}},
		{"span over window splits", []contract.Segment{seg(0, 50000, "A."), seg(50000, 100000, "B.")}, 90 * time.Second, [][2]int64{{0, 50000}, {50000, 100000}}, []string{"A.", "B."}},
		{"exact window", []contract.Segment{seg(0, 45000, "A."), seg(45000, 90000, "B.")}, 90 * time.Second, [][2]int64{{0, 90000}}, []string{"A.\n\nB."}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chunks := split(t, withSegments(t, tt.segments...), chunk.Config{MaxTokens: 400, Window: tt.window})
			if len(chunks) != len(tt.spans) {
				t.Fatalf("got %d chunks, want %d", len(chunks), len(tt.spans))
			}
			for i, c := range chunks {
				if !int64Is(c.StartMs, tt.spans[i][0]) || !int64Is(c.EndMs, tt.spans[i][1]) || c.Text != tt.texts[i] {
					t.Fatalf("chunk %d = %v-%v %q", i, val(c.StartMs), val(c.EndMs), c.Text)
				}
			}
		})
	}
	t.Run("missing words stay nil", func(t *testing.T) {
		chunks := split(t, withSegments(t, seg(0, 1000, "No words.")), defaultConfig)
		if len(chunks) != 1 || chunks[0].Words != nil {
			t.Fatalf("got %+v", chunks)
		}
	})
	t.Run("empty segment is not a chunk", func(t *testing.T) {
		chunks := split(t, withSegments(t, seg(0, 1000, "One."), seg(1000, 2000, ""), seg(2000, 3000, "Two.")), defaultConfig)
		if len(chunks) != 1 || chunks[0].Text != "One.\n\nTwo." || !intIs(chunks[0].SegmentStart, 0) || !intIs(chunks[0].SegmentEnd, 3) {
			t.Fatalf("got %+v", chunks)
		}
		only := split(t, withSegments(t, seg(0, 1000, "")), defaultConfig)
		if only != nil {
			t.Fatalf("empty transcript gave %d chunks", len(only))
		}
	})
	t.Run("speaker is not hashed", func(t *testing.T) {
		a, b := "Alice", "Bob"
		first := seg(0, 1000, "Hi.")
		first.Speaker = &a
		second := seg(0, 1000, "Hi.")
		second.Speaker = &b
		x := split(t, withSegments(t, first), defaultConfig)[0]
		y := split(t, withSegments(t, second), defaultConfig)[0]
		if x.ContentHash != y.ContentHash || strings.Contains(x.SearchText, a) || strings.Contains(y.SearchText, b) {
			t.Fatalf("speaker reached the chunk")
		}
	})
	t.Run("kind does not choose the algorithm", func(t *testing.T) {
		podcast := split(t, fixture(t, "transcript.json"), defaultConfig)[0]
		video := fixture(t, "transcript.json")
		video.Kind = contract.KindVideo
		v := split(t, video, defaultConfig)[0]
		if v.Header != "video"+strings.TrimPrefix(podcast.Header, "podcast_episode") || v.Text != podcast.Text || !slices.Equal(v.Words, podcast.Words) ||
			*v.StartMs != *podcast.StartMs || *v.EndMs != *podcast.EndMs || *v.SegmentStart != *podcast.SegmentStart || *v.SegmentEnd != *podcast.SegmentEnd {
			t.Fatalf("video chunk %q differs from podcast", v.Header)
		}
		book := fixture(t, "transcript.json")
		book.Kind = contract.KindBook
		if b := split(t, book, defaultConfig); len(b) != 1 || b[0].StartMs == nil {
			t.Fatalf("book with segments did not use the transcript path")
		}
	})
}

func TestSplitText(t *testing.T) {
	t.Run("short sections stay apart", func(t *testing.T) {
		chunks := split(t, withSections(t, "Hi.", "There."), defaultConfig)
		if len(chunks) != 2 || chunks[0].Text != "Hi." || chunks[1].Text != "There." {
			t.Fatalf("got %+v", chunks)
		}
		if !intIs(chunks[0].EndChar, 3) || !intIs(chunks[1].StartChar, 5) || !intIs(chunks[1].EndChar, 11) {
			t.Fatalf("offsets %v %v %v", val(chunks[0].EndChar), val(chunks[1].StartChar), val(chunks[1].EndChar))
		}
	})
	t.Run("empty section yields no chunk", func(t *testing.T) {
		chunks := split(t, withSections(t, "", "Hi."), defaultConfig)
		if len(chunks) != 1 || chunks[0].Ordinal != 0 || !intIs(chunks[0].SectionIndex, 1) {
			t.Fatalf("got %+v", chunks)
		}
		if !intIs(chunks[0].StartChar, 2) || !intIs(chunks[0].EndChar, 5) {
			t.Fatalf("offsets %v %v", val(chunks[0].StartChar), val(chunks[0].EndChar))
		}
	})
	t.Run("paragraphs pack up to the max", func(t *testing.T) {
		p1 := paragraph(t, "The ship left the harbor.")
		p2 := paragraph(t, "The sea was calm.")
		if count(t, p1+"\n\n"+p2) <= 300 {
			t.Fatalf("joined paragraphs too short")
		}
		cfg := chunk.Config{MaxTokens: 300, Window: 90 * time.Second}
		base := split(t, withSections(t, p1+"\n\n"+p2), cfg)
		if len(base) != 2 || base[0].Text != p1 || base[1].Text != p2 {
			t.Fatalf("got %d chunks", len(base))
		}
		p3 := paragraph(t, "The wind rose.")
		second := split(t, withSections(t, p1+"\n\n"+p3), cfg)
		if len(second) != 2 || second[0].ContentHash != base[0].ContentHash || second[1].ContentHash == base[1].ContentHash {
			t.Fatalf("editing the second paragraph changed the wrong hashes")
		}
		first := split(t, withSections(t, p3+"\n\n"+p2), cfg)
		if len(first) != 2 || first[0].ContentHash == base[0].ContentHash || first[1].ContentHash != base[1].ContentHash {
			t.Fatalf("editing the first paragraph changed the wrong hashes")
		}
		if count(t, p1+"\n\n"+p2) <= 500 {
			wide := split(t, withSections(t, p1+"\n\n"+p2), chunk.Config{MaxTokens: 500, Window: 90 * time.Second})
			if len(wide) != 1 || wide[0].Text != p1+"\n\n"+p2 {
				t.Fatalf("got %d chunks at max 500", len(wide))
			}
		}
	})
	cfg300 := chunk.Config{MaxTokens: 300, Window: 90 * time.Second}
	sentences := []struct {
		name, prefix string
		keep         []string
	}{
		{"abbreviation", "Dr. Smith went home.", []string{"Dr. Smith went home"}},
		{"decimal", "The value is 3.14 exactly.", []string{"3.14"}},
		{"initials", "A. B. Carter wrote it.", []string{"A. B. Carter"}},
	}
	for _, tt := range sentences {
		t.Run("giant paragraph keeps "+tt.name, func(t *testing.T) {
			text := grow(t, tt.prefix, "He left the harbor.", 300)
			chunks := split(t, withSections(t, text), cfg300)
			if len(chunks) < 2 {
				t.Fatalf("got %d chunks", len(chunks))
			}
			checkCover(t, chunks, text)
			for _, want := range tt.keep {
				if !slices.ContainsFunc(chunks, func(c chunk.Chunk) bool { return strings.Contains(c.Text, want) }) {
					t.Fatalf("no chunk contains %q", want)
				}
			}
			for _, c := range chunks {
				if c.Text == "Dr" || c.Text == "Dr." {
					t.Fatalf("split inside an abbreviation")
				}
			}
		})
	}
	for _, tail := range []string{"Dr. Smith went home.", "A. B. Carter wrote it."} {
		t.Run("boundary before "+tail, func(t *testing.T) {
			pad := "He left the harbor."
			for count(t, pad+" "+tail) <= 300 {
				pad += " Yes."
			}
			head := tail[:strings.Index(tail, ".")+1]
			if count(t, pad+" "+head) > 300 {
				t.Fatalf("padding leaves no room for %q", head)
			}
			chunks := split(t, withSections(t, pad+" "+tail), cfg300)
			if len(chunks) != 2 || chunks[1].Text != tail {
				t.Fatalf("got %d chunks, last %q", len(chunks), chunks[len(chunks)-1].Text)
			}
		})
	}
	hard := []struct{ name, text string }{
		{"words without a period", grow(t, "", "word", 400)},
		{"one long token run", strings.Repeat("a", 3300)},
	}
	for _, tt := range hard {
		t.Run("hard split "+tt.name, func(t *testing.T) {
			if count(t, tt.text) <= 400 {
				t.Fatalf("input too short")
			}
			chunks := split(t, withSections(t, tt.text), defaultConfig)
			if len(chunks) < 2 {
				t.Fatalf("got %d chunks", len(chunks))
			}
			checkCover(t, chunks, tt.text)
		})
	}
	t.Run("kind does not choose the algorithm", func(t *testing.T) {
		book := split(t, fixture(t, "book.json"), defaultConfig)
		report := fixture(t, "book.json")
		report.Kind = contract.KindReport
		got := split(t, report, defaultConfig)
		if len(got) != len(book) || !strings.HasPrefix(got[0].Header, "report | ") {
			t.Fatalf("report chunks %+v", got)
		}
		for i := range got {
			if got[i].Text != book[i].Text || *got[i].StartChar != *book[i].StartChar || *got[i].EndChar != *book[i].EndChar {
				t.Fatalf("report chunk %d differs from book", i)
			}
		}
		podcast := fixture(t, "book.json")
		podcast.Kind = contract.KindPodcastEpisode
		if got := split(t, podcast, defaultConfig); len(got) != 2 || got[0].StartChar == nil {
			t.Fatalf("podcast with sections did not use the text path")
		}
	})
	t.Run("header inputs", func(t *testing.T) {
		base := split(t, fixture(t, "book.json"), defaultConfig)[0]
		clock := fixture(t, "book.json")
		at := time.Date(2020, 6, 15, 1, 0, 0, 0, time.UTC)
		clock.PublishedAt = &at
		id := fixture(t, "book.json")
		id.Source.ID = "other-id"
		name := fixture(t, "book.json")
		name.Source.Name = "Other Press"
		if c := split(t, clock, defaultConfig)[0]; c.Header != base.Header {
			t.Errorf("clock time changed the header: %q", c.Header)
		}
		if c := split(t, id, defaultConfig)[0]; c.Header != base.Header || c.ContentHash != base.ContentHash {
			t.Errorf("source id changed the chunk")
		}
		if c := split(t, name, defaultConfig)[0]; c.Header == base.Header {
			t.Errorf("source name did not change the header")
		}
	})
	t.Run("errors", func(t *testing.T) {
		both := fixture(t, "book.json")
		both.Segments = fixture(t, "transcript.json").Segments
		tests := []struct {
			name string
			doc  contract.Document
			cfg  chunk.Config
			want string
		}{
			{"both content", both, defaultConfig, "chunk: document has both sections and segments"},
			{"max tokens", fixture(t, "book.json"), chunk.Config{MaxTokens: 299, Window: 90 * time.Second}, "chunk: invalid max tokens"},
			{"max tokens above", fixture(t, "book.json"), chunk.Config{MaxTokens: 501, Window: 90 * time.Second}, "chunk: invalid max tokens"},
			{"window", fixture(t, "book.json"), chunk.Config{MaxTokens: 400, Window: 59 * time.Second}, "chunk: invalid window"},
			{"window above", fixture(t, "book.json"), chunk.Config{MaxTokens: 400, Window: 121 * time.Second}, "chunk: invalid window"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				chunks, err := chunk.Split(tt.doc, tt.cfg)
				if err == nil || err.Error() != tt.want || chunks != nil {
					t.Errorf("err = %v, chunks = %d", err, len(chunks))
				}
			})
		}
	})
	t.Run("no content", func(t *testing.T) {
		doc := fixture(t, "book.json")
		doc.Sections = nil
		if chunks, err := chunk.Split(doc, defaultConfig); chunks != nil || err != nil {
			t.Fatalf("got %d chunks, err %v", len(chunks), err)
		}
	})
}

// A PDF leaves page numbers and footnote markers as their own paragraphs. Each
// would consume an embedding and answer nothing, so a chunk with no readable word
// is dropped while a real short phrase is kept.
func TestSplitDropsArtifactChunks(t *testing.T) {
	cases := []struct {
		name string
		text string
		want int
	}{
		{"page number", "143", 0},
		{"page number with space", "  140  ", 0},
		{"footnote marker only", "14", 0},
		{"roman numeral", "xiv", 1},
		{"ibid", "14 Ibid .", 1},
		{"short greeting", "Hi.", 1},
		{"prose", "A real sentence with words in it.", 1},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			chunks := split(t, withSections(t, tt.text), defaultConfig)
			if len(chunks) != tt.want {
				t.Fatalf("got %d chunk(s), want %d", len(chunks), tt.want)
			}
		})
	}
}

func TestSplitArticle(t *testing.T) {
	doc := fixture(t, "article.json")
	chunks := split(t, doc, defaultConfig)
	if len(chunks) != 1 {
		t.Fatalf("got %d chunks, want 1", len(chunks))
	}
	c := chunks[0]
	if c.Header != articleHeader {
		t.Errorf("Header = %q", c.Header)
	}
	if c.Text != "Hello world.\n\nSecond paragraph." {
		t.Errorf("Text = %q", c.Text)
	}
	if c.SectionPath == nil || len(c.SectionPath) != 0 {
		t.Errorf("SectionPath = %#v, want empty non-nil", c.SectionPath)
	}
	if !intIs(c.SectionIndex, 0) || !intIs(c.StartChar, 0) || !intIs(c.EndChar, 31) {
		t.Errorf("locator = %v %v %v", c.SectionIndex, c.StartChar, c.EndChar)
	}
	if c.StartMs != nil || c.EndMs != nil || c.SegmentStart != nil || c.SegmentEnd != nil || c.Words != nil {
		t.Errorf("transcript fields set on a text chunk: %+v", c)
	}
	again := split(t, doc, defaultConfig)
	if again[0].ContentHash != c.ContentHash {
		t.Errorf("hash changed between runs")
	}
}

func TestSplitKeepsArticleWhoseTitleEndsInNotes(t *testing.T) {
	doc := fixture(t, "article.json")
	doc.Sections = []contract.Section{{
		Path:  []string{"A Long Investigation Into Municipal Water Contracts, And Other Notes"},
		Title: "A Long Investigation Into Municipal Water Contracts, And Other Notes",
		Text:  strings.Repeat("A full paragraph of the article's prose that must survive splitting. ", 5),
	}}
	chunks := split(t, contract.Normalize(doc), defaultConfig)
	if len(chunks) == 0 {
		t.Fatal("an article whose title ends in Notes was dropped by the apparatus filter")
	}
}

func TestSplitBook(t *testing.T) {
	doc := fixture(t, "book.json")
	chunks := split(t, doc, defaultConfig)
	if len(chunks) != 2 {
		t.Fatalf("got %d chunks, want 2", len(chunks))
	}
	want := []struct {
		header, text string
		path         []string
		start, end   int
	}{
		{bookHeader, "The ship left the harbor.", []string{"Part I", "Chapter 1"}, 0, 25},
		{bookHeader[:len(bookHeader)-1] + "2", "The sea was calm.", []string{"Part I", "Chapter 2"}, 27, 44},
	}
	for i, w := range want {
		c := chunks[i]
		if c.Header != w.header || c.Text != w.text || !slices.Equal(c.SectionPath, w.path) {
			t.Errorf("chunk %d = %q %q %v", i, c.Header, c.Text, c.SectionPath)
		}
		if !intIs(c.SectionIndex, i) || !intIs(c.StartChar, w.start) || !intIs(c.EndChar, w.end) {
			t.Errorf("chunk %d locator = %v %v %v", i, c.SectionIndex, c.StartChar, c.EndChar)
		}
	}
	chunks[0].SectionPath[0] = "changed"
	if doc.Sections[0].Path[0] != "Part I" {
		t.Errorf("chunk path aliases the document path")
	}
}

func TestSplitCarriesSectionAttribution(t *testing.T) {
	doc := fixture(t, "book.json")
	doc.Sections[0].Attribution = &contract.Attribution{Work: "Harbor Notes", Authors: []string{"A. Writer"}}
	chunks := split(t, doc, defaultConfig)
	if len(chunks) != 2 {
		t.Fatalf("got %d chunks, want 2", len(chunks))
	}
	if chunks[0].ReproducedWork != "Harbor Notes" || !slices.Equal(chunks[0].ReproducedAuthors, []string{"A. Writer"}) {
		t.Fatalf("chunk 0 attribution = %q %v", chunks[0].ReproducedWork, chunks[0].ReproducedAuthors)
	}
	if chunks[1].ReproducedWork != "" || len(chunks[1].ReproducedAuthors) != 0 {
		t.Fatalf("chunk 1 attribution = %q %v, want none", chunks[1].ReproducedWork, chunks[1].ReproducedAuthors)
	}
	chunks[0].ReproducedAuthors[0] = "changed"
	if doc.Sections[0].Attribution.Authors[0] != "A. Writer" {
		t.Fatal("chunk authors alias the document attribution")
	}
}

func TestSplitLongChaptersStayApart(t *testing.T) {
	harbor := grow(t, "", "The harbor bell rang.", 400)
	mountain := grow(t, "", "The mountain road climbed.", 400)
	if count(t, harbor) <= 400 || count(t, mountain) <= 400 {
		t.Fatalf("chapters are not over the token max")
	}
	doc := fixture(t, "book.json")
	doc.Sections = []contract.Section{
		{Path: []string{"Part I", "Chapter 1"}, Title: "Departure", Text: harbor},
		{Path: []string{"Part I", "Chapter 2"}, Title: "The climb", Text: mountain},
	}
	doc = contract.Normalize(doc)
	chunks := split(t, doc, defaultConfig)
	if len(chunks) < 4 {
		t.Fatalf("got %d chunks, want each chapter split", len(chunks))
	}
	saw := [2]int{}
	for _, c := range chunks {
		switch {
		case strings.Contains(c.Text, "harbor") && !strings.Contains(c.Text, "mountain"):
			saw[0]++
		case strings.Contains(c.Text, "mountain") && !strings.Contains(c.Text, "harbor"):
			saw[1]++
		default:
			t.Fatalf("chunk crosses chapters: %q", c.Text)
		}
		if c.TokenCount > 400 {
			t.Fatalf("token count %d exceeds 400", c.TokenCount)
		}
	}
	if saw[0] < 2 || saw[1] < 2 {
		t.Fatalf("chapter chunk counts = %v", saw)
	}
	assertSectionTiles(t, doc, chunks)
}

func assertSectionTiles(t *testing.T, doc contract.Document, chunks []chunk.Chunk) {
	t.Helper()
	grouped := map[int][]chunk.Chunk{}
	for _, c := range chunks {
		if c.SectionIndex == nil || c.StartChar == nil || c.EndChar == nil {
			t.Fatal("text chunk missing a section locator")
		}
		idx := *c.SectionIndex
		if idx < 0 || idx >= len(doc.Sections) {
			t.Fatalf("section index %d", idx)
		}
		sec := doc.Sections[idx]
		if *c.StartChar < sec.StartChar || *c.EndChar > sec.EndChar {
			t.Fatalf("chunk %d range %d-%d outside section %d-%d", c.Ordinal, *c.StartChar, *c.EndChar, sec.StartChar, sec.EndChar)
		}
		runes := []rune(sec.Text)
		a, b := *c.StartChar-sec.StartChar, *c.EndChar-sec.StartChar
		if a < 0 || b > len(runes) || string(runes[a:b]) != c.Text {
			t.Fatalf("chunk %d text is not that section slice", c.Ordinal)
		}
		grouped[idx] = append(grouped[idx], c)
	}
	for i, sec := range doc.Sections {
		cs := grouped[i]
		if sec.Text == "" {
			if len(cs) != 0 {
				t.Fatalf("empty section %d produced a chunk", i)
			}
			continue
		}
		if len(cs) == 0 || *cs[0].StartChar != sec.StartChar || *cs[len(cs)-1].EndChar != sec.EndChar {
			t.Fatalf("section %d is not fully tiled", i)
		}
		prev := sec.StartChar
		runes := []rune(sec.Text)
		for _, c := range cs {
			if *c.StartChar < prev {
				t.Fatalf("section %d chunks overlap", i)
			}
			if *c.StartChar > prev {
				gap := string(runes[prev-sec.StartChar : *c.StartChar-sec.StartChar])
				if strings.Trim(gap, "\n") != "" {
					t.Fatalf("section %d left %q uncovered", i, gap)
				}
			}
			prev = *c.EndChar
		}
	}
}
