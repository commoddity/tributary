package chunk

import (
	"regexp"
	"sort"
	"strings"
)

// nonProseTitles are section titles whose text is navigational apparatus rather
// than something a reader would cite.
// The failure this exists for: a question about a book returned "the corpus did
// not yield a usable passage" because the book's alphabetical index outscored
// its argument. The index names every term a query could contain, so BM25 ranks
// it highly for any term-heavy question, and it can never answer one — an entry
// is "surplus, 149, 203". The same is true of a table of contents, a
// bibliography, and a further-reading list.
//
// The list is deliberately short and matched on a normalised title. It is a
// judgement about structure, not about content, and it will need widening as
// more formats are ingested: see the F08 note in planning/phases. Excluding a
// real chapter is the failure mode to avoid, so a title has to name apparatus
// explicitly to be dropped. "Notes on the Text" is a chapter; "Notes" is
// apparatus.
var nonProseTitles = map[string]bool{
	"index":                    true,
	"contents":                 true,
	"table of contents":        true,
	"guide to further reading": true,
	"further reading":          true,
	"bibliography":             true,
	"works cited":              true,
	"references":               true,
	"notes":                    true,
	"endnotes":                 true,
	"footnotes":                true,
	"glossary":                 true,
	"abbreviations":            true,
	"list of abbreviations":    true,
	"list of figures":          true,
	"list of tables":           true,
	"list of plates":           true,
	"acknowledgements":         true,
	"acknowledgments":          true,
	"copyright":                true,
	"colophon":                 true,
}

// NonProseTitles is the apparatus list in the form a query needs.
//
// It is derived from nonProseTitles rather than kept beside it: ingest and search
// must exclude the same sections, and a second copy is how the plan parser lost
// a field three times. Sorted so the SQL argument is stable.
func NonProseTitles() []string {
	out := make([]string, 0, len(nonProseTitles))
	for title := range nonProseTitles {
		out = append(out, title)
	}
	sort.Strings(out)
	return out
}

// IsNonProse reports whether a section is navigational apparatus.
//
// It takes the section path because the interesting word is usually the leaf: a
// book's path is ["Index"] or ["Back Matter", "Index"], and an article's is
// often []. Only the last element is inspected, so a chapter called "Contents of
// Capital" is not mistaken for a table of contents.
func IsNonProse(path []string) bool {
	if len(path) == 0 {
		return false
	}
	last := strings.ToLower(strings.TrimSpace(path[len(path)-1]))
	if last == "" {
		return false
	}
	// Trailing punctuation survives extraction ("Contents.", "Index:"), and a
	// numbered heading ("5 Index") is still an index.
	last = strings.Trim(last, " .:;,-—–")
	last = strings.TrimSpace(last)
	if nonProseTitles[last] {
		return true
	}
	// An unnamed heading is front matter far more often than it is a chapter.
	//
	// The extractor labels a heading it cannot read as "Section 1", "Section 5"
	// and so on. In this corpus those were the title page, the copyright page,
	// the dedication and the table of contents — all of them above real prose in
	// search results, and none of them citable. A real chapter's heading is its
	// title, so an unnamed one is a strong signal about what it is.
	if unnamedSection.MatchString(last) {
		return true
	}
	// "Chapter 5 — Notes" and similar: the apparatus word is the last token.
	if i := strings.LastIndexAny(last, "—-: "); i >= 0 && i+1 < len(last) {
		tail := strings.TrimSpace(last[i+1:])
		// Only when the tail is a single word, so "notes on method" is not
		// dropped for starting with "notes".
		if !strings.Contains(tail, " ") && nonProseTitles[tail] {
			return true
		}
	}
	return false
}

// unnamedSection matches the placeholder headings an extractor produces when it
// cannot read a section's title.
var unnamedSection = regexp.MustCompile(`^section \d+$`)

// MinProseChars is the length below which a chunk is treated as an artifact.
//
// A title page, a dedication and a copyright notice are short by nature, and
// short text has a structural advantage in BM25: a 46-character chunk containing
// the query terms scores higher than a 2,000-character passage containing the
// same terms, because the score is normalised by length. That is how a book's
// title page outranked its argument. Forty characters is the floor the chunker
// already uses to reject page numbers and footnote markers, so a chunk below it
// is one that survived only because it contained a word.
const MinProseChars = 120

// IsProseChunk reports whether a chunk is worth ranking as evidence: a named
// prose section, or a chunk long enough to be a passage rather than a label.
//
// It is the query-time half of the rule the ingester applies, kept in one place
// so the two cannot drift. The length test is skipped for unnamed sections only
// when the section is known prose, because a short paragraph in a real chapter
// is still content.
func IsProseChunk(path []string, textLen int) bool {
	if IsNonProse(path) {
		return false
	}
	return textLen >= MinProseChars
}
