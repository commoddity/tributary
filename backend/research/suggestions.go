package research

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

// The prompt files, one per method: the survey's rations naming, a comparison mandates it,
// and a timeline mandates a dated period, so they share a corpus brief and nothing else.
const (
	surveySuggestionsPrompt   = "research_suggestions.prompt"
	compareSuggestionsPrompt  = "research_suggestions_compare.prompt"
	timelineSuggestionsPrompt = "research_suggestions_timeline.prompt"
	simpleSuggestionsPrompt   = "research_suggestions_simple.prompt"
)

// SuggestionPoolSize is how many questions one generation call asks for.
const SuggestionPoolSize = 100

// nearDuplicateRatio is the wording overlap above which a question counts as a rephrasing.
const nearDuplicateRatio = 0.6

// suggestionTopUpRounds bounds how many extra model calls may top up a survey or timeline.
const suggestionTopUpRounds = 3

// compareTopUpRounds bounds comparison top-ups after pair refusals.
const compareTopUpRounds = 14

// The pool names are the method slugs the client sends and the CHECK constraint allows.
const (
	methodLiteratureReview = "literature-review"
	methodTimeline         = "build-a-timeline"
)

// SuggestionStore is the persistence a pool needs.
type SuggestionStore interface {
	// CorpusFingerprint is a value that changes when the corpus does: the document count
	// and the newest update. A pool generated against another fingerprint is stale.
	CorpusFingerprint(ctx context.Context) (string, error)
	// ReplaceSuggestions writes one method's whole pool for one fingerprint, leaving the
	// other methods' pools alone.
	ReplaceSuggestions(ctx context.Context, fingerprint, method string, questions []store.Suggestion) error
	// Suggestions returns every pool stored for a fingerprint, which may be empty.
	Suggestions(ctx context.Context, fingerprint string) (map[string][]store.Suggestion, error)
}

// SuggestionsDeps is what pool generation needs.
type SuggestionsDeps struct {
	Model  model.Model
	Loader prompts.Loader
	Store  SuggestionStore
	// Facets describes the corpus to the model. Nil leaves it with no description, and
	// generation is skipped rather than asking for questions about an unknown library.
	Facets func(ctx context.Context) (search.Facets, error)
	Works  func(ctx context.Context) ([]search.Work, error)
	// Search verifies a comparison's candidate pair against what the corpus actually
	// ranks for the question. Nil falls back to topic and title overlap, so a test or
	// an unwired environment still generates a pool.
	Search func(ctx context.Context, req search.SearchRequest) (search.SearchResponse, error)
	// Vocabulary returns the operator's curated candidates, or nil when the
	// vocabulary is disabled or empty. It guides the shape of a question, not its
	// wording: the block names the kinds of argument the library argues about.
	Vocabulary func(ctx context.Context) ([]store.VocabularyCandidate, error)
	// Force regenerates a method whose pool is already full. A refresh loop leaves it
	// false so a minute-by-minute check does not rewrite a good pool.
	Force bool
	Log   func(msg string, args ...any)
}

// GeneratedPool is one model call's answer.
type generatedPool struct {
	Questions []string `json:"questions"`
}

// GeneratedComparison is the compare prompt's answer: a general question, the claim it
// rests on, and the two works it pairs. The question names neither work.
type GeneratedComparison struct {
	Questions []struct {
		Question string   `json:"question"`
		Claim    string   `json:"claim"`
		Works    []string `json:"works"`
	} `json:"questions"`
}

func suggestionPromptFile(method string) (string, error) {
	switch method {
	case methodLiteratureReview:
		return surveySuggestionsPrompt, nil
	case methodCompareSources:
		return compareSuggestionsPrompt, nil
	case methodTimeline:
		return timelineSuggestionsPrompt, nil
	case simpleRetrievalMethod:
		return simpleSuggestionsPrompt, nil
	default:
		return "", fmt.Errorf("research: no example prompt for the method %q", method)
	}
}

