package api

import "net/http"

func (h *handler) getFacets(w http.ResponseWriter, r *http.Request) {
	if h.deps.Retriever == nil {
		h.reject(w, http.StatusServiceUnavailable, "facets", "not_configured", "search is not configured")
		return
	}
	got, err := h.deps.Retriever.ListFacets(r.Context())
	if err != nil {
		h.writeErr(w, "facets", err)
		return
	}
	topics := make([]topicCountJSON, 0, len(got.Topics))
	for _, topic := range got.Topics {
		topics = append(topics, topicCountJSON{Slug: topic.Slug, Name: topic.Name, Category: topic.Category, Count: topic.Count})
	}
	sources := make([]sourceCountJSON, 0, len(got.Sources))
	for _, source := range got.Sources {
		sources = append(sources, sourceCountJSON{ID: source.ID, Name: source.Name, Count: source.Count})
	}
	kinds := make([]kindJSON, 0, len(got.Kinds))
	for _, kind := range got.Kinds {
		kinds = append(kinds, kindJSON{Kind: kind.Kind, Count: kind.Count})
	}
	dates := make([]monthJSON, 0, len(got.Dates))
	for _, month := range got.Dates {
		dates = append(dates, monthJSON{Month: month.Month, Count: month.Count})
	}
	writeJSON(w, http.StatusOK, facetsJSON{
		Topics: topics, Sources: sources, Kinds: kinds, Dates: dates,
		Counts: countsJSON{Documents: got.Counts.Documents, Journalism: got.Counts.Journalism},
	})
}

type facetsJSON struct {
	Topics  []topicCountJSON  `json:"topics"`
	Sources []sourceCountJSON `json:"sources"`
	Kinds   []kindJSON        `json:"kinds"`
	Dates   []monthJSON       `json:"dates"`
	Counts  countsJSON        `json:"counts"`
}

type topicCountJSON struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

type sourceCountJSON struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type kindJSON struct {
	Kind  string `json:"kind"`
	Count int64  `json:"count"`
}

type monthJSON struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

type countsJSON struct {
	Documents  int64 `json:"documents"`
	Journalism int64 `json:"journalism"`
}
