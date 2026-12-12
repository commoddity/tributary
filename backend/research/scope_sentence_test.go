package research

import (
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
)

func TestScopeSentenceSaysNothingWhenTheScopeIsDefault(t *testing.T) {
	if got := scopeSentence(store.DefaultScope()); got != "" {
		t.Fatalf("a default scope added a sentence: %q", got)
	}
}

func TestScopeSentenceNamesEachNarrowing(t *testing.T) {
	after := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	got := scopeSentence(store.JobScope{
		IncludeJournalism: false, Kinds: []string{"book", "article"},
		PublishedAfter: &after, RangeStated: true,
	})
	for _, want := range []string{"book", "article", "news outlets excluded", "2010-01-01"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the sentence does not name %q:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "do not name a work outside it") {
		t.Fatalf("the sentence does not tell the planner to stay inside the scope:\n%s", got)
	}
}
