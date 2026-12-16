package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/commoddity/tributary/backend/contract"
)

const maxBytes = 10000000

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", path))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// edit decodes a fixture, applies change, and re-encodes it.
func edit(t *testing.T, path string, change func(map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(readFixture(t, path), &doc); err != nil {
		t.Fatal(err)
	}
	change(doc)
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func codes(err *contract.Error) []contract.Code {
	if err == nil {
		return nil
	}
	out := make([]contract.Code, 0, len(err.Violations))
	for _, v := range err.Violations {
		out = append(out, v.Code)
	}
	return out
}

func TestValidateAccept(t *testing.T) {
	tests := []struct {
		file  string
		check func(t *testing.T, doc contract.Document)
	}{
		{
			file: "article.json",
			check: func(t *testing.T, doc contract.Document) {
				if want := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC); !doc.PublishedAt.Equal(want) || doc.PublishedAt.Location() != time.UTC {
					t.Fatalf("PublishedAt = %v, want %v", doc.PublishedAt, want)
				}
				if doc.CanonicalURL == nil || *doc.CanonicalURL == "" || doc.MediaURL != nil || doc.DurationS != nil {
					t.Fatalf("nullable fields = %v %v %v, want nil", doc.CanonicalURL, doc.MediaURL, doc.DurationS)
				}
				if len(doc.Sections) != 1 || doc.Segments != nil {
					t.Fatalf("sections %d, segments %v", len(doc.Sections), doc.Segments)
				}
				if len(doc.Sections[0].Path) != 0 {
					t.Fatalf("path = %v, want empty", doc.Sections[0].Path)
				}
				if doc.Kind != contract.KindArticle || doc.Source.URL != "https://example.com/gazette" {
					t.Fatalf("kind %q source %+v", doc.Kind, doc.Source)
				}
			},
		},
		{
			file: "book-provenance.json",
			check: func(t *testing.T, doc contract.Document) {
				if doc.Translator == nil || *doc.Translator != "C. Translator" {
					t.Fatalf("Translator = %v", doc.Translator)
				}
				if doc.Edition == nil || *doc.Edition != "2nd revised" {
					t.Fatalf("Edition = %v", doc.Edition)
				}
			},
		},
		{
			file: "book.json",
			check: func(t *testing.T, doc contract.Document) {
				if len(doc.Sections) != 2 || doc.Segments != nil {
					t.Fatalf("sections %d, segments %v", len(doc.Sections), doc.Segments)
				}
				if doc.Language == nil || *doc.Language != "en-US" {
					t.Fatalf("Language = %v, want en-US", doc.Language)
				}
				if len(doc.Topics) != 1 || doc.Topics[0] != (contract.Topic{Slug: "navigation", Name: "Navigation", Category: "Science"}) {
					t.Fatalf("Topics = %+v", doc.Topics)
				}
				if !slices.Equal(doc.Authors, []string{"Ada Lovelace", "Grace Hopper"}) {
					t.Fatalf("Authors = %v", doc.Authors)
				}
				if !slices.Equal(doc.Sections[1].Path, []string{"Part I", "Chapter 2"}) {
					t.Fatalf("Path = %v", doc.Sections[1].Path)
				}
			},
		},
		{
			file: "transcript.json",
			check: func(t *testing.T, doc contract.Document) {
				if len(doc.Segments) != 2 || doc.Sections != nil {
					t.Fatalf("segments %d, sections %v", len(doc.Segments), doc.Sections)
				}
				first, second := doc.Segments[0], doc.Segments[1]
				if first.Speaker == nil || *first.Speaker != "Narrator" || second.Speaker != nil {
					t.Fatalf("speakers %v %v", first.Speaker, second.Speaker)
				}
				if len(first.Words) != 2 || first.Words[1] != (contract.Word{Text: "world.", StartMs: 400, EndMs: 900}) {
					t.Fatalf("Words = %+v", first.Words)
				}
				if second.Words != nil || second.StartMs != 1500 || second.EndMs != 2500 {
					t.Fatalf("second = %+v", second)
				}
				if doc.DurationS == nil || *doc.DurationS != 5 {
					t.Fatalf("DurationS = %v", doc.DurationS)
				}
				if want := time.Date(2021, 3, 4, 16, 0, 0, 500000000, time.UTC); !doc.UpdatedAt.Equal(want) {
					t.Fatalf("UpdatedAt = %v, want %v", doc.UpdatedAt, want)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			doc, err := contract.Validate(readFixture(t, filepath.Join("accept", tt.file)), maxBytes)
			if err != nil {
				t.Fatalf("Validate: %v", err)
			}
			tt.check(t, doc)
		})
	}
}

func TestValidateRejectFixtures(t *testing.T) {
	tests := []struct {
		file string
		code contract.Code
		path string
	}{
		{file: "missing-title.json", code: contract.CodeRequired, path: "/title"},
		{file: "bad-kind.json", code: contract.CodeInvalidEnum, path: "/kind"},
		{file: "both-content.json", code: contract.CodeBothContent},
		{file: "neither-content.json", code: contract.CodeEmptyContent},
		{file: "unknown-field.json", code: contract.CodeUnknownField, path: "/extra"},
		{file: "bad-time.json", code: contract.CodeInvalidTime, path: "/published_at"},
		{file: "bad-url.json", code: contract.CodeInvalidURL, path: "/source/url"},
		{file: "empty-sections.json", code: contract.CodeEmptyContent, path: "/sections"},
		{file: "empty-text.json", code: contract.CodeEmptyContent, path: "/sections"},
		{file: "negative-duration.json", code: contract.CodeInvalidValue, path: "/duration_s"},
		{file: "bad-language.json", code: contract.CodeInvalidLanguage, path: "/language"},
		{file: "bad-provider.json", code: contract.CodeInvalidValue, path: "/provider"},
		{file: "nested-unknown.json", code: contract.CodeUnknownField, path: "/source/extra"},
		{file: "missing-canonical-url.json", code: contract.CodeRequired, path: "/canonical_url"},
		{file: "provenance-on-article.json", code: contract.CodeInvalidValue, path: "/translator"},
		{file: "missing-attribution-work.json", code: contract.CodeRequired, path: "/sections/0/attribution/work"},
		{file: "attribution-unknown-field.json", code: contract.CodeUnknownField, path: "/sections/0/attribution/extra"},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			_, err := contract.Validate(readFixture(t, filepath.Join("reject", tt.file)), maxBytes)
			if got := codes(err); !slices.Equal(got, []contract.Code{tt.code}) {
				t.Fatalf("codes = %v, want [%s]", got, tt.code)
			}
			v := err.Violations[0]
			if v.Path != tt.path || v.Message == "" {
				t.Fatalf("violation = %+v, want path %q and a message", v, tt.path)
			}
		})
	}
}

