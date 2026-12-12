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
// A new chat shows three of them, so 100 gives 161,700 possible triples: a reader meets a
// repeated suggestion only after a long session, and a repeated triple effectively never.
// Larger pools cost one longer call and drift in quality within the batch, which is why
// this is a number rather than "as many as the model will give". 100 is the current
// balance: enough variety that the empty state rarely repeats, still one call.
const SuggestionPoolSize = 100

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
// is fine — a small library genuinely cannot support a hundred — so only an empty list is an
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
	// reasoning, a fifty-question request spent its whole budget thinking and
	// the JSON never opened, so the pool was never written. There is nothing to deliberate
	// about in brainstorming, and the budget is the thing it was eating.
	resp, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: prompt}},
		// A hundred one-sentence questions is roughly 5,000 tokens of JSON. The retry
		// below covers a model that truncates anyway; this ceiling covers a runaway one.
		MaxTokens: 10_000,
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
			MaxTokens: 20_000, Role: model.RoleUtility, AllowShort: true,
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
	// Enforcement of the prompt's naming ration: a model that ignores it fills the pool
	// with "what does X argue", which is the reading-list shape we are avoiding.
	return limitNaming(questions, facets), nil
}

// Naming limits. The prompt asks for the same numbers.
const (
	maxNamingWriter = 15
	// Publications and older works share one budget: both name a source, which is the
	// shape that made questions read as a reading list.
	maxNamingSource = 10
)

// limitNaming drops questions naming a writer or source beyond those limits.
//
// It drops rather than rewrites and keeps order. Matching is case-sensitive and on the whole
// name, because a lowercase match dropped good questions that used the same word in prose.
func limitNaming(questions []string, facets search.Facets) []string {
	writers := make([]string, 0, len(facets.Authors))
	for _, a := range facets.Authors {
		if len(a.Name) >= 4 {
			writers = append(writers, a.Name)
		}
		// The surname alone is how "what does Umi's work argue" names someone without the
		// full name, and counting only full names let those through.
		if parts := strings.Fields(a.Name); len(parts) > 1 {
			if last := parts[len(parts)-1]; len(last) >= 5 && !isCommonWord(last) {
				writers = append(writers, last)
			}
		}
	}
	sources := make([]string, 0, len(facets.Foundational)+len(facets.Sources))
	for _, w := range facets.Foundational {
		if len(w.Title) >= 8 {
			sources = append(sources, w.Title)
		}
	}
	for _, s := range facets.Sources {
		if len(s.Name) >= 4 {
			sources = append(sources, s.Name)
		}
	}
	if len(writers) == 0 && len(sources) == 0 {
		return questions
	}

	namedWriters, namedSources := 0, 0
	out := make([]string, 0, len(questions))
	for _, question := range questions {
		if namesAny(question, sources) {
			if namedSources == maxNamingSource {
				continue
			}
			namedSources++
			out = append(out, question)
			continue
		}
		if namesAny(question, writers) {
			if namedWriters == maxNamingWriter {
				continue
			}
			namedWriters++
		}
		out = append(out, question)
	}
	return out
}

// isCommonWord reports whether a word is ordinary English rather than a surname.
//
// A false negative here only means the limiter under-counts, which is the safe direction.
func isCommonWord(word string) bool {
	switch strings.ToLower(word) {
	case "movement", "movements", "revolution", "revolutions", "review", "report",
		"china", "africa", "america", "europe", "asia", "people", "peoples", "press",
		"news", "journal", "times", "worker", "workers", "labour", "labor", "state",
		"world", "global", "international", "history", "theory", "capital", "capitalism",
		"socialism", "communism", "empire", "nation", "nations", "league", "front":
		return true
	}
	return false
}

// namesAny reports whether text contains one of the names.
func namesAny(text string, names []string) bool {
	for _, name := range names {
		if strings.Contains(text, name) {
			return true
		}
	}
	return false
}

// cleanQuestions trims, drops blanks, deduplicates and caps an answer.
//
// Deduplication is case-insensitive and ignores trailing punctuation: a model asked for
// a hundred questions will reuse one, and two suggestions that differ only in a full stop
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
// Not the planner's shape: that one needs what it may cite, this what the library is about.
func suggestionFacetLines(facets search.Facets) string {
	// Small on purpose: a long list of names is what produced "what does X argue" as the
	// dominant shape.
	const maxAuthors = 12
	// A handful: more turns the description into a canon list and pulls the pool toward it.
	const maxFoundational = 15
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
	// The publications list is deliberately absent: naming sources in the context produced
	// "how do works in X and Y explain" as the dominant shape, which announces the corpus
	// instead of opening it.
	if len(facets.Authors) > 0 {
		b.WriteString("- Writers whose work appears here:\n")
		for i, author := range facets.Authors {
			if i == maxAuthors {
				break
			}
			fmt.Fprintf(&b, "  - %s\n", author.Name)
		}
	}
	if len(facets.Foundational) > 0 {
		// Described by age, not by a tradition: the specific titles come from the corpus.
		b.WriteString("- Its oldest works, which the newer writing keeps returning to:\n")
		for i, work := range facets.Foundational {
			if i == maxFoundational {
				break
			}
			if len(work.Authors) > 0 {
				fmt.Fprintf(&b, "  - %s (%d) — %s\n", work.Title, work.Year, strings.Join(work.Authors, ", "))
			} else {
				fmt.Fprintf(&b, "  - %s (%d)\n", work.Title, work.Year)
			}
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