func compareSuggestions(ctx context.Context, d SuggestionsDeps, prompt string, works []search.Work) ([]store.Suggestion, error) {
	held := heldTitles(works)
	catalogue := "\n\nWorks this library holds, by title:\n" + workCatalogueLines(works)
	out := make([]store.Suggestion, 0, SuggestionPoolSize)
	seen := make(map[string]bool)
	seenPairs := make(map[string]bool)
	asked := make([]string, 0, SuggestionPoolSize)
	var triedPairs []string
	for round := 0; round <= compareTopUpRounds && len(out) < SuggestionPoolSize; round++ {
		ask := prompt
		if round > 0 {
			ask = topUpPrompt(prompt, asked, SuggestionPoolSize-len(out))
			if len(triedPairs) > 0 {
				ask += "\n\nPairs already tried and refused (same author, title overlap, or no shared subject). Do not use any of these pairs again:\n"
				for _, pair := range triedPairs {
					ask += "- " + pair + "\n"
				}
			}
		}
		text, err := d.complete(ctx, ask+catalogue)
		if err != nil {
			if round == 0 || len(out) == 0 {
				return nil, err
			}
			break
		}
		var pool GeneratedComparison
		if err := decodeObject(text, &pool); err != nil {
			if round == 0 || len(out) == 0 {
				return nil, err
			}
			break
		}
		added := 0
		for _, item := range pool.Questions {
			question := strings.TrimSpace(item.Question)
			if question == "" {
				continue
			}
			key := strings.ToLower(strings.TrimRight(question, " ?.!"))
			if seen[key] || (round > 0 && tooSimilarToAny(question, asked)) {
				continue
			}
			named := make([]search.Work, 0, len(item.Works))
			workSeen := make(map[string]bool, len(item.Works))
			for _, title := range item.Works {
				work, ok := held[strings.ToLower(strings.TrimSpace(title))]
				if !ok {
					continue
				}
				workKey := strings.ToLower(strings.TrimSpace(work.Title))
				if workSeen[workKey] {
					continue
				}
				workSeen[workKey] = true
				named = append(named, work)
			}
			if len(named) < minComparisonWorks {
				continue
			}
			pairKey := strings.ToLower(named[0].Title) + "\x00" + strings.ToLower(named[1].Title)
			if reason := pairRejection(named[0], named[1]); reason != "" {
				if d.Log != nil {
					d.Log("suggestion_pair_refused", "reason", reason, "first", named[0].Title, "second", named[1].Title)
				}
				if !seenPairs[pairKey] {
					seenPairs[pairKey] = true
					triedPairs = append(triedPairs, named[0].Title+" + "+named[1].Title)
				}
				continue
			}
			if mentionsAWork(question, named) || !fitsBubble(question) {
				continue
			}
			if !pairCoversQuestion(ctx, d, question, named) {
				if d.Log != nil {
					d.Log("suggestion_pair_refused", "reason", "question does not cover both works",
						"first", named[0].Title, "second", named[1].Title)
				}
				if !seenPairs[pairKey] {
					seenPairs[pairKey] = true
					triedPairs = append(triedPairs, named[0].Title+" + "+named[1].Title)
				}
				continue
			}
			if seenPairs[pairKey] {
				continue
			}
			seenPairs[pairKey] = true
			seen[key] = true
			out = append(out, store.Suggestion{
				Question: question,
				Claim:    strings.TrimSpace(item.Claim),
				Works:    suggestionWorks(named[:2]),
			})
			asked = append(asked, question)
			added++
			if len(out) >= SuggestionPoolSize {
				break
			}
		}
		if added == 0 || len(out) >= SuggestionPoolSize {
			break
		}
	}
	return out, nil
}

// pairCoversQuestion refuses a pair that the corpus itself does not connect to the
// question. With a search wired it runs the question once per named work, confined to
// that work, and requires a passage inside the work to contain a distinctive question
// term; without one it falls back to topic, section and title overlap, so a pair whose
// evidence never meets the question does not reach the card.
func pairCoversQuestion(ctx context.Context, d SuggestionsDeps, question string, works []search.Work) bool {
	if len(works) < 2 {
		return false
	}
	terms := questionTerms(question)
	if d.Search != nil {
		if len(terms) == 0 {
			return false
		}
		for _, work := range works {
			resp, err := d.Search(ctx, search.SearchRequest{
				Query: question, DocumentIDs: []int64{work.ID}, Limit: pairVerifyLimit,
				ProseOnly: true, SkipRerank: true, MaxPerDocument: search.MaxPerDocumentUnlimited,
			})
			if err != nil || len(resp.Hits) == 0 {
				return false
			}
			passage := strings.ToLower(resp.Hits[0].Passage)
			if !containsAnyPhrase(passage, terms) {
				return false
			}
		}
		return true
	}
	return worksShareQuestionTerms(question, works[0]) && worksShareQuestionTerms(question, works[1])
}

func containsAnyPhrase(text string, terms []string) bool {
	for _, term := range terms {
		if containsPhrase(text, term) {
			return true
		}
	}
	return false
}

