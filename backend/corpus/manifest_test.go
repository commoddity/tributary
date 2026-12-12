package corpus

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
)

func load(t *testing.T, dir, body string) ([]Item, ItemErrors) {
	t.Helper()
	items, errs, err := LoadManifest(strings.NewReader(body), dir)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	return items, errs
}

func TestLoadManifestValid(t *testing.T) {
	dir := t.TempDir()
	body := `{"url":"https://example.org/articles/river-systems","kind":"article","title":"River Systems","external_id":"river-systems","authors":["A. Example"],"source":{"id":"example-gazette","name":"Example Gazette","url":"https://example.org"}}
{"file":"notes.txt","kind":"other","title":"Working notes","external_id":"working-notes","source":{"name":"Unpublished notes"}}
`
	items, errs := load(t, dir, body)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	if items[0].Kind != contract.KindArticle {
		t.Fatalf("kind = %q", items[0].Kind)
	}
	if items[0].Canonical != "https://example.org/articles/river-systems" {
		t.Fatalf("canonical = %q", items[0].Canonical)
	}
	if items[0].Provider != "example-org" && items[0].Provider != "example.org" {
		t.Fatalf("provider = %q", items[0].Provider)
	}
	if items[0].ExternalID != "river-systems" {
		t.Fatalf("external_id = %q, want the sent value", items[0].ExternalID)
	}
	if items[1].Kind != contract.KindOther || items[1].Canonical != "" {
		t.Fatalf("other item = %+v", items[1])
	}
}

// The identity is the idempotency key, so it must never be inferred from the
// locator: a moved URL would otherwise create a second document.
func TestLoadManifestRequiresExternalID(t *testing.T) {
	items, errs := load(t, t.TempDir(), `{"url":"https://example.org/articles/x","kind":"article","title":"X"}`+"\n")
	if len(items) != 0 || len(errs) != 1 {
		t.Fatalf("items=%d errs=%v, want 0 and 1", len(items), errs)
	}
	if !strings.Contains(strings.ToLower(errs[0].Message), "external_id") {
		t.Fatalf("message %q does not mention external_id", errs[0].Message)
	}
}

func TestLoadManifestRequiresTitle(t *testing.T) {
	items, errs := load(t, t.TempDir(), `{"url":"https://example.org/articles/x","kind":"article","external_id":"x"}`+"\n")
	if len(items) != 0 || len(errs) != 1 {
		t.Fatalf("items=%d errs=%v, want 0 and 1", len(items), errs)
	}
	if !strings.Contains(strings.ToLower(errs[0].Message), "title") {
		t.Fatalf("message %q does not mention title", errs[0].Message)
	}
}

// A blank title is the same failure as an absent one; it must not fall back to
// the external id, which would import a slug as the document's name.
func TestLoadManifestBlankTitleIsRejected(t *testing.T) {
	items, errs := load(t, t.TempDir(), `{"url":"https://example.org/articles/x","kind":"article","title":"   ","external_id":"x"}`+"\n")
	if len(items) != 0 || len(errs) != 1 {
		t.Fatalf("items=%d errs=%v, want 0 and 1", len(items), errs)
	}
}

func TestLoadManifestRejections(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		wantLine int
		wantIn   string
	}{
		{"missing kind", `{"url":"https://example.org/a","title":"A","external_id":"a"}`, 1, "kind"},
		{"unknown kind", `{"url":"https://example.org/a","kind":"podcast","title":"A","external_id":"a"}`, 1, "kind"},
		{"both locators", `{"url":"https://example.org/a","file":"a.txt","kind":"article","title":"A","external_id":"a"}`, 1, "exactly one"},
		{"neither locator", `{"kind":"article","title":"A","external_id":"a"}`, 1, "exactly one"},
		{"bad url", `{"url":"ftp://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"}}`, 1, "invalid url"},
		{"book without canonical", `{"file":"b.epub","kind":"book","title":"B","external_id":"b","source":{"name":"S"}}`, 1, "canonical"},
		{"translator on article", `{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"},"translator":"X"}`, 1, "book"},
		{"unknown field", `{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","titel":"typo"}`, 1, "unknown"},
		{"malformed json", `{"url":`, 1, "malformed"},
		{"not an object", `"just a string"`, 1, "object"},
		{"file escapes dir", `{"file":"../x.epub","kind":"book","title":"X","external_id":"x","source":{"name":"S"},"canonical_url":"https://example.org/x.epub"}`, 1, "escapes"},
		{"tombstone with url", `{"deleted":true,"provider":"example-org","external_id":"a","url":"https://example.org/a"}`, 1, "url"},
		{"tombstone without identity", `{"deleted":true}`, 1, "external_id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, errs := load(t, t.TempDir(), tt.line+"\n")
			if len(items) != 0 {
				t.Fatalf("got %d items, want 0", len(items))
			}
			if len(errs) != 1 {
				t.Fatalf("errors = %v, want exactly 1", errs)
			}
			if errs[0].Line != tt.wantLine {
				t.Fatalf("line = %d, want %d", errs[0].Line, tt.wantLine)
			}
			if !strings.Contains(strings.ToLower(errs[0].Message), strings.ToLower(tt.wantIn)) {
				t.Fatalf("message %q does not mention %q", errs[0].Message, tt.wantIn)
			}
		})
	}
}

