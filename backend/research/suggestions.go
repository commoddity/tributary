package research

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

// suggestionsPromptFile writes the pool of example questions.
const suggestionsPromptFile = "research_suggestions.prompt"

// SuggestionPoolSize is how many questions one generation call asks for.
//
// A new chat shows three of them, so 50 gives 19,600 possible triples: a reader meets a
// repeated suggestion only after a long session, and a repeated triple effectively never.
// Larger pools cost one longer call and drift in quality within the batch, which is why
// this is a number rather than "as many as the model will give".
const SuggestionPoolSize = 50

// SuggestionPick is how many the empty state shows at once.
//
// Three fits one row at 1.5x the transcript width without wrapping, which is what makes
// them read as choices rather than a list.
const SuggestionPick = 3

// SuggestionStore is the persistence a pool needs.
type SuggestionStore interface {
	// CorpusFingerprint is a value that changes when the corpus does: the document count
	// and the newest update. A pool generated against another fingerprint is stale.
	CorpusFingerprint(ctx context.Context) (string, error)
	// ReplaceSuggestions writes a whole pool for one fingerprint, discarding any other.
	ReplaceSuggestions(ctx context.Context, fingerprint string, questions []string) error
	// Suggestions returns the pool stored for a fingerprint, which may be empty.
	Suggestions(ctx context.Context, fingerprint string) ([]string, error)
}

// SuggestionsDeps is what pool generation needs.
type SuggestionsDeps struct {
	Model  model.Model
	Loader prompts.Loader
	Store  SuggestionStore
	// Facets describes the corpus to the model. Nil leaves it with no description, and
	// generation is skipped rather than asking for questions about an unknown library.
	Facets func(ctx context.Context) (search.Facets, error)
	Log    func(msg string, args ...any)
}

// GeneratedPool is one model call's answer.
type generatedPool struct {
	Questions []string `json:"questions"`
}

// GenerateSuggestions asks the utility model for a pool of example questions.
//
// It returns the questions it can trust: trimmed, non-empty, deduplicated
// case-insensitively, and capped at the pool size. A model that returns fewer than asked
// is fine — a small library genuinely cannot support fifty — so only an empty list is an
// error, and the caller decides whether that is worth reporting.
func GenerateSuggestions(ctx context.Context, d SuggestionsDeps, facets search.Facets) ([]string, error) {
	if d.Model == nil {
		return nil, fmt.Errorf("research: suggestions are not configured")
	}
	text, err := d.Loader.Text(suggestionsPromptFile)
	if err != nil {
		return nil, err
	}
	prompt := text + "\n\nWhat the library holds:\n" + suggestionFacetLines(facets)
	// Reasoning is dialled down for this call. Measured on deepseek-flash: with full
	// reasoning, a fifty-question request spent its whole 6,000-token budget thinking and
	// the JSON never opened, so the pool was never written. There is nothing to deliberate
	// about in brainstorming, and the budget is the thing it was eating.
	resp, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: prompt}},
		// Fifty one-sentence questions is roughly 2,500 tokens of JSON. The retry below
		// covers a model that truncates anyway; this ceiling covers a runaway one.
		MaxTokens: 6_000,
		Role:      model.RoleUtility,
		// Structured: `{"questions":[]}` is a valid answer for an empty library.
		AllowShort:      true,
		ReasoningEffort: model.ReasoningEffortLow,
	})
	if err != nil {
		return nil, err
	}
	if resp.FinishReason == "length" {
		// Still truncated — an endpoint that ignored the reasoning setting, or a model with
		// a lower ceiling — so ask once more with room. A second identical request would hit
		// the same wall, which is why this doubles rather than repeating.
		if again, serr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages:  []model.Message{{Role: "user", Content: prompt}},
			MaxTokens: 12_000, Role: model.RoleUtility, AllowShort: true,
			ReasoningEffort: model.ReasoningEffortLow,
		}); serr == nil && again.FinishReason != "length" {
			resp = again
		}
	}
	start := strings.Index(resp.Text, "{")
	end := strings.LastIndex(resp.Text, "}")
	if start < 0 || end <= start {
		// The finish reason is the diagnosis: "length" means the object was cut off before
		// it opened (a reasoning model can spend the whole budget thinking), "stop" with no
		// brace means the model answered in prose. A bare "returned no object" leaves an
		// operator guessing which of those happened.
		return nil, fmt.Errorf("research: the suggestion model returned no object (finish reason %q, %d characters)",
			resp.FinishReason, len(resp.Text))
	}
	var pool generatedPool
	if err := json.Unmarshal([]byte(resp.Text[start:end+1]), &pool); err != nil {
		return nil, fmt.Errorf("research: suggestion pool: %w", err)
	}
	questions := cleanQuestions(pool.Questions, SuggestionPoolSize)
	if len(questions) == 0 {
		return nil, fmt.Errorf("research: the suggestion model returned no questions")
	}
	return questions, nil
}

