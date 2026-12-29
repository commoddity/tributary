// Who actually wrote a report, read from the usage ledger rather than assumed from
// the configured chain.
package evals

import (
	"sort"

	"github.com/commoddity/tributary/backend/database/store"
)

// Writer names the provider and model that answered a question, and reports whether
// the configured primary hop wrote it or a fallback did, because a run naming only
// the configured model cannot show a refusal.
type Writer struct {
	Provider string
	Model    string
	Calls    int
	Routed   int
}

// WriterOf picks the provider and model that made most of a job's calls.
func WriterOf(rows []store.JobUsage) Writer {
	writers := WritersOf(rows)
	if len(writers) == 0 {
		return Writer{}
	}
	best := writers[0]
	for _, row := range rows {
		if row.Kind == "research" && row.RouteReason != "" {
			best.Routed++
		}
	}
	return best
}

// WritersOf returns every provider and model that answered, most calls first, so a
// question split across two hops names both.
func WritersOf(rows []store.JobUsage) []Writer {
	counts := make(map[Writer]int, len(rows))
	for _, row := range rows {
		if row.Kind != "research" {
			continue
		}
		counts[Writer{Provider: row.Provider, Model: row.Model}]++
	}
	out := make([]Writer, 0, len(counts))
	for w, n := range counts {
		w.Calls = n
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Calls != out[j].Calls {
			return out[i].Calls > out[j].Calls
		}
		return out[i].Provider < out[j].Provider
	})
	return out
}
