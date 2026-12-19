package corpus

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/go-pdfkit/document"
	"github.com/go-richdoc/richdoc"
)

var (
	pdfFootNoteStart = regexp.MustCompile(`^(\d{1,3}|[*†‡§])\s+\S`)
	pdfFootnoteEntry = regexp.MustCompile(`(?:^|\s)\d{1,3}\s+\[?[A-Z]`)
	pdfKerningY      = regexp.MustCompile(`(?i)\b([a-z]+g) y\b`)
)

func cleanPDFPages(pages []document.Page) *richdoc.Document {
	if len(pages) == 0 {
		return &richdoc.Document{}
	}
	furniture := repeatedFurniture(pages)
	var blocks []richdoc.Block
	prevEndedHyphen := false
	prevText := ""
	for _, p := range pages {
		edge := pageEdgeSet(len(p.Blocks))
		inFootnote := false
		for bi, b := range p.Blocks {
			text := strings.Join(strings.Fields(plainTextOf(b)), " ")
			if text == "" {
				continue
			}
			atEdge := edge[bi]
			if _, ok := b.(richdoc.Heading); ok {
				if !atEdge || !isPageFurniture(text, furniture) {
					blocks = append(blocks, b)
					prevEndedHyphen = strings.HasSuffix(text, "-")
					prevText = text
				}
				continue
			}
			if atEdge && isPageFurniture(text, furniture) {
				continue
			}
			if isBarePageNumber(text) || isDropCapFragment(text) {
				continue
			}
			if inFootnote || isPageFootnoteBlock(text, bi, len(p.Blocks)) {
				inFootnote = true
				continue
			}
			text = stripInlineFootnoteMarkers(text)
			text = healPDFKerning(text)
			text = dehyphenateSoftHyphens(text)
			if len(blocks) > 0 && (prevEndedHyphen || shouldStitchAcrossPage(prevText, text)) {
				if para, ok := blocks[len(blocks)-1].(richdoc.Paragraph); ok && len(para.Inlines) > 0 {
					prevPara := strings.Join(strings.Fields(renderInlines(para.Inlines)), " ")
					joined := joinTextAcrossBreak(prevPara, text, prevEndedHyphen)
					blocks[len(blocks)-1] = richdoc.Paragraph{
						Inlines: []richdoc.Inline{richdoc.Text{Value: joined}},
					}
					prevEndedHyphen = strings.HasSuffix(joined, "-")
					prevText = joined
					continue
				}
			}
			blocks = append(blocks, richdoc.Paragraph{
				Inlines: []richdoc.Inline{richdoc.Text{Value: text}},
			})
			prevEndedHyphen = strings.HasSuffix(text, "-")
			prevText = text
		}
	}
	return &richdoc.Document{Blocks: promotePDFChapterHeadings(blocks)}
}

func isPageFootnoteBlock(text string, bi, totalBlocks int) bool {
	if bi < totalBlocks-2 {
		return false
	}
	if pdfFootNoteStart.MatchString(text) && len(text) > 12 {
		return true
	}
	if len(text) > 24 && strings.Count(text, " ") > 4 && pdfFootnoteEntry.MatchString(text) {
		if strings.Contains(text, "Ibid") || strings.Contains(text, "See ") || strings.Contains(text, "pp.") || strings.HasSuffix(text, ".") {
			return true
		}
	}
	return false
}

func shouldStitchAcrossPage(prev, next string) bool {
	if prev == "" || next == "" {
		return false
	}
	if pdfEndsSentence(prev) && !strings.HasSuffix(strings.TrimSpace(prev), ",") {
		return false
	}
	if strings.HasSuffix(prev, "-") || strings.HasSuffix(prev, ",") || strings.HasSuffix(prev, ":") || strings.HasSuffix(prev, ";") {
		return true
	}
	if isWrappedTail(prev) {
		return true
	}
	return startsLowercase(next)
}

func joinTextAcrossBreak(before, after string, hyphen bool) string {
	if hyphen && strings.HasSuffix(before, "-") && !strings.HasSuffix(before, "--") {
		return strings.TrimRight(before, "-") + after
	}
	return before + " " + after
}

func healPDFKerning(text string) string {
	return pdfKerningY.ReplaceAllString(text, "${1}y")
}

var softHyphen = regexp.MustCompile(`\b([A-Za-z]{2,})-([a-z]{2,})\b`)

func dehyphenateSoftHyphens(text string) string {
	return softHyphen.ReplaceAllStringFunc(text, func(m string) string {
		i := strings.Index(m, "-")
		if i <= 0 {
			return m
		}
		left := m[:i]
		right := m[i+1:]
		for _, p := range preservedHyphenPrefixes {
			if strings.EqualFold(left, p) {
				return m
			}
		}
		for _, s := range compoundHyphenSuffixes {
			if strings.HasSuffix(strings.ToLower(right), s) {
				return m
			}
		}
		return left + right
	})
}

