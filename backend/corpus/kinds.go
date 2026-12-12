package corpus

import (
	"fmt"

	"github.com/commoddity/tributary/backend/contract"
)

// SupportedKinds are the kinds the importer can turn into text today.
//
// These four all resolve to a written body: an article is a page, a book is an
// EPUB or a PDF, a report is a page, and "other" is a plain text file.
var SupportedKinds = []contract.Kind{
	contract.KindArticle,
	contract.KindBook,
	contract.KindReport,
	contract.KindOther,
}

var TranscriptionKinds = []contract.Kind{
	contract.KindPodcastEpisode,
	contract.KindVideo,
	contract.KindDocumentary,
}

// KindSupported reports whether the importer can extract this kind today.
func KindSupported(k contract.Kind) bool {
	for _, s := range SupportedKinds {
		if s == k {
			return true
		}
	}
	return false
}

// KindNeedsTranscription reports whether this kind needs a transcript that the
// importer cannot produce yet.
func KindNeedsTranscription(k contract.Kind) bool {
	for _, s := range TranscriptionKinds {
		if s == k {
			return true
		}
	}
	return false
}

// SupportedKindList is the operator-facing list, for a flag's help text and for
// an error that tells them what to type instead.
func SupportedKindList() string {
	out := ""
	for i, k := range SupportedKinds {
		if i > 0 {
			out += ", "
		}
		out += string(k)
	}
	return out
}

func UnsupportedKindError(k contract.Kind) error {
	if KindNeedsTranscription(k) {
		return fmt.Errorf(
			"kind %q cannot be imported yet: its body is spoken, and transcription is a future task "+
				"(see FUTURE.md). Import %s for now",
			k, SupportedKindList())
	}
	return fmt.Errorf("kind %q is not importable; import one of %s", k, SupportedKindList())
}

// ValidateKind rejects an input whose kinds are not exactly want.
func ValidateKind(items []Item, want contract.Kind) error {
	if want == "" {
		return fmt.Errorf("a kind is required: an ingest run imports one kind at a time")
	}
	if !KindSupported(want) {
		return UnsupportedKindError(want)
	}
	for _, item := range items {
		if item.Deleted {
			continue
		}
		if item.Kind == want {
			continue
		}
		return fmt.Errorf(
			"item %s is %q but this run imports %q only; the whole batch was rejected and nothing was imported. "+
				"Split the input by kind, or run again with --kind %s",
			itemRef(item), item.Kind, want, item.Kind)
	}
	return nil
}

// itemRef identifies an item for an error message: its position in the input
// and its idempotency key. Not its title or locator, which are corpus data.
func itemRef(item Item) string {
	if item.ExternalID == "" {
		return fmt.Sprintf("at position %d", item.Line)
	}
	return fmt.Sprintf("at position %d (external_id %s)", item.Line, item.ExternalID)
}
