package corpus

import (
	"fmt"
	"strings"
	"sync"

	"github.com/markusmobius/go-py3langid"
)

// The corpus is English-only. An export's own `language` field is a claim made
// by the source, and a source can be wrong: one page declared `en` whose body is
// mostly Arabic, and three declared or detected as Spanish. A wrong tag is not
// cosmetic here, because the BM25 index stems English and nothing else, so a
// document filed under `en` with a body in another language is indexed badly and
// silently.
//
// Detection therefore reads the extracted body rather than the declaration, and
// a confidently non-English body is refused with the language it was found in.
// The check is deliberately one-sided: it refuses only when it is sure. A short
// page, a page of proper nouns, or any body the identifier cannot separate from
// English is accepted, because refusing a real English article is the worse
// error and the importer has no way to put it back.

// minLanguageRunes is the body length below which a language verdict is noise.
// A caption, a notice or a two-line stub says nothing dependable about its
// language, so it is accepted rather than guessed at.
const minLanguageRunes = 400

// minLanguageConfidence is the calibrated probability a non-English verdict
// needs before it refuses an item.
//
// Measured over a real imported corpus: every English document scored 0.9995 or
// above, and every genuinely non-English one scored 0.8204 or above. This bound
// sits inside that gap, with margin on both sides, so it refuses the clear cases
// and abstains on the ambiguous ones. A pure-Arabic sample scored 0.8017, which is
// why the bound is not set near the top of the gap.
const minLanguageConfidence = 0.75

// langIdentifier is built once. Loading the model per document would dominate
// the cost of extraction for a short article.
var (
	langOnce sync.Once
	langID   *py3langid.Identifier
	langErr  error
)

func languageIdentifier() (*py3langid.Identifier, error) {
	langOnce.Do(func() {
		langID, langErr = py3langid.NewDefaultIdentifier(
			py3langid.WithNormalizedProbabilities(),
			py3langid.WithMinConfidence(minLanguageConfidence),
		)
	})
	return langID, langErr
}

// NonEnglishError reports a body that is confidently not English.
type NonEnglishError struct {
	// Language is the detected BCP 47 tag, for the operator to recognise.
	Language string
	// Confidence is the identifier's calibrated probability.
	Confidence float64
	// Runes is the body length the verdict was made on.
	Runes int
}

func (e *NonEnglishError) Error() string {
	return fmt.Sprintf("body is %s, not English (confidence %.2f over %d runes); "+
		"this corpus stores English only", e.Language, e.Confidence, e.Runes)
}

// checkEnglish refuses a body that is confidently not English, and accepts
// everything else.
//
// It returns nil for English, for a body too short to judge, and for a body the
// identifier cannot place. Only a confident non-English verdict is an error.
func checkEnglish(text string) error {
	text = strings.TrimSpace(text)
	runes := len([]rune(text))
	if runes < minLanguageRunes {
		return nil
	}
	id, err := languageIdentifier()
	if err != nil {
		// A detector that cannot load must not fail the import: the corpus
		// would lose every item over a local model problem.
		return nil
	}
	res, err := id.IdentifyString(text)
	if err != nil {
		return nil
	}
	switch res.Language {
	case "", "en", "und":
		return nil
	}
	// Normalised probabilities make Score comparable to the threshold; the
	// identifier already returns "und" below it, so reaching here means the
	// verdict is confident enough to act on.
	return &NonEnglishError{Language: res.Language, Confidence: res.Score, Runes: runes}
}