// worksShareQuestionTerms reports whether a work's topics, sections or title share a
// distinctive term with the question. A catalogue row the enrichment did not reach has
// no topics or sections and no evidence either way, so it is not refused by a guess.
func worksShareQuestionTerms(question string, work search.Work) bool {
	if len(work.Topics) == 0 && len(work.Sections) == 0 {
		return true
	}
	terms := questionTerms(question)
	if len(terms) == 0 {
		return false
	}
	haystack := workSeedText(work)
	if haystack == "" {
		return false
	}
	for _, term := range terms {
		if containsPhrase(haystack, term) {
			return true
		}
	}
	return false
}

func workSeedText(work search.Work) string {
	var b strings.Builder
	b.WriteString(work.Title)
	for _, topic := range work.Topics {
		b.WriteByte(' ')
		b.WriteString(topic)
	}
	for _, section := range work.Sections {
		b.WriteByte(' ')
		b.WriteString(section)
	}
	return strings.ToLower(b.String())
}

func questionTerms(question string) []string {
	words := strings.FieldsFunc(strings.ToLower(question), func(r rune) bool {
		return !isWordRune(r)
	})
	out := make([]string, 0, len(words))
	seen := make(map[string]bool, len(words))
	for _, word := range words {
		if len(word) < 4 || queryStop[word] || seen[word] {
			continue
		}
		seen[word] = true
		out = append(out, word)
	}
	return out
}

func suggestionWorks(works []search.Work) []store.SuggestionWork {
	out := make([]store.SuggestionWork, 0, len(works))
	for _, work := range works {
		out = append(out, store.SuggestionWork{
			Title: work.Title, Authors: work.Authors, Year: work.Year, Kind: work.Kind,
		})
	}
	return out
}

func plainSuggestions(ctx context.Context, d SuggestionsDeps, prompt, facetBlock string, facets search.Facets, capNames bool) ([]store.Suggestion, error) {
	candidates := make([]string, 0, SuggestionPoolSize)
	seen := make(map[string]bool)
	for round := 0; round <= suggestionTopUpRounds; round++ {
		ask := prompt
		if round > 0 {
			ask = topUpPrompt(prompt, candidates, SuggestionPoolSize-len(capturedQuestions(candidates, facets, capNames)))
		}
		text, err := d.complete(ctx, ask+"\n\nWhat the library holds:\n"+facetBlock)
		if err != nil {
			if round == 0 || len(candidates) == 0 {
				return nil, err
			}
			break
		}
		var pool generatedPool
		if err := decodeObject(text, &pool); err != nil {
			if round == 0 || len(candidates) == 0 {
				return nil, err
			}
			break
		}
		added := 0
		prior := slices.Clone(candidates)
		for _, question := range cleanQuestions(pool.Questions, SuggestionPoolSize) {
			if !fitsBubble(question) {
				continue
			}
			key := strings.ToLower(strings.TrimRight(question, " ?.!"))
			if seen[key] || (round > 0 && tooSimilarToAny(question, prior)) {
				continue
			}
			seen[key] = true
			candidates = append(candidates, question)
			added++
		}
		if len(capturedQuestions(candidates, facets, capNames)) >= SuggestionPoolSize || added == 0 {
			break
		}
	}
	questions := capturedQuestions(candidates, facets, capNames)
	out := make([]store.Suggestion, 0, len(questions))
	for _, question := range questions {
		out = append(out, store.Suggestion{Question: question})
		if len(out) >= SuggestionPoolSize {
			break
		}
	}
	return out, nil
}

func capturedQuestions(candidates []string, facets search.Facets, capNames bool) []string {
	if !capNames {
		return candidates
	}
	return limitNaming(candidates, facets)
}

func topUpPrompt(prompt string, asked []string, remaining int) string {
	if remaining < 0 {
		remaining = 0
	}
	var b strings.Builder
	b.WriteString(prompt)
	fmt.Fprintf(&b, "\n\nYou have already written these %d questions. Write %d more drawn from different regions, periods, arguments and pairs of works than every one below. A reworded or rephrased version of an existing question is not a new question; do not repeat a subject because its wording changed. Return the new ones in the same JSON shape:\n", len(asked), remaining)
	for _, question := range asked {
		fmt.Fprintf(&b, "- %s\n", question)
	}
	return b.String()
}

func tooSimilarToAny(question string, existing []string) bool {
	terms := questionTerms(question)
	if len(terms) == 0 {
		return len(existing) > 0
	}
	for _, prior := range existing {
		if shareRatio(terms, questionTerms(prior)) >= nearDuplicateRatio {
			return true
		}
	}
	return false
}

