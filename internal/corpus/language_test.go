package corpus

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/contract"
)

// English prose passes the check, whatever its topic or punctuation.
func TestCheckEnglishAcceptsEnglish(t *testing.T) {
	text := strings.Repeat("The negotiators met again on Thursday, and both delegations described the talks as productive. ", 20)
	if err := checkEnglish(text); err != nil {
		t.Fatalf("English body refused: %v", err)
	}
}

// A confidently non-English body is refused with the language it was found in,
// so the operator can see why the item did not land.
func TestCheckEnglishRefusesNonEnglish(t *testing.T) {
	arabic := strings.Repeat("وادي حلفا. لم يكمل أحمد حسن مطر تعليمه المدرسي، والتحق بمصلحة البريد والبرق ليعمل فيها لسنوات. ", 20)
	spanish := strings.Repeat("Los delegados se reunieron de nuevo el jueves, y ambas partes describieron las conversaciones como productivas. ", 20)

	cases := []struct {
		name string
		text string
		want string
	}{
		{"arabic", arabic, "ar"},
		{"spanish", spanish, "es"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			err := checkEnglish(tt.text)
			if err == nil {
				t.Fatal("non-English body accepted")
			}
			var ne *NonEnglishError
			if !errors.As(err, &ne) {
				t.Fatalf("error = %v, want NonEnglishError", err)
			}
			if !strings.HasPrefix(ne.Language, tt.want) {
				t.Fatalf("detected %q, want a %s tag", ne.Language, tt.want)
			}
			if !strings.Contains(err.Error(), "English only") {
				t.Fatalf("message %q does not say why", err.Error())
			}
		})
	}
}

// A body too short to judge is accepted: refusing a real English stub over a
// handful of words would lose content the importer cannot recover.
func TestCheckEnglishAcceptsShortBody(t *testing.T) {
	for _, text := range []string{
		"",
		"Nota corta.",
		"عنوان قصير",
	} {
		if err := checkEnglish(text); err != nil {
			t.Fatalf("short body %q refused: %v", text, err)
		}
	}
}

// A body of proper nouns and product names reads as neither language
// confidently, so it is accepted rather than guessed at.
func TestCheckEnglishAcceptsAmbiguousBody(t *testing.T) {
	text := strings.Repeat("Café Zürich São Paulo Ålesund Kraków Malmö Reykjavík. ", 20)
	if err := checkEnglish(text); err != nil {
		t.Fatalf("ambiguous body refused: %v", err)
	}
}

// The run records a language refusal at the language stage, without sending the
// document to the server.
func TestRunRefusesNonEnglishItem(t *testing.T) {
	fake := &fakeServer{}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()
	spanish := strings.Repeat("Los delegados se reunieron de nuevo el jueves, y ambas partes describieron las conversaciones como productivas. ", 20)
	extract := func(_ context.Context, item Item, _ Options) (Body, error) {
		return Body{Sections: []Section{{Path: []string{item.Title}, Title: item.Title, Text: spanish}}}, nil
	}
	res, err := Run(t.Context(), RunOptions{
		ManifestPath: writeManifest(t, `{"url":"https://example.org/uno","kind":"article","title":"Uno","external_id":"uno","source":{"name":"S"}}`),
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(t.TempDir(), "state.json"),
		CacheDir:     t.TempDir(),
		Extract:      extract,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Failed != 1 || res.Created != 0 {
		t.Fatalf("failed=%d created=%d, want 1 and 0", res.Failed, res.Created)
	}
	if res.Failures[0].Stage != "language" {
		t.Fatalf("stage = %q, want language", res.Failures[0].Stage)
	}
	if len(fake.batches) != 0 {
		t.Fatalf("sent %d batch(es) for a refused item", len(fake.batches))
	}
}