var preservedHyphenPrefixes = []string{
	"anti", "co", "counter", "de", "ex", "inter", "intra", "mis", "multi",
	"non", "over", "post", "pre", "pro", "re", "self", "semi", "sub", "super",
	"trans", "un", "under", "well", "world", "socio", "neo", "pseudo", "quasi",
	"after", "auto", "cross", "double", "every", "half", "high", "low", "mid",
	"mixed", "new", "old", "one", "open", "post", "short", "single", "soft",
	"three", "two", "vice",
}

var compoundHyphenSuffixes = []string{
	"based", "driven", "ridden", "like", "wide", "effects", "labor", "labour",
	"oriented", "minded", "style", "born", "free", "made", "owned", "run",
}

var pdfChapterHeading = regexp.MustCompile(`(?i)^(chapter|part|book)\s+([0-9]{1,3}|[ivxlcdm]{1,8}|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty)(?:\s*[:.\-–—]?\s+|$)`)

func promotePDFChapterHeadings(blocks []richdoc.Block) []richdoc.Block {
	for i, b := range blocks {
		para, ok := b.(richdoc.Paragraph)
		if !ok {
			continue
		}
		text := strings.Join(strings.Fields(renderInlines(para.Inlines)), " ")
		if len([]rune(text)) > 100 || !pdfChapterHeading.MatchString(text) {
			continue
		}
		if strings.HasSuffix(strings.TrimSpace(text), ".") || isWrappedTail(text) {
			continue
		}
		blocks[i] = richdoc.Heading{Level: 2, Inlines: para.Inlines}
	}
	return blocks
}

type furnitureKeys struct {
	numbered map[string]bool
	plain    map[string]bool
}

func repeatedFurniture(pages []document.Page) furnitureKeys {
	if len(pages) < 2 {
		return furnitureKeys{}
	}
	numbered := map[string]int{}
	plain := map[string]int{}
	for _, p := range pages {
		seenN := map[string]bool{}
		seenP := map[string]bool{}
		for _, idx := range pageEdgeIndexes(len(p.Blocks)) {
			text := strings.Join(strings.Fields(plainTextOf(p.Blocks[idx])), " ")
			if text == "" || len([]rune(text)) > 90 {
				continue
			}
			key, hasNum := normalizeFurnitureKey(text)
			if key == "" {
				continue
			}
			if hasNum {
				if !seenN[key] {
					seenN[key] = true
					numbered[key]++
				}
				continue
			}
			if !seenP[key] {
				seenP[key] = true
				plain[key]++
			}
		}
	}
	threshold := len(pages) / 5
	if threshold < 3 {
		threshold = 3
	}
	out := furnitureKeys{numbered: map[string]bool{}, plain: map[string]bool{}}
	for key, n := range numbered {
		if n >= 2 {
			out.numbered[key] = true
		}
	}
	for key, n := range plain {
		if n >= threshold {
			out.plain[key] = true
		}
	}
	return out
}

func pageEdgeIndexes(n int) []int {
	switch {
	case n <= 0:
		return nil
	case n == 1:
		return []int{0}
	case n == 2:
		return []int{0, 1}
	default:
		return []int{0, 1, n - 2, n - 1}
	}
}

func pageEdgeSet(n int) map[int]bool {
	out := map[int]bool{}
	for _, i := range pageEdgeIndexes(n) {
		out[i] = true
	}
	return out
}

var furnitureNumber = regexp.MustCompile(`^(\d{1,4}|[ivxlcdm]{1,7})$`)

func normalizeFurnitureKey(text string) (string, bool) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", false
	}
	start, end := 0, len(fields)
	hasNum := false
	if furnitureNumber.MatchString(strings.ToLower(fields[0])) && len(fields) > 1 {
		hasNum = true
		start = 1
	}
	if end > start+1 && furnitureNumber.MatchString(strings.ToLower(fields[end-1])) {
		hasNum = true
		end--
	}
	var kept []string
	for _, f := range fields[start:end] {
		trimmed := strings.ToLower(strings.Trim(f, ".,;:!?\"'“”‘’()[]{}—–-"))
		if trimmed != "" {
			kept = append(kept, trimmed)
		}
	}
	if len(kept) == 0 {
		return "", hasNum
	}
	return strings.Join(kept, " "), hasNum
}

func isPageFurniture(text string, furniture furnitureKeys) bool {
	if len([]rune(text)) > 90 {
		return false
	}
	key, hasNum := normalizeFurnitureKey(text)
	if key == "" {
		return false
	}
	if hasNum && furniture.numbered[key] {
		return true
	}
	return furniture.plain[key]
}

