package corpus

import (
	"fmt"
	"regexp"
	"strings"
)

// Issue is one reason a candidate body was refused.
type Issue struct {
	// Check names the rule that failed, for grouping across a corpus.
	Check string
	// Detail explains the specific measurement.
	Detail string
}

func (i Issue) String() string { return i.Check + ": " + i.Detail }

// Validator is the full set of checks applied to every candidate body.
//
// The zero value is usable and equals DefaultValidator.
type Validator struct {
	// MinRunes is the length floor.
	MinRunes int
	// MaxChromeRatio is the highest share of distinctive words that may also
	// appear in the page's navigation and sidebars.
	MaxChromeRatio float64
	// MaxLinkDensity is the highest share of words that may sit inside anchors
	// and bare URLs. Prose cites; a menu is made of links.
	MaxLinkDensity float64
	// MaxListRatio is the highest share of lines that may look like list
	// entries, which is what a sidebar or a table of contents is.
	MaxListRatio float64
	// MinSentenceRatio is the lowest share of lines that must look like prose.
	// It is low on purpose: extracted text is hard-wrapped, and prose in verse
	// form has almost no full stops at line ends.
	MinSentenceRatio float64
}

// DefaultValidator is the validator the ladder uses unless a caller overrides it.
var DefaultValidator = Validator{
	MinRunes:         500,
	MaxChromeRatio:   0.55,
	MaxLinkDensity:   0.35,
	MaxListRatio:     0.6,
	MinSentenceRatio: 0.08,
}

// resolve fills unset fields so a caller can read the effective limits.
func (v Validator) resolve() Validator { return v.withDefaults() }

// withDefaults fills unset fields.
func (v Validator) withDefaults() Validator {
	if v.MinRunes <= 0 {
		v.MinRunes = DefaultValidator.MinRunes
	}
	if v.MaxChromeRatio <= 0 {
		v.MaxChromeRatio = DefaultValidator.MaxChromeRatio
	}
	if v.MaxLinkDensity <= 0 {
		v.MaxLinkDensity = DefaultValidator.MaxLinkDensity
	}
	if v.MaxListRatio <= 0 {
		v.MaxListRatio = DefaultValidator.MaxListRatio
	}
	if v.MinSentenceRatio <= 0 {
		v.MinSentenceRatio = DefaultValidator.MinSentenceRatio
	}
	return v
}

// Validate returns every issue found, in a stable order. An empty slice means
// the body is acceptable.
func (v Validator) Validate(text string, page *HTMLPage) []Issue {
	v = v.withDefaults()
	text = strings.TrimSpace(text)
	var issues []Issue

	if runes := len([]rune(text)); runes < v.MinRunes {
		issues = append(issues, Issue{
			Check:  "too-short",
			Detail: fmt.Sprintf("%d runes, floor %d", runes, v.MinRunes),
		})
	}

	if ratio, ok := chromeOverlap(text, page.Chrome); ok && ratio > v.MaxChromeRatio {
		issues = append(issues, Issue{
			Check:  "chrome-overlap",
			Detail: fmt.Sprintf("%.0f%% of distinctive words also appear in navigation or sidebars (limit %.0f%%)", ratio*100, v.MaxChromeRatio*100),
		})
	}

	if density, ok := linkDensity(text); ok && density > v.MaxLinkDensity {
		issues = append(issues, Issue{
			Check:  "link-dense",
			Detail: fmt.Sprintf("%.0f%% of words are links or URLs (limit %.0f%%)", density*100, v.MaxLinkDensity*100),
		})
	}

	if ratio, ok := listRatio(text); ok && ratio > v.MaxListRatio {
		if sratio, sok := sentenceRatio(text); sok && sratio < v.MinSentenceRatio {
			if !isSubstantialProse(text) {
				issues = append(issues, Issue{
					Check: "list-like",
					Detail: fmt.Sprintf("%.0f%% of lines look like list entries and only %.0f%% read as sentences, over %d words averaging %.1f per line",
						ratio*100, sratio*100, wordCount(text), avgWordsPerLine(text)),
				})
			}
		}
	}

	if ratio, ok := sentenceRatio(text); ok && ratio < v.MinSentenceRatio {
		if !isSubstantialProse(text) {
			issues = append(issues, Issue{
				Check: "not-prose",
				Detail: fmt.Sprintf("only %.0f%% of lines read as sentences, over %d words averaging %.1f per line",
					ratio*100, wordCount(text), avgWordsPerLine(text)),
			})
		}
	}

	if phrase, _ := boilerplatePhrase(text); phrase != "" {
		issues = append(issues, Issue{
			Check: "boilerplate-page",
			Detail: fmt.Sprintf(
				"opens with %q, so this is a consent, error or paywall page rather than an article", phrase),
		})
	}

	if share, ok := binaryShare(text); ok && share > maxBinaryShare {
		issues = append(issues, Issue{
			Check: "binary-body",
			Detail: fmt.Sprintf("%.0f%% of the body is control characters or decode failures (limit %.0f%%), "+
				"so this is compressed or binary data rather than a page",
				share*100, maxBinaryShare*100),
		})
	}

	return issues
}

const maxBinaryShare = 0.01

