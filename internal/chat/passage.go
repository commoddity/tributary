package chat

import (
	"time"

	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
)

// Passage is one numbered context block supplied to the answer model.
type Passage struct {
	Number      int
	Text        string
	Hit         search.Hit
	Unit        reading.Unit
	DocumentID  int64
	Title       string
	Kind        contract.Kind
	Source      string
	PublishedAt time.Time
	DeepLink    string
	SourceLink  string
	Locator     reading.Locator
}
