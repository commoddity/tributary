// The writer named for a report is the model that made its calls, not the one the
// config names, so a rerouted run names what actually answered.
package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/evals"
)

func TestWriterOfNamesTheModelThatMadeTheCalls(t *testing.T) {
	rows := []store.JobUsage{
		{Kind: "research", Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
		{Kind: "research", Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
		{Kind: "research", Provider: "deepseek", Model: "deepseek-flash", RouteReason: "refusal"},
		{Kind: "utility", Provider: "deepseek", Model: "deepseek-flash"},
	}
	got := evals.WriterOf(rows)
	if got.Provider != "openuncensored" || got.Model != "glm-5.3-flash-uncensored" {
		t.Fatalf("writer = %s/%s, want the model that made most of the calls", got.Provider, got.Model)
	}
	if got.Calls != 2 {
		t.Fatalf("calls = %d, want the research calls only", got.Calls)
	}
	if got.Routed != 1 {
		t.Fatalf("routed = %d, want the one call a refusal moved", got.Routed)
	}
}

func TestWritersOfNamesBothHopsWhenAQuestionSplit(t *testing.T) {
	rows := []store.JobUsage{
		{Kind: "research", Provider: "deepseek", Model: "deepseek-flash", RouteReason: "refusal"},
		{Kind: "research", Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored"},
		{Kind: "research", Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored"},
	}
	got := evals.WritersOf(rows)
	if len(got) != 2 {
		t.Fatalf("writers = %d, want both hops named", len(got))
	}
	if got[0].Provider != "openuncensored" {
		t.Fatalf("first writer = %s, want the one that made most calls", got[0].Provider)
	}
}

func TestWriterOfIsEmptyWhenNoCallIsRecorded(t *testing.T) {
	if got := evals.WriterOf(nil); got.Provider != "" || got.Model != "" {
		t.Fatalf("writer = %s/%s, want nothing named rather than a guess", got.Provider, got.Model)
	}
}
