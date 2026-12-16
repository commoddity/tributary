package clarify

import (
	"time"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

// Passage is one numbered context block supplied to the answer model.
type Passage struct {
	Number     int
	Text       string
	Hit        search.Hit
	Unit       reading.Unit
	DocumentID int64
	Title      string
	Kind       contract.Kind
	Source     string
	// SourceName is the publication's display name for a citation. Source stays
	// the filter identifier and is never shown.
	SourceName        string
	SourceURL         string
	Summary           string
	Authors           []string
	PublishedAt       *time.Time
	DatePrecision     contract.DatePrecision
	DeepLink          string
	SourceLink        string
	Locator           reading.Locator
	ReproducedWork    string
	ReproducedAuthors []string
	Claim             string
	// Truncated reports that Text is a window inside the section named by
	// Locator, not the whole of it.
	Truncated bool
}