func TestValidateReject(t *testing.T) {
	article := "accept/article.json"
	transcript := "accept/transcript.json"
	segments := func(spans ...[2]int) func(map[string]any) {
		return func(doc map[string]any) {
			list := []any{}
			for _, s := range spans {
				list = append(list, map[string]any{"start_ms": s[0], "end_ms": s[1], "text": "Some words."})
			}
			doc["segments"] = list
		}
	}
	tests := []struct {
		name     string
		raw      func(t *testing.T) []byte
		maxBytes *int
		want     []contract.Code
	}{
		{name: "too large", raw: func(t *testing.T) []byte { return readFixture(t, article) }, maxBytes: limit(16), want: []contract.Code{contract.CodeTooLarge}},
		{name: "bad utf-8", raw: func(*testing.T) []byte { return []byte{'{', '"', 0xff, '"', ':', '1', '}'} }, want: []contract.Code{contract.CodeInvalidUTF8}},
		{name: "broken json", raw: func(*testing.T) []byte { return []byte("{") }, want: []contract.Code{contract.CodeInvalidJSON}},
		{name: "top-level array", raw: func(*testing.T) []byte { return []byte("[]") }, want: []contract.Code{contract.CodeInvalidJSON}},
		{name: "top-level null", raw: func(*testing.T) []byte { return []byte("null") }, want: []contract.Code{contract.CodeInvalidJSON}},
		{name: "second value", raw: func(*testing.T) []byte { return []byte("{} {}") }, want: []contract.Code{contract.CodeInvalidJSON}},
		{name: "limit", raw: func(t *testing.T) []byte { return readFixture(t, article) }, maxBytes: limit(-1), want: []contract.Code{contract.CodeInvalidLimit}},
		{name: "zero limit", raw: func(t *testing.T) []byte { return readFixture(t, article) }, maxBytes: limit(0), want: []contract.Code{contract.CodeInvalidLimit}},
		{name: "overlap", raw: func(t *testing.T) []byte { return edit(t, transcript, segments([2]int{0, 1000}, [2]int{500, 1500})) }, want: []contract.Code{contract.CodeInvalidSegment}},
		{name: "zero length", raw: func(t *testing.T) []byte { return edit(t, transcript, segments([2]int{5, 5})) }, want: []contract.Code{contract.CodeInvalidSegment}},
		{
			name: "word outside",
			raw: func(t *testing.T) []byte {
				return edit(t, transcript, func(doc map[string]any) {
					seg := doc["segments"].([]any)[0].(map[string]any)
					seg["words"].([]any)[1].(map[string]any)["end_ms"] = 1200
				})
			},
			want: []contract.Code{contract.CodeInvalidSegment},
		},
		{
			name: "empty words",
			raw: func(t *testing.T) []byte {
				return edit(t, transcript, func(doc map[string]any) { doc["segments"].([]any)[0].(map[string]any)["words"] = []any{} })
			},
			want: []contract.Code{contract.CodeInvalidSegment},
		},
		{
			name: "whitespace text",
			raw: func(t *testing.T) []byte {
				return edit(t, article, func(doc map[string]any) { doc["sections"].([]any)[0].(map[string]any)["text"] = "   " })
			},
			want: []contract.Code{contract.CodeEmptyContent},
		},
		{
			name: "duplicate slug",
			raw: func(t *testing.T) []byte {
				return edit(t, article, func(doc map[string]any) {
					topic := map[string]any{"slug": "navigation", "name": "Navigation", "category": "Science"}
					doc["topics"] = []any{topic, topic}
				})
			},
			want: []contract.Code{contract.CodeInvalidValue},
		},
		{name: "month 13", raw: func(t *testing.T) []byte {
			return edit(t, article, func(doc map[string]any) { doc["published_at"] = "2020-13-40" })
		}, want: []contract.Code{contract.CodeInvalidTime}},
		{name: "date-only updated_at", raw: func(t *testing.T) []byte {
			return edit(t, article, func(doc map[string]any) { doc["updated_at"] = "2020-01-02" })
		}, want: []contract.Code{contract.CodeInvalidTime}},
		{name: "null title", raw: func(t *testing.T) []byte { return edit(t, article, func(doc map[string]any) { doc["title"] = nil }) }, want: []contract.Code{contract.CodeRequired}},
		{name: "title not a string", raw: func(t *testing.T) []byte { return edit(t, article, func(doc map[string]any) { doc["title"] = 7 }) }, want: []contract.Code{contract.CodeInvalidType}},
		{name: "blank title", raw: func(t *testing.T) []byte { return edit(t, article, func(doc map[string]any) { doc["title"] = "  " }) }, want: []contract.Code{contract.CodeInvalidValue}},
		{name: "fractional duration", raw: func(t *testing.T) []byte {
			return edit(t, article, func(doc map[string]any) { doc["duration_s"] = 1.5 })
		}, want: []contract.Code{contract.CodeInvalidType}},
		{name: "null sections with segments", raw: func(t *testing.T) []byte {
			return edit(t, transcript, func(doc map[string]any) { doc["sections"] = nil })
		}, want: []contract.Code{contract.CodeBothContent}},
		{name: "userinfo url", raw: func(t *testing.T) []byte {
			return edit(t, article, func(doc map[string]any) { doc["canonical_url"] = "https://user@example.com/" })
		}, want: []contract.Code{contract.CodeInvalidURL}},
		{
			name: "two faults",
			raw: func(t *testing.T) []byte {
				return edit(t, article, func(doc map[string]any) {
					doc["kind"] = "essay"
					doc["source"].(map[string]any)["url"] = "javascript:alert(1)"
				})
			},
			want: []contract.Code{contract.CodeInvalidEnum, contract.CodeInvalidURL},
		},
		{
			name: "fraction above 2^53",
			raw: func(t *testing.T) []byte {
				raw := strings.Replace(string(readFixture(t, transcript)), `"end_ms": 2500`, `"end_ms": 9007199254740993.5`, 1)
				return []byte(raw)
			},
			want: []contract.Code{contract.CodeInvalidValue},
		},
		{
			name: "word before segment and overlapping word",
			raw: func(t *testing.T) []byte {
				return edit(t, transcript, func(doc map[string]any) {
					seg := doc["segments"].([]any)[1].(map[string]any)
					seg["words"] = []any{
						map[string]any{"w": "A", "start_ms": 1000, "end_ms": 1600},
						map[string]any{"w": "second", "start_ms": 1700, "end_ms": 2000},
						map[string]any{"w": "line.", "start_ms": 1900, "end_ms": 2400},
					}
				})
			},
			want: []contract.Code{contract.CodeInvalidSegment, contract.CodeInvalidSegment},
		},
		{name: "too large and invalid utf-8", raw: func(*testing.T) []byte { return []byte{0xff, 0xff, 0xff} }, maxBytes: limit(2), want: []contract.Code{contract.CodeTooLarge}},
		{name: "abutting", raw: func(t *testing.T) []byte { return edit(t, transcript, segments([2]int{0, 1000}, [2]int{1000, 2000})) }},
		{name: "gap", raw: func(t *testing.T) []byte { return readFixture(t, transcript) }},
		{name: "integer forms", raw: integerForms},
		{name: "mixed empty and non-empty text", raw: func(t *testing.T) []byte {
			return edit(t, transcript, func(doc map[string]any) { doc["segments"].([]any)[1].(map[string]any)["text"] = " " })
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := maxBytes
			if tt.maxBytes != nil {
				n = *tt.maxBytes
			}
			doc, err := contract.Validate(tt.raw(t), n)
			if got := codes(err); !slices.Equal(got, tt.want) {
				t.Fatalf("codes = %v, want %v (err %v)", got, tt.want, err)
			}
			if err == nil && (doc.Sections == nil) == (doc.Segments == nil) {
				t.Fatalf("want exactly one of sections and segments, got %v and %v", doc.Sections, doc.Segments)
			}
		})
	}
}