// cleanQuestions trims, drops blanks, deduplicates and caps an answer.
//
// Deduplication is case-insensitive and ignores trailing punctuation: a model asked for
// fifty questions will reuse one, and two suggestions that differ only in a full stop
// read as a mistake in the empty state.
func cleanQuestions(in []string, max int) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, min(len(in), max))
	for _, question := range in {
		trimmed := strings.TrimSpace(question)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(strings.TrimRight(trimmed, " ?.!"))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, trimmed)
		if len(out) == max {
			break
		}
	}
	return out
}

// suggestionFacetLines describes the corpus for the suggestion prompt.
//
// Deliberately a different shape from the planner's facetLines: the planner needs to know
// what it may *cite*, while this needs to know what the library is *about*. So topics and
// sources are listed with their counts, kinds are named, and the total is stated once.
func suggestionFacetLines(facets search.Facets) string {
	var b strings.Builder
	if facets.Counts.Documents > 0 {
		fmt.Fprintf(&b, "- %d works in the library\n", facets.Counts.Documents)
	}
	if len(facets.Kinds) > 0 {
		b.WriteString("- Kinds:\n")
		for _, k := range facets.Kinds {
			fmt.Fprintf(&b, "  - %s: %d\n", k.Kind, k.Count)
		}
	}
	if len(facets.Topics) > 0 {
		b.WriteString("- Topics:\n")
		for _, topic := range facets.Topics {
			fmt.Fprintf(&b, "  - %s (%s): %d\n", topic.Name, topic.Category, topic.Count)
		}
	}
	if len(facets.Sources) > 0 {
		b.WriteString("- Publications:\n")
		for _, source := range facets.Sources {
			fmt.Fprintf(&b, "  - %s: %d\n", source.Name, source.Count)
		}
	}
	if b.Len() == 0 {
		return "(the library is empty)\n"
	}
	return b.String()
}

// EnsurePool makes the stored pool match the corpus, generating it when it does not.
//
// Called from a background worker rather than a request, because a generation call takes
// seconds and the empty state must never wait for one. A failure leaves the previous pool
// in place and reports the error, so a model outage does not empty the screen.
func EnsurePool(ctx context.Context, d SuggestionsDeps) (generated bool, err error) {
	if d.Store == nil {
		return false, fmt.Errorf("research: suggestions have no store")
	}
	fingerprint, err := d.Store.CorpusFingerprint(ctx)
	if err != nil {
		return false, err
	}
	// A pool already written for this corpus is the whole answer: generation is expensive
	// and the fingerprint is what makes it unnecessary.
	if existing, err := d.Store.Suggestions(ctx, fingerprint); err == nil && len(existing) > 0 {
		return false, nil
	}
	if d.Facets == nil {
		return false, fmt.Errorf("research: suggestions have no corpus description")
	}
	facets, err := d.Facets(ctx)
	if err != nil {
		return false, err
	}
	questions, err := GenerateSuggestions(ctx, d, facets)
	if err != nil {
		return false, err
	}
	if err := d.Store.ReplaceSuggestions(ctx, fingerprint, questions); err != nil {
		return false, err
	}
	if d.Log != nil {
		d.Log("suggestions_generated", "outcome", "written", "count", len(questions), "fingerprint", fingerprint)
	}
	return true, nil
}

// PickSuggestions chooses what one new chat shows.
//
// Random rather than the first three: the point of a pool is that two readers opening the
// library see different doors into it. `rng` is a parameter so a test can be deterministic
// without depending on the global source.
//
// A pool smaller than the pick returns all of it. An empty pool returns nil, and the view
// falls back to its fixed copy rather than showing nothing.
func PickSuggestions(pool []string, n int, rng *rand.Rand) []string {
	if n <= 0 || len(pool) == 0 {
		return nil
	}
	if len(pool) <= n {
		out := make([]string, len(pool))
		copy(out, pool)
		return out
	}
	if rng == nil {
		rng = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	// A partial Fisher-Yates over an index slice: each pick is uniform over what remains,
	// so no question is favoured by position and none repeats within one pick.
	order := make([]int, len(pool))
	for i := range order {
		order[i] = i
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		j := i + rng.IntN(len(order)-i)
		order[i], order[j] = order[j], order[i]
		out = append(out, pool[order[i]])
	}
	return out
}