// binaryShare reports the share of runes that are replacement characters or C0
// control characters. Newlines and tabs are text, so they do not count.
//
// The second result is false for a body too short for the ratio to mean anything.
func binaryShare(text string) (float64, bool) {
	runes := 0
	bad := 0
	for _, r := range text {
		runes++
		switch {
		case r == 0xFFFD:
			bad++
		case r < 0x20 && r != '\n' && r != '\t' && r != '\r':
			bad++
		}
	}
	if runes < minWordsForProse {
		return 0, false
	}
	return float64(bad) / float64(runes), true
}

// linkDensity estimates the share of words that come from anchors and bare URLs.
func linkDensity(text string) (float64, bool) {
	totalWords := len(strings.Fields(text))
	if totalWords < minWordsForChromeCheck {
		return 0, false
	}
	linkWords := 0
	for _, u := range bareURL.FindAllString(text, -1) {
		linkWords += len(strings.Fields(u))
	}
	ratio := float64(linkWords) / float64(totalWords)
	if ratio > 1 {
		ratio = 1
	}
	return ratio, true
}

var bareURL = regexp.MustCompile(`https?://\S+`)

func isSubstantialProse(text string) bool {
	lines := nonEmptyLines(text)
	if len(lines) == 0 {
		return false
	}
	words, long := 0, 0
	for _, l := range lines {
		n := len(strings.Fields(l))
		words += n
		if n >= minSubstantialLine {
			long++
		}
	}
	if words < minWordsForProse {
		return false
	}
	return distinctShare(text) >= minDistinctShare
}

// minDistinctShare is the lowest ratio of distinct words to total words that a
// real document shows. Measured: prose and verse sit above 0.45; a repeated
// keyword list sits near 0.05.
const minDistinctShare = 0.25

// distinctShare returns the ratio of distinct lowercase words to all words.
func distinctShare(text string) float64 {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return 0
	}
	seen := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		seen[strings.ToLower(strings.Trim(f, ".,;:!?\"'()"))] = struct{}{}
	}
	return float64(len(seen)) / float64(len(fields))
}

func wordCount(text string) int { return len(strings.Fields(text)) }

func avgWordsPerLine(text string) float64 {
	_, avg := lineShape(text)
	return avg
}

const (
	// minWordsForProse is the point below which no text is a document.
	minWordsForProse = 120
	// minSubstantialLine is the words per line that mark a line as prose rather
	// than a label. A sentence is longer than a menu entry.
	minSubstantialLine = 8
)

// lineShape returns the total word count and the average words per line.
func lineShape(text string) (words int, avg float64) {
	lines := nonEmptyLines(text)
	if len(lines) == 0 {
		return 0, 0
	}
	for _, l := range lines {
		words += len(strings.Fields(l))
	}
	return words, float64(words) / float64(len(lines))
}

// listRatio reports the share of non-empty lines that are short labels rather
// than sentences. A sidebar, a table of contents and a tag cloud all look like
// this once flattened.
func listRatio(text string) (float64, bool) {
	lines := nonEmptyLines(text)
	if len(lines) < minLinesForShape {
		return 0, false
	}
	label := 0
	for _, line := range lines {
		if isLabelLine(line) {
			label++
		}
	}
	return float64(label) / float64(len(lines)), true
}

// sentenceRatio reports the share of non-empty lines that read as prose.
func sentenceRatio(text string) (float64, bool) {
	lines := nonEmptyLines(text)
	if len(lines) < minLinesForShape {
		return 0, false
	}
	prose := 0
	for _, line := range lines {
		if isProseLine(line) {
			prose++
		}
	}
	return float64(prose) / float64(len(lines)), true
}

// minLinesForShape is the point below which a line-shape ratio is noise.
const minLinesForShape = 8

func nonEmptyLines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// isLabelLine reports a short line with no sentence-ending punctuation: a
// heading, a menu item, a tag, a byline.
func isLabelLine(line string) bool {
	words := len(strings.Fields(line))
	if words == 0 || words > 12 {
		return false
	}
	last := line[len(line)-1]
	return last != '.' && last != '!' && last != '?'
}

// isProseLine reports a line that reads as prose. Extracted text is hard-wrapped,
// so a line of a paragraph can be short; the test is words plus terminal
// punctuation, with a low word floor so a wrapped line still counts.
func isProseLine(line string) bool {
	if len(strings.Fields(line)) < 4 {
		return false
	}
	last := line[len(line)-1]
	return last == '.' || last == '!' || last == '?'
}

// boilerplatePhrases identify a page that is not the article at all. They are
// deliberately specific: a real article may quote "cookies" or mention
// "subscribe", so a loose match would reject good pages.
var boilerplatePhrases = []string{
	"enable javascript",
	"javascript is required",
	"we value your privacy",
	"accept all cookies",
	"manage your privacy settings",
	"subscribe to continue reading",
	"this content is for subscribers",
	"you have reached your limit of free articles",
	"404 not found",
	"page not found",
	"access denied",
	"please verify you are a human",
	"checking your browser",
	"just a moment",
	"enable cookies to continue",
}

func boilerplatePhrase(text string) (string, float64) {
	lower := strings.ToLower(text)
	if len(lower) == 0 {
		return "", 0
	}
	for _, p := range boilerplatePhrases {
		idx := strings.Index(lower, p)
		if idx < 0 {
			continue
		}
		if float64(idx)/float64(len(lower)) <= maxBoilerplateLeadShare {
			return p, 0
		}
	}
	return "", 0
}

// maxBoilerplateLeadShare is how far into the text a marker may appear before it
// counts as a passing mention rather than the page's subject.
const maxBoilerplateLeadShare = 0.25