var (
	arabicPage = regexp.MustCompile(`^\d{1,4}$`)
	romanPage  = regexp.MustCompile(`^[ivxlcdm]{1,7}$`)
)

func isStandalonePageNumber(text string) bool {
	t := strings.ToLower(strings.TrimSpace(text))
	if t == "" {
		return false
	}
	if arabicPage.MatchString(t) {
		return true
	}
	return romanPage.MatchString(t)
}

func isBarePageNumber(text string) bool {
	return len(text) <= 4 && isStandalonePageNumber(text)
}

func isDropCapFragment(text string) bool {
	t := strings.TrimSpace(text)
	r := []rune(t)
	if len(r) != 1 || !unicode.IsLetter(r[0]) {
		return false
	}
	return true
}

var footnoteMarker = regexp.MustCompile(` ([0-9]{1,2}) `)

func stripInlineFootnoteMarkers(text string) string {
	out := footnoteMarker.ReplaceAllStringFunc(text, func(m string) string {
		n := strings.TrimSpace(m)
		if len(n) <= 2 {
			return " "
		}
		return m
	})
	return strings.Join(strings.Fields(out), " ")
}

func renderInlines(inlines []richdoc.Inline) string {
	var sb strings.Builder
	for _, in := range inlines {
		if t, ok := in.(richdoc.Text); ok {
			sb.WriteString(t.Value)
		}
	}
	return sb.String()
}

func dropPDFApparatus(sections []Section) []Section {
	var out []Section
	leading := true
	for _, s := range sections {
		if isPDFApparatusSection(s) {
			continue
		}
		if leading {
			if isPDFFrontMatterStub(s) {
				continue
			}
			leading = false
		}
		out = append(out, s)
	}
	return out
}

func isPDFFrontMatterStub(s Section) bool {
	if len([]rune(s.Text)) > 2000 {
		return false
	}
	text := s.Text
	switch {
	case strings.Contains(text, "ISBN"), strings.Contains(text, "All rights reserved"),
		strings.Contains(text, "Published by"),
		strings.Contains(strings.ToLower(text), "printed in"):
		return true
	}
	lower := strings.ToLower(text)
	urls := strings.Count(lower, "http") + strings.Count(lower, "www.")
	if urls >= 2 {
		return true
	}
	if isMostlyUppercaseCoverTitle(text) || isShortUnpunctuatedStub(text) {
		return true
	}
	return false
}

func isMostlyUppercaseCoverTitle(text string) bool {
	words := strings.Fields(text)
	if len(words) > 8 || len(words) == 0 {
		return false
	}
	letters := 0
	upper := 0
	for _, w := range words {
		for _, r := range w {
			if unicode.IsLetter(r) {
				letters++
				if unicode.IsUpper(r) {
					upper++
				}
			}
		}
	}
	return letters > 0 && upper*4 >= letters*3
}

func isShortUnpunctuatedStub(text string) bool {
	return len([]rune(text)) < 200 && !strings.ContainsAny(text, ".!?")
}

var dotLeader = regexp.MustCompile(`(?:\.\s*){4,}`)

func isPDFApparatusSection(s Section) bool {
	title := strings.ToLower(strings.TrimSpace(s.Title))
	switch {
	case title == "contents", title == "table of contents", title == "table of contents.":
		return true
	case strings.HasPrefix(title, "index"), title == "index nominum", title == "index of names":
		return true
	case title == "bibliography", title == "references", title == "works cited":
		return true
	case title == "list of figures", title == "list of tables", title == "list of plates",
		title == "list of illustrations", title == "list of maps", title == "list of illustrations and maps":
		return true
	}
	if looksLikeIndexBody(s.Text) {
		return true
	}
	text := s.Text
	runes := []rune(text)
	if len(runes) > 4_000 {
		runes = runes[:4_000]
	}
	sample := string(runes)
	if dotLeader.MatchString(sample) && strings.Count(sample, "....")+strings.Count(sample, ". . .") >= 3 {
		return true
	}
	return false
}

func looksLikeIndexBody(text string) bool {
	if len([]rune(text)) > 40_000 {
		return false
	}
	fields := strings.Fields(text)
	if len(fields) < 30 {
		return false
	}
	numbers := 0
	for _, f := range fields {
		t := strings.Trim(f, ",;.:()[]")
		if furnitureNumber.MatchString(t) {
			numbers++
			continue
		}
		if len(t) > 1 && unicode.IsDigit(rune(t[0])) && unicode.IsDigit(rune(t[len(t)-1])) {
			numbers++
		}
	}
	return numbers*5 > len(fields)
}