func limit(n int) *int { return &n }

// integerForms is the transcript with duration and times written as 1.0 and 1e2.
func integerForms(t *testing.T) []byte {
	t.Helper()
	raw := string(readFixture(t, "accept/transcript.json"))
	raw = strings.Replace(raw, `"duration_s": 5`, `"duration_s": 5.0`, 1)
	raw = strings.Replace(raw, `"start_ms": 1500, "end_ms": 2500`, `"start_ms": 15e2, "end_ms": 2500`, 1)
	if !strings.Contains(raw, "5.0") || !strings.Contains(raw, "15e2") {
		t.Fatal("fixture layout changed")
	}
	return []byte(raw)
}

func TestValidateMessages(t *testing.T) {
	_, err := contract.Validate([]byte("{}"), 16)
	if err == nil {
		t.Fatal("want error")
	}
	for _, v := range err.Violations {
		if v.Code == contract.CodeRequired && v.Path == "/provider" && v.Message != "missing /provider" {
			t.Fatalf("message = %q", v.Message)
		}
	}
	if !strings.HasPrefix(err.Error(), "missing /provider; missing /external_id") {
		t.Fatalf("Error() = %q", err.Error())
	}

	_, err = contract.Validate(readFixture(t, "accept/article.json"), 16)
	if err == nil || err.Error() != "document exceeds 16 bytes" || err.Violations[0].Path != "" {
		t.Fatalf("too large = %v", err)
	}

	raw := edit(t, "accept/article.json", func(doc map[string]any) {
		doc["zeta"], doc["alpha"] = 1, 2
		doc["kind"] = "essay"
		doc["source"].(map[string]any)["url"] = "javascript:alert(1)"
		doc["published_at"] = "2020-13-40"
		doc["language"] = "not a language"
		doc["topics"] = []any{
			map[string]any{"slug": "navigation", "name": "Navigation", "category": "Science"},
			map[string]any{"slug": "navigation", "name": "Navigation", "category": "Science"},
		}
	})
	_, err = contract.Validate(raw, maxBytes)
	want := []contract.Violation{
		{Code: contract.CodeUnknownField, Path: "/alpha", Message: "unknown field /alpha"},
		{Code: contract.CodeUnknownField, Path: "/zeta", Message: "unknown field /zeta"},
		{Code: contract.CodeInvalidEnum, Path: "/kind", Message: "invalid kind"},
		{Code: contract.CodeInvalidURL, Path: "/source/url", Message: "invalid url at /source/url"},
		{Code: contract.CodeInvalidTime, Path: "/published_at", Message: "invalid time at /published_at"},
		{Code: contract.CodeInvalidLanguage, Path: "/language", Message: "invalid language"},
		{Code: contract.CodeInvalidValue, Path: "/topics/1/slug", Message: "invalid value at /topics/1/slug"},
	}
	if err == nil || !slices.Equal(err.Violations, want) {
		t.Fatalf("violations = %+v, want %+v", err, want)
	}

	raw = edit(t, "accept/transcript.json", func(doc map[string]any) {
		doc["segments"].([]any)[1].(map[string]any)["start_ms"] = 900
	})
	_, err = contract.Validate(raw, maxBytes)
	if err == nil || err.Violations[0] != (contract.Violation{Code: contract.CodeInvalidSegment, Path: "/segments/1/start_ms", Message: "invalid segment at /segments/1/start_ms"}) {
		t.Fatalf("overlap = %+v", err)
	}
}