func shareRatio(a, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	set := make(map[string]bool, len(b))
	for _, term := range b {
		set[term] = true
	}
	shared := 0
	for _, term := range a {
		if set[term] {
			shared++
		}
	}
	union := len(a) + len(b) - shared
	if union == 0 {
		return 0
	}
	return float64(shared) / float64(union)
}

func fitsBubble(question string) bool {
	return len([]rune(strings.TrimSpace(question))) <= maxBubbleRunes
}

// suggestionMaxTokens and suggestionRetryTokens bound one call; reasoning shares that budget
// on some providers, so a retry buys room rather than repeating the same wall.
const (
	suggestionMaxTokens   = 12_000
	suggestionRetryTokens = 32_000
)

func (d SuggestionsDeps) complete(ctx context.Context, prompt string) (string, error) {
	resp, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages:        []model.Message{{Role: "user", Content: prompt}},
		MaxTokens:       suggestionMaxTokens,
		Role:            model.RoleUtility,
		AllowShort:      true,
		ReasoningEffort: model.ReasoningEffortLow,
		NoThinking:      true,
	})
	if err != nil {
		return "", err
	}
	if resp.FinishReason == "length" || strings.TrimSpace(resp.Text) == "" {
		again, serr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages:  []model.Message{{Role: "user", Content: prompt}},
			MaxTokens: suggestionRetryTokens, Role: model.RoleUtility, AllowShort: true,
			ReasoningEffort: model.ReasoningEffortLow, NoThinking: true,
		})
		if serr == nil && again.FinishReason != "length" && strings.TrimSpace(again.Text) != "" {
			resp = again
		}
	}
	return resp.Text, nil
}

func decodeObject(text string, out any) error {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return fmt.Errorf("research: the suggestion model returned no object (%d characters)", len(text))
	}
	if err := json.Unmarshal([]byte(text[start:end+1]), out); err != nil {
		return fmt.Errorf("research: suggestion pool: %w", err)
	}
	return nil
}

// GenerateSuggestions asks the utility model for one method's pool of example questions.
func GenerateSuggestions(ctx context.Context, d SuggestionsDeps, method string, facets search.Facets, works []search.Work) ([]store.Suggestion, error) {
	if d.Model == nil {
		return nil, fmt.Errorf("research: suggestions are not configured")
	}
	file, err := suggestionPromptFile(method)
	if err != nil {
		return nil, err
	}
	text, err := d.Loader.Text(file)
	if err != nil {
		return nil, err
	}
	var candidates []store.VocabularyCandidate
	if d.Vocabulary != nil {
		matched, verr := d.Vocabulary(ctx)
		if verr != nil {
			return nil, verr
		}
		candidates = matched
	}
	text += VocabularyShapeBlock(candidates)
	var out []store.Suggestion
	if method == methodCompareSources {
		out, err = compareSuggestions(ctx, d, text, works)
	} else {
		out, err = plainSuggestions(ctx, d, text, suggestionFacetLines(facets), facets, method == methodLiteratureReview)
	}
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("research: the suggestion model returned no usable %s questions", method)
	}
	return out, nil
}

// minComparisonWorks is the method's own requirement.
const minComparisonWorks = 2

const pairVerifyLimit = 1

// maxBubbleRunes is the four-line bubble's measured capacity, a looser backstop than the 120 the prompt asks for.
const maxBubbleRunes = 180

func nameableTitle(title string) bool {
	return strings.TrimSpace(title) != ""
}

func mentionsAWork(question string, works []search.Work) bool {
	lowered := strings.ToLower(question)
	for _, work := range works {
		if title := strings.ToLower(strings.TrimSpace(work.Title)); title != "" && strings.Contains(lowered, title) {
			return true
		}
		for _, author := range work.Authors {
			name := strings.ToLower(strings.TrimSpace(author))
			if name != "" && containsPhrase(lowered, name) {
				return true
			}
			if surname := surnameIn(author); surname != "" && containsPhrase(lowered, surname) {
				return true
			}
		}
	}
	return false
}

func containsPhrase(haystack, phrase string) bool {
	index := strings.Index(haystack, phrase)
	for index >= 0 {
		before := index == 0 || !isWordRune(rune(haystack[index-1]))
		after := index+len(phrase) == len(haystack) || !isWordRune(rune(haystack[index+len(phrase)]))
		if before && after {
			return true
		}
		next := strings.Index(haystack[index+1:], phrase)
		if next < 0 {
			return false
		}
		index += next + 1
	}
	return false
}

func isWordRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '\''
}

