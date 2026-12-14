package api

import (
	"context"
	"net/http"

	"github.com/commoddity/tributary/backend/database/store"
)

// SuggestionReader answers what a new chat should offer.
//
// A read path with no job behind it, so it does not belong on ResearchRunner: a first paint
// must not depend on the research engine being wired.
type SuggestionReader interface {
	Suggestions(ctx context.Context) (map[string][]store.Suggestion, error)
}

// SuggestionsHandler serves the example questions the empty state shows.
type SuggestionsHandler struct {
	reader SuggestionReader
}

// NewSuggestions builds the handler. A nil reader answers with empty pools rather than
// failing: an instance with no suggester still opens a new chat, showing its fixed copy.
func NewSuggestions(reader SuggestionReader) SuggestionsHandler {
	return SuggestionsHandler{reader: reader}
}

type suggestionPayload struct {
	Question string                  `json:"question"`
	Claim    string                  `json:"claim,omitempty"`
	Works    []suggestionPayloadWork `json:"works,omitempty"`
}

type suggestionPayloadWork struct {
	Title   string   `json:"title"`
	Authors []string `json:"authors,omitempty"`
	Year    int      `json:"year,omitempty"`
	Kind    string   `json:"kind,omitempty"`
}

func worksPayload(works []store.SuggestionWork) []suggestionPayloadWork {
	if len(works) == 0 {
		return nil
	}
	out := make([]suggestionPayloadWork, 0, len(works))
	for _, work := range works {
		out = append(out, suggestionPayloadWork{
			Title: work.Title, Authors: work.Authors, Year: work.Year, Kind: work.Kind,
		})
	}
	return out
}

// Get returns one pool per method.
func (h SuggestionsHandler) Get(w http.ResponseWriter, r *http.Request) {
	pools := map[string][]suggestionPayload{}
	if h.reader != nil {
		got, err := h.reader.Suggestions(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		for method, questions := range got {
			payload := make([]suggestionPayload, 0, len(questions))
			for _, question := range questions {
				payload = append(payload, suggestionPayload{
					Question: question.Question,
					Claim:    question.Claim,
					Works:    worksPayload(question.Works),
				})
			}
			if len(payload) > 0 {
				pools[method] = payload
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"pools": pools})
}