func TestLengthLimitsBeforeNFC(t *testing.T) {
	article := "accept/article.json"
	tests := []struct {
		name      string
		title     string
		wantCode  contract.Code
		nfcLonger bool
	}{
		{name: "code points not bytes", title: strings.Repeat("é", 1024)},
		{name: "one code point over the limit", title: strings.Repeat("a", 1025), wantCode: contract.CodeInvalidValue},
		{name: "limit is before NFC", title: strings.Repeat("\u0344", 1024), nfcLonger: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := edit(t, article, func(doc map[string]any) { doc["title"] = tt.title })
			doc, err := contract.Validate(raw, maxBytes)
			if tt.wantCode != "" {
				if got := codes(err); !slices.Equal(got, []contract.Code{tt.wantCode}) {
					t.Fatalf("codes = %v, want %s", got, tt.wantCode)
				}
				if err.Violations[0].Path != "/title" {
					t.Fatalf("path = %q", err.Violations[0].Path)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if utf8.RuneCountInString(doc.Title) != 1024 {
				t.Fatalf("runes = %d, want 1024", utf8.RuneCountInString(doc.Title))
			}
			if tt.name == "code points not bytes" && len(doc.Title) <= 1024 {
				t.Fatalf("byte length = %d, want a multi-byte title at the code-point limit", len(doc.Title))
			}
			if tt.nfcLonger {
				got := contract.Normalize(doc).Title
				if n := utf8.RuneCountInString(got); n <= 1024 {
					t.Fatalf("NFC title runes = %d, want more than 1024", n)
				}
			}
		})
	}
}

func TestValidateDoesNotNormalize(t *testing.T) {
	raw := edit(t, "accept/book.json", func(doc map[string]any) {
		doc["language"] = "en-us"
		doc["title"] = "Caf" + "e\u0301"
	})
	doc, err := contract.Validate(raw, maxBytes)
	if err != nil {
		t.Fatal(err)
	}
	if *doc.Language != "en-us" || doc.Title != "Caf"+"e\u0301" {
		t.Fatalf("language %q title %q", *doc.Language, doc.Title)
	}
}

func TestValidateJournalismMark(t *testing.T) {
	plain, err := contract.Validate(readFixture(t, "accept/article.json"), maxBytes)
	if err != nil {
		t.Fatalf("a payload without the property must still validate: %v", err)
	}
	if plain.IsJournalism {
		t.Fatal("an absent mark decoded as set")
	}
	raw := edit(t, "accept/article.json", func(doc map[string]any) {
		doc["is_journalism"] = true
	})
	doc, err := contract.Validate(raw, maxBytes)
	if err != nil {
		t.Fatalf("a marked payload must validate: %v", err)
	}
	if !doc.IsJournalism {
		t.Fatal("the mark was dropped by the validator")
	}
	nulled := edit(t, "accept/article.json", func(doc map[string]any) {
		doc["is_journalism"] = nil
	})
	doc, err = contract.Validate(nulled, maxBytes)
	if err != nil {
		t.Fatalf("null must be the same as absent: %v", err)
	}
	if doc.IsJournalism {
		t.Fatal("null decoded as set")
	}
}

func TestValidateAcceptsSectionAttribution(t *testing.T) {
	doc, err := contract.Validate(readFixture(t, "accept/book-attribution.json"), maxBytes)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if len(doc.Sections) != 2 || doc.Sections[0].Attribution == nil {
		t.Fatalf("sections = %+v", doc.Sections)
	}
	if doc.Sections[0].Attribution.Work != "Harbor Notes" {
		t.Fatalf("work = %q", doc.Sections[0].Attribution.Work)
	}
	if len(doc.Sections[0].Attribution.Authors) != 1 || doc.Sections[0].Attribution.Authors[0] != "A. Writer" {
		t.Fatalf("authors = %v", doc.Sections[0].Attribution.Authors)
	}
	if doc.Sections[1].Attribution != nil {
		t.Fatalf("second section attribution = %+v, want nil", doc.Sections[1].Attribution)
	}
}
