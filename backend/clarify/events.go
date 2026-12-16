package clarify

import (
	"encoding/json"
	"time"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
)

// EventKind names one SSE payload type (meta and error are added by the HTTP layer).
type EventKind string

const (
	EventMeta     EventKind = "meta"
	EventStatus   EventKind = "status"
	EventToken    EventKind = "token"
	EventCitation EventKind = "citation"
	EventWarning  EventKind = "warning"
	EventDone     EventKind = "done"
)

// StatusPhase is one engine progress label.
type StatusPhase string

const (
	StatusSearching StatusPhase = "searching"
	StatusReading   StatusPhase = "reading"
	StatusWriting   StatusPhase = "writing"
)

// Event is a typed engine event for streaming to the client.
type Event struct {
	Type              EventKind       `json:"type"`
	Phase             StatusPhase     `json:"phase,omitempty"`
	Text              string          `json:"text,omitempty"`
	N                 int             `json:"n,omitempty"`
	ChunkID           int64           `json:"chunk_id,omitempty"`
	DocumentID        int64           `json:"document_id,omitempty"`
	Title             string          `json:"title,omitempty"`
	Kind              string          `json:"kind,omitempty"`
	Source            string          `json:"source,omitempty"`
	SourceName        string          `json:"source_name,omitempty"`
	SourceURL         string          `json:"source_url,omitempty"`
	Summary           string          `json:"summary,omitempty"`
	Authors           []string        `json:"authors,omitempty"`
	PublishedAt       *time.Time      `json:"published_at,omitempty"`
	DatePrecision     string          `json:"date_precision,omitempty"`
	Quote             string          `json:"quote,omitempty"`
	Locator           reading.Locator `json:"locator,omitempty"`
	DeepLink          string          `json:"deep_link,omitempty"`
	SourceLink        string          `json:"source_link,omitempty"`
	ReproducedWork    string          `json:"reproduced_work,omitempty"`
	ReproducedAuthors []string        `json:"reproduced_authors,omitempty"`
	Claim             string          `json:"claim,omitempty"`
	Message           string          `json:"message,omitempty"`
	Usage             model.Usage     `json:"usage,omitempty"`
	Model             string          `json:"model,omitempty"`
	Provider          string          `json:"provider,omitempty"`
	// ConversationID and MessageID ride on the first event, so a client learns where
	// the answer was stored before any token arrives.
	ConversationID string `json:"conversation_id,omitempty"`
	MessageID      string `json:"message_id,omitempty"`
}

// Sink receives engine events in order.
type Sink func(Event) error

// MarshalJSON ensures field names match the documented SSE vocabulary.
func (e Event) MarshalJSON() ([]byte, error) {
	type alias Event
	return json.Marshal(alias(e))
}