func TestLoadManifestTombstone(t *testing.T) {
	items, errs := load(t, t.TempDir(), `{"deleted":true,"provider":"Example.Org","external_id":"retired-item","updated_at":"2026-12-03T11:00:00Z"}`+"\n")
	if len(errs) != 0 {
		t.Fatalf("errors = %v", errs)
	}
	if len(items) != 1 || !items[0].Deleted {
		t.Fatalf("items = %+v, want one tombstone", items)
	}
	if items[0].Provider != "example-org" || items[0].ExternalID != "retired-item" {
		t.Fatalf("identity = %s/%s", items[0].Provider, items[0].ExternalID)
	}
	if items[0].URL != "" || items[0].Canonical != "" {
		t.Fatalf("tombstone carried a locator: %+v", items[0])
	}
}

// A document whose publisher is its own hostname is worse than a rejection, so
// source.name must be stated. One field names a site, a press, a show or a
// channel, and the kind decides which word the UI uses.
func TestLoadManifestRequiresSourceName(t *testing.T) {
	cases := map[string]string{
		"absent":        `{"url":"https://example.org/articles/x","kind":"article","title":"X","external_id":"x"}`,
		"blank name":    `{"url":"https://example.org/articles/x","kind":"article","title":"X","external_id":"x","source":{"id":"s","name":"   ","url":"https://example.org"}}`,
		"no name field": `{"url":"https://example.org/articles/x","kind":"article","title":"X","external_id":"x","source":{"id":"s"}}`,
	}
	for name, line := range cases {
		t.Run(name, func(t *testing.T) {
			items, errs := load(t, t.TempDir(), line+"\n")
			if len(items) != 0 || len(errs) != 1 {
				t.Fatalf("items=%d errs=%v, want 0 and 1", len(items), errs)
			}
			if !strings.Contains(strings.ToLower(errs[0].Message), "source.name") {
				t.Fatalf("message %q does not mention source.name", errs[0].Message)
			}
		})
	}
}

// source.id and source.url stay optional so a quick local import is not blocked,
// but an explicit value must survive trimming.
func TestLoadManifestSourcePartiallyOptional(t *testing.T) {
	line := `{"url":"https://example.org/articles/x","kind":"article","title":"X","external_id":"x","source":{"name":"  Example Gazette  "}}`
	items, errs := load(t, t.TempDir(), line+"\n")
	if len(errs) != 0 {
		t.Fatalf("errors = %v", errs)
	}
	if items[0].Source.Name != "Example Gazette" {
		t.Fatalf("source.name = %q, want trimmed", items[0].Source.Name)
	}
	if items[0].Source.ID != "" || items[0].Source.URL != "" {
		t.Fatalf("source id/url should stay empty here: %+v", items[0].Source)
	}
}

func TestLoadManifestPodcastCarriesMedia(t *testing.T) {
	line := `{"external_id":"ep-1","provider":"example-provider","kind":"podcast_episode",` +
		`"url":"https://media.example.org/episodes/ep-1","canonical_url":"https://media.example.org/episodes/ep-1",` +
		`"media_url":"https://media.example.org/files/ep-1.mp3","duration_s":4935,` +
		`"title":"Episode One","source":{"id":"example-provider","name":"Example Show","url":"https://media.example.org"}}`
	items, errs := load(t, t.TempDir(), line+"\n")
	if len(errs) != 0 {
		t.Fatalf("a podcast item must parse: %v", errs)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].MediaURL != "https://media.example.org/files/ep-1.mp3" {
		t.Fatalf("media_url = %q", items[0].MediaURL)
	}
	if items[0].DurationS == nil || *items[0].DurationS != 4935 {
		t.Fatalf("duration_s = %v", items[0].DurationS)
	}
	err := ValidateKind(items, contract.KindPodcastEpisode)
	if err == nil || !strings.Contains(err.Error(), "transcription") {
		t.Fatalf("want the transcription refusal, got %v", err)
	}
}

