package embed

import (
	"errors"
	"strings"

	"github.com/commoddity/tributary/internal/chunk"
)

const lampLine = "The lighthouse lamp turns over the grey water. "

// CompatibilityTexts returns the neutral sample documents and queries for the
// compatibility check. The third document is within 64 tokens of maxTokens
// (by chunk.Count) so the check covers a near-limit input.
func CompatibilityTexts(maxTokens int) (docs, queries []string, err error) {
	var b strings.Builder
	long := ""
	for {
		b.WriteString(lampLine)
		next := strings.TrimSpace(b.String())
		n, err := chunk.Count(next)
		if err != nil {
			return nil, nil, err
		}
		if n > maxTokens {
			break
		}
		long = next
	}
	n, err := chunk.Count(long)
	if err != nil {
		return nil, nil, err
	}
	if n <= maxTokens-64 {
		return nil, nil, errors.New("embed: max tokens too small for the near-limit sample")
	}
	docs = []string{
		"A small stone lighthouse stands on a grey coast.",
		"The river passes under a stone bridge and continues toward the sea.",
		long,
	}
	queries = []string{"Where does the lighthouse stand?", "What runs under the stone bridge?"}
	return docs, queries, nil
}
