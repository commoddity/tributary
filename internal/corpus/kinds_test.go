package corpus

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/contract"
)

func TestKindSupported(t *testing.T) {
	for _, k := range []contract.Kind{
		contract.KindArticle, contract.KindBook, contract.KindReport, contract.KindOther,
	} {
		if !KindSupported(k) {
			t.Fatalf("%q should be importable", k)
		}
	}
	for _, k := range []contract.Kind{
		contract.KindPodcastEpisode, contract.KindVideo, contract.KindDocumentary,
	} {
		if KindSupported(k) {
			t.Fatalf("%q must not be importable until transcription exists", k)
		}
		if !KindNeedsTranscription(k) {
			t.Fatalf("%q should be classified as needing a transcript", k)
		}
	}
}

// A spoken kind is recognised, so the error must say why it is refused rather
// than call it unknown. This is the message an operator acts on.
func TestUnsupportedKindErrorExplainsTranscription(t *testing.T) {
	err := UnsupportedKindError(contract.KindPodcastEpisode)
	if err == nil {
		t.Fatal("want an error")
	}
	msg := err.Error()
	for _, want := range []string{"podcast_episode", "transcription", "FUTURE.md", "article"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message %q does not mention %q", msg, want)
		}
	}
}

func TestUnsupportedKindErrorDistinguishesUnknown(t *testing.T) {
	msg := UnsupportedKindError("essay").Error()
	if strings.Contains(msg, "transcription") {
		t.Fatalf("an unknown kind must not blame transcription: %q", msg)
	}
	if !strings.Contains(msg, "not importable") {
		t.Fatalf("message %q should say the kind is not importable", msg)
	}
}

func TestValidateKindAcceptsHomogeneousInput(t *testing.T) {
	items := []Item{
		{Line: 1, Kind: contract.KindArticle, ExternalID: "a"},
		{Line: 2, Kind: contract.KindArticle, ExternalID: "b"},
	}
	if err := ValidateKind(items, contract.KindArticle); err != nil {
		t.Fatalf("ValidateKind: %v", err)
	}
}

// One mismatch rejects the batch. A partial import of a mixed input would leave
// the operator unable to tell which items landed.
func TestValidateKindRejectsFirstMismatch(t *testing.T) {
	items := []Item{
		{Line: 1, Kind: contract.KindArticle, ExternalID: "a"},
		{Line: 2, Kind: contract.KindBook, ExternalID: "b"},
		{Line: 3, Kind: contract.KindArticle, ExternalID: "c"},
	}
	err := ValidateKind(items, contract.KindArticle)
	if err == nil {
		t.Fatal("want a rejection")
	}
	msg := err.Error()
	// It must name which item, by position and id, without leaking a title.
	for _, want := range []string{"position 2", "b", `"book"`, `"article"`, "--kind book"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message %q does not mention %q", msg, want)
		}
	}
}

func TestValidateKindAllowsTombstones(t *testing.T) {
	// A tombstone carries no kind: it retires a document imported earlier. It
	// must not be rejected by a kind-scoped run, or a deletion is impossible.
	items := []Item{
		{Line: 1, Kind: contract.KindArticle, ExternalID: "a"},
		{Line: 2, Deleted: true, ExternalID: "gone"},
	}
	if err := ValidateKind(items, contract.KindArticle); err != nil {
		t.Fatalf("a tombstone must pass kind validation: %v", err)
	}
}

func TestValidateKindRejectsMissingKind(t *testing.T) {
	if err := ValidateKind(nil, ""); err == nil {
		t.Fatal("want a rejection when no kind is requested")
	}
}

func TestValidateKindRejectsTranscriptionKindBeforeWalking(t *testing.T) {
	// Asking for a podcast run must fail immediately, not after fetching pages.
	err := ValidateKind(nil, contract.KindPodcastEpisode)
	if err == nil {
		t.Fatal("want a rejection")
	}
	if !strings.Contains(err.Error(), "transcription") {
		t.Fatalf("message %q should explain transcription", err.Error())
	}
}

func TestSupportedKindList(t *testing.T) {
	got := SupportedKindList()
	for _, want := range []string{"article", "book", "report", "other"} {
		if !strings.Contains(got, want) {
			t.Fatalf("list %q missing %q", got, want)
		}
	}
}