func heldTitles(works []search.Work) map[string]search.Work {
	held := make(map[string]search.Work, len(works))
	for _, work := range works {
		if !nameableTitle(work.Title) {
			continue
		}
		held[strings.ToLower(strings.TrimSpace(work.Title))] = work
	}
	return held
}

func workCatalogueLines(works []search.Work) string {
	var b strings.Builder
	for _, work := range works {
		if !nameableTitle(work.Title) {
			continue
		}
		fmt.Fprintf(&b, "- %s", work.Title)
		if len(work.Authors) > 0 {
			fmt.Fprintf(&b, " — %s", strings.Join(work.Authors, ", "))
		}
		if work.Year > 0 {
			fmt.Fprintf(&b, " (%d, %s)", work.Year, work.Kind)
		} else {
			fmt.Fprintf(&b, " (%s)", work.Kind)
		}
		if len(work.Topics) > 0 {
			fmt.Fprintf(&b, " [topics: %s]", strings.Join(work.Topics, ", "))
		}
		if len(work.Sections) > 0 {
			fmt.Fprintf(&b, " | sections: %s", strings.Join(work.Sections, "; "))
		}
		if summary := strings.TrimSpace(work.Summary); summary != "" {
			fmt.Fprintf(&b, ": %s", summary)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// Naming limits. The prompt asks for the same numbers.
const (
	maxNamingWriter = 15
	// Publications and older works share one budget: both name a source, which is the
	// shape that made questions read as a reading list.
	maxNamingSource = 10
)

func limitNaming(questions []string, facets search.Facets) []string {
	writers := make([]string, 0, len(facets.Authors))
	for _, a := range facets.Authors {
		if len(a.Name) >= 4 {
			writers = append(writers, a.Name)
		}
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

func namesAny(text string, names []string) bool {
	for _, name := range names {
		if strings.Contains(text, name) {
			return true
		}
	}
	return false
}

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

func suggestionFacetLines(facets search.Facets) string {
	const maxAuthors = 12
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

func comparableWorks(ctx context.Context, d SuggestionsDeps) []search.Work {
	if d.Works == nil {
		return nil
	}
	works, err := d.Works(ctx)
	if err != nil {
		return nil
	}
	return works
}

// EnsurePool makes the stored pools match the corpus, generating what is missing.
//
// Only a missing method is generated, so the survey's hundred are not rewritten when one of
// the other two is added. A method that fails is logged and the rest still run: one empty
// segment is a smaller loss than three.
func EnsurePool(ctx context.Context, d SuggestionsDeps) (generated bool, err error) {
	if d.Store == nil {
		return false, fmt.Errorf("research: suggestions have no store")
	}
	fingerprint, err := d.Store.CorpusFingerprint(ctx)
	if err != nil {
		return false, err
	}
	pools, err := d.Store.Suggestions(ctx, fingerprint)
	if err != nil {
		return false, err
	}
	missing := make([]string, 0, 3)
	for _, method := range suggestionMethods {
		if d.Force || len(pools[method]) == 0 {
			missing = append(missing, method)
		}
	}
	if len(missing) == 0 {
		return false, nil
	}
	if d.Facets == nil {
		return false, fmt.Errorf("research: suggestions have no corpus description")
	}
	facets, err := d.Facets(ctx)
	if err != nil {
		return false, err
	}
	var works []search.Work
	if slices.Contains(missing, methodCompareSources) {
		works = comparableWorks(ctx, d)
		if len(works) < minComparisonWorks {
			missing = slices.DeleteFunc(missing, func(m string) bool { return m == methodCompareSources })
		}
	}
	var firstErr error
	for _, method := range missing {
		pool, genErr := GenerateSuggestions(ctx, d, method, facets, works)
		if genErr != nil {
			if d.Log != nil {
				d.Log("suggestions_generated", "outcome", "failed", "method", method, "error", genErr.Error())
			}
			if firstErr == nil {
				firstErr = genErr
			}
			continue
		}
		if writeErr := d.Store.ReplaceSuggestions(ctx, fingerprint, method, pool); writeErr != nil {
			if firstErr == nil {
				firstErr = writeErr
			}
			continue
		}
		generated = true
		if d.Log != nil {
			d.Log("suggestions_generated", "outcome", "written", "method", method, "count", len(pool), "fingerprint", fingerprint)
		}
	}
	if !generated {
		return false, firstErr
	}
	return true, nil
}

var suggestionMethods = []string{methodLiteratureReview, methodCompareSources, methodTimeline, simpleRetrievalMethod}