// media_url describes a media file, so it is meaningless on a written item.
func TestLoadManifestRejectsMediaURLOnArticle(t *testing.T) {
	line := `{"external_id":"a","kind":"article","title":"A","source":{"name":"S"},` +
		`"url":"https://example.org/a","media_url":"https://example.org/a.mp3"}`
	items, errs := load(t, t.TempDir(), line+"\n")
	if len(items) != 0 || len(errs) != 1 {
		t.Fatalf("items=%d errs=%v, want 0 and 1", len(items), errs)
	}
	if !strings.Contains(strings.ToLower(errs[0].Message), "media_url") {
		t.Fatalf("message %q should name media_url", errs[0].Message)
	}
}

func TestLoadManifestRejectsBadMediaURL(t *testing.T) {
	line := `{"external_id":"p","kind":"podcast_episode","title":"P","source":{"name":"S"},` +
		`"url":"https://example.org/p","media_url":"ftp://example.org/p.mp3"}`
	items, errs := load(t, t.TempDir(), line+"\n")
	if len(items) != 0 || len(errs) != 1 {
		t.Fatalf("items=%d errs=%v, want 0 and 1", len(items), errs)
	}
}

func TestLoadManifestPerItemErrorsDoNotAbort(t *testing.T) {
	body := `{"url":"https://example.org/good","kind":"article","title":"Good","external_id":"good","source":{"name":"S"}}
{"url":"https://example.org/bad"}
{"url":"https://example.org/also-good","kind":"article","title":"Also good","external_id":"also-good","source":{"name":"S"}}
`
	items, errs := load(t, t.TempDir(), body)
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	if len(errs) != 1 || errs[0].Line != 2 {
		t.Fatalf("errors = %v", errs)
	}
}

func TestLoadManifestIgnoresCommentsAndBlanks(t *testing.T) {
	body := `# a comment

{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"}}
   # indented comment

{"url":"https://example.org/b","kind":"article","title":"B","external_id":"b","source":{"name":"S"}}
`
	items, errs := load(t, t.TempDir(), body)
	if len(errs) != 0 {
		t.Fatalf("errors: %v", errs)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	if items[0].Line != 3 || items[1].Line != 6 {
		t.Fatalf("lines = %d,%d want 3,6", items[0].Line, items[1].Line)
	}
}

func TestLoadManifestDuplicateIdentity(t *testing.T) {
	body := `{"url":"https://example.org/a","kind":"article","title":"A","external_id":"same","source":{"name":"S"}}
{"url":"https://example.org/b","kind":"article","title":"B","external_id":"same","source":{"name":"S"}}
`
	items, errs := load(t, t.TempDir(), body)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if len(errs) != 1 || !strings.Contains(strings.ToLower(errs[0].Message), "duplicate") {
		t.Fatalf("errors = %v", errs)
	}
}

func TestLoadManifestDeterminism(t *testing.T) {
	body := `{"url":"https://example.org/articles/x","kind":"article","title":"X","external_id":"x","source":{"name":"S"}}` + "\n"
	a, _ := load(t, t.TempDir(), body)
	b, _ := load(t, t.TempDir(), body)
	if a[0].Provider != b[0].Provider || a[0].ExternalID != b[0].ExternalID {
		t.Fatalf("identity not deterministic: %+v vs %+v", a[0], b[0])
	}
}

func TestLoadManifestExample(t *testing.T) {
	items, errs, err := LoadManifestFile("testdata/example.jsonl")
	if err != nil {
		t.Fatalf("LoadManifestFile: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("example has errors: %v", errs)
	}
	if len(items) != 8 {
		t.Fatalf("items = %d, want 8", len(items))
	}
}

func TestLoadManifestJournalismMark(t *testing.T) {
	tests := []struct {
		name string
		line string
		want bool
		err  string
	}{
		{
			name: "omitted is false",
			line: `{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"}}`,
		},
		{
			name: "false is false",
			line: `{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"},"is_journalism":false}`,
		},
		{
			name: "true is true",
			line: `{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"},"is_journalism":true}`,
			want: true,
		},
		{
			name: "a non-boolean names the field",
			line: `{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"},"is_journalism":"yes"}`,
			err:  "is_journalism",
		},
		{
			name: "null is the same as omitted",
			line: `{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"},"is_journalism":null}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, errs := load(t, t.TempDir(), tt.line+"\n")
			if tt.err != "" {
				if len(errs) != 1 || !strings.Contains(errs[0].Message, tt.err) {
					t.Fatalf("want one error naming %q, got %v", tt.err, errs)
				}
				return
			}
			if len(errs) != 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
			if len(items) != 1 {
				t.Fatalf("items = %d, want 1", len(items))
			}
			if items[0].IsJournalism != tt.want {
				t.Fatalf("is_journalism = %v, want %v", items[0].IsJournalism, tt.want)
			}
		})
	}
}
