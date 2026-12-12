package corpus

import (
	"fmt"
	"strings"
	"sync"

	"github.com/markusmobius/go-py3langid"
)

// minLanguageRunes is the body length below which a language verdict is noise.
// A caption, a notice or a two-line stub says nothing dependable about its
// language, so it is accepted rather than guessed at.
const minLanguageRunes = 400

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

func checkEnglish(text string) error {
	text = strings.TrimSpace(text)
	runes := len([]rune(text))
	if runes < minLanguageRunes {
		return nil
	}
	id, err := languageIdentifier()
	if err != nil {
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
	return &NonEnglishError{Language: res.Language, Confidence: res.Score, Runes: runes}
}
