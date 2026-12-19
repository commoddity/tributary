package corpus

import (
	"sort"
	"strings"
	"unicode"

	"github.com/go-pdfkit/document"
	"github.com/go-pdfkit/extract"
	"github.com/go-pdfkit/reader"
	"github.com/go-richdoc/richdoc"
)

const (
	pdfPositionalSpaceThreshold = 0.2
	pdfExplicitSpaceThreshold   = 0.7
)

type pdfLexicon struct {
	hyphenated map[string]int
	plain      map[string]int
}

func pdfPages(doc *reader.Document) []document.Page {
	byPage := make([][]extract.Run, 0, doc.PageCount())
	for page := 1; page <= doc.PageCount(); page++ {
		runs, err := extract.Runs(doc, page)
		if err != nil {
			runs = nil
		}
		byPage = append(byPage, runs)
	}
	threshold := pdfSpaceThreshold(byPage)
	bodySize := pdfBodySize(byPage)
	for i := range byPage {
		byPage[i] = pdfDropSuperscriptLines(byPage[i], bodySize, threshold)
	}
	lex := pdfBuildLexicon(byPage, threshold)
	levels := pdfHeadingLevels(byPage)
	out := make([]document.Page, 0, len(byPage))
	for i, runs := range byPage {
		lines := pdfGroupLines(runs)
		out = append(out, document.Page{
			Number: i + 1,
			Blocks: pdfBlocks(lines, pdfTablesBelowHeadings(lines, levels, i+1), levels, threshold, lex),
		})
	}
	return out
}

func pdfSpaceThreshold(byPage [][]extract.Run) float64 {
	total, spaced := 0, 0
	for _, runs := range byPage {
		for _, r := range runs {
			if strings.TrimSpace(r.Text) == "" {
				continue
			}
			total++
			if strings.ContainsAny(r.Text, " \t\n") {
				spaced++
			}
		}
	}
	if total > 0 && spaced*8 > total {
		return pdfExplicitSpaceThreshold
	}
	return pdfPositionalSpaceThreshold
}

func pdfBuildLexicon(byPage [][]extract.Run, threshold float64) *pdfLexicon {
	lex := &pdfLexicon{hyphenated: map[string]int{}, plain: map[string]int{}}
	for _, runs := range byPage {
		for _, line := range pdfGroupLines(runs) {
			for _, tok := range strings.Fields(pdfJoinLine(line, threshold)) {
				tok = strings.ToLower(strings.Trim(tok, ".,;:!?\"'“”‘’()[]{}<>—–-"))
				if len(tok) < 3 {
					continue
				}
				if strings.Contains(tok, "-") {
					lex.hyphenated[tok]++
					continue
				}
				lex.plain[tok]++
			}
		}
	}
	return lex
}

func pdfBodySize(byPage [][]extract.Run) float64 {
	chars := map[int]int{}
	for _, runs := range byPage {
		for _, r := range runs {
			if size := pdfRound(r.Size); size > 0 {
				chars[size] += len([]rune(r.Text))
			}
		}
	}
	body, most := 0, 0
	for size, n := range chars {
		if n > most || (n == most && size < body) {
			body, most = size, n
		}
	}
	return float64(body)
}

var pdfFootnoteSymbols = map[string]bool{"*": true, "†": true, "‡": true, "§": true}

func pdfDropSuperscriptLines(runs []extract.Run, bodySize, threshold float64) []extract.Run {
	if bodySize <= 0 {
		return runs
	}
	lines := pdfGroupLines(runs)
	out := make([]extract.Run, 0, len(runs))
	for _, line := range lines {
		if isSuperscriptMarkerLine(line, bodySize, threshold) {
			continue
		}
		out = append(out, line...)
	}
	return out
}

func isSuperscriptMarkerLine(line []extract.Run, bodySize, threshold float64) bool {
	if len(line) == 0 || len(line) > 2 {
		return false
	}
	text := strings.TrimSpace(pdfJoinLine(line, threshold))
	if text == "" || len([]rune(text)) > 3 {
		return false
	}
	for _, r := range line {
		if r.Size >= bodySize*0.8 {
			return false
		}
	}
	allDigits := true
	for _, c := range text {
		if c < '0' || c > '9' {
			allDigits = false
			break
		}
	}
	return allDigits || pdfFootnoteSymbols[text]
}

func pdfGroupLines(runs []extract.Run) [][]extract.Run {
	sorted := append([]extract.Run(nil), runs...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if !pdfSameLine(sorted[i], sorted[j]) {
			return sorted[i].Y > sorted[j].Y
		}
		return sorted[i].X < sorted[j].X
	})
	var lines [][]extract.Run
	for _, r := range sorted {
		if n := len(lines); n > 0 && pdfSameLine(lines[n-1][0], r) {
			lines[n-1] = append(lines[n-1], r)
			continue
		}
		lines = append(lines, []extract.Run{r})
	}
	return lines
}

func pdfSameLine(a, b extract.Run) bool {
	tol := a.Size * 0.3
	if tol <= 0 {
		tol = 1
	}
	d := a.Y - b.Y
	return d < tol && d > -tol
}

func pdfJoinLine(line []extract.Run, threshold float64) string {
	var out strings.Builder
	for i, r := range line {
		if i > 0 {
			prev := line[i-1]
			gap := r.X - (prev.X + prev.Width)
			if pdfWantsSpace(prev, r, gap, threshold) {
				out.WriteByte(' ')
			}
		}
		out.WriteString(r.Text)
	}
	return strings.TrimRight(out.String(), " ")
}

func pdfWantsSpace(prev, next extract.Run, gap, threshold float64) bool {
	if strings.HasSuffix(prev.Text, " ") || strings.HasPrefix(next.Text, " ") {
		return false
	}
	space := prev.Space
	if space <= 0 {
		space = prev.Size * 0.25
	}
	return gap > space*threshold
}

func pdfHeadingLevels(byPage [][]extract.Run) map[int]int {
	chars, total := map[int]int{}, 0
	for _, runs := range byPage {
		for _, r := range runs {
			if size := pdfRound(r.Size); size > 0 {
				n := len([]rune(r.Text))
				chars[size] += n
				total += n
			}
		}
	}
	body, most := 0, 0
	for size, n := range chars {
		if n > most || (n == most && size < body) {
			body, most = size, n
		}
	}
	var above []int
	for size, n := range chars {
		if size > body && float64(n) < 0.15*float64(total) {
			above = append(above, size)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(above)))
	levels := map[int]int{}
	for i, size := range above {
		level := i + 1
		if level > 6 {
			level = 6
		}
		levels[size] = level
	}
	return levels
}

func pdfRound(size float64) int { return int(size + 0.5) }

func pdfLineSize(line []extract.Run) float64 {
	chars := map[float64]int{}
	for _, r := range line {
		chars[r.Size] += len([]rune(r.Text))
	}
	out, most := line[0].Size, 0
	for size, n := range chars {
		if n > most || (n == most && size > out) {
			out, most = size, n
		}
	}
	return out
}

func pdfMaxSize(line []extract.Run) float64 {
	out := line[0].Size
	for _, r := range line {
		if r.Size > out {
			out = r.Size
		}
	}
	return out
}

func pdfTablesBelowHeadings(lines [][]extract.Run, levels map[int]int, page int) []extract.Table {
	var rest []extract.Run
	for _, line := range lines {
		if _, isHeading := levels[pdfRound(pdfLineSize(line))]; isHeading {
			continue
		}
		rest = append(rest, line...)
	}
	return extract.TablesInRuns(rest, page, extract.TableOptions{})
}

func pdfBlocks(lines [][]extract.Run, tables []extract.Table, levels map[int]int, threshold float64, lex *pdfLexicon) []richdoc.Block {
	b := pdfBuilder{levels: levels, tables: tables, inTable: -1, threshold: threshold, lex: lex}
	for _, line := range lines {
		b.take(line)
	}
	b.flush()
	return b.out
}

type pdfBuilder struct {
	out       []richdoc.Block
	levels    map[int]int
	tables    []extract.Table
	threshold float64
	lex       *pdfLexicon

	para        []string
	items       []string
	mark        string
	prev        []extract.Run
	inTable     int
	headingSize int
}

const pdfParagraphBreak = 1.8

func (b *pdfBuilder) take(line []extract.Run) {
	defer func() { b.prev = line }()
	said := pdfJoinLine(line, b.threshold)
	if strings.TrimSpace(said) == "" {
		return
	}
	if level, ok := b.levels[pdfRound(pdfLineSize(line))]; ok {
		size := pdfRound(pdfLineSize(line))
		if h, ok := b.lastHeading(); ok && b.headingSize == size && !b.far(line) {
			b.out[len(b.out)-1] = richdoc.Heading{
				Level: h.Level, Inlines: pdfInlines(pdfJoinLex(pdfInlineText(h.Inlines), said, b.lex)),
			}
			return
		}
		b.flush()
		b.out = append(b.out, richdoc.Heading{Level: level, Inlines: pdfInlines(said)})
		b.headingSize = size
		return
	}
	if i, ok := b.tableAt(line); ok {
		if i != b.inTable {
			b.flush()
			b.out = append(b.out, pdfAsTable(b.tables[i]))
			b.inTable = i
		}
		return
	}
	if mark, rest, ok := pdfListMark(line, b.threshold); ok {
		if len(b.items) > 0 && mark != b.mark {
			b.flush()
		}
		b.mark = mark
		b.items = append(b.items, rest)
		return
	}
	if b.far(line) {
		b.flush()
	}
	if len(b.items) > 0 {
		b.items[len(b.items)-1] = pdfJoinLex(b.items[len(b.items)-1], said, b.lex)
		return
	}
	b.para = append(b.para, said)
}

func (b *pdfBuilder) lastHeading() (richdoc.Heading, bool) {
	if len(b.out) == 0 || len(b.para) > 0 || len(b.items) > 0 {
		return richdoc.Heading{}, false
	}
	h, ok := b.out[len(b.out)-1].(richdoc.Heading)
	return h, ok
}

func (b *pdfBuilder) far(line []extract.Run) bool {
	if len(b.prev) == 0 {
		return false
	}
	size := pdfMaxSize(b.prev)
	if size <= 0 {
		return false
	}
	return b.prev[0].Y-line[0].Y > pdfParagraphBreak*size
}

func (b *pdfBuilder) tableAt(line []extract.Run) (int, bool) {
	y := line[0].Y
	for i, t := range b.tables {
		if y >= t.Y && y <= t.Y+t.Height {
			return i, true
		}
	}
	return 0, false
}

func (b *pdfBuilder) flush() {
	if len(b.para) > 0 {
		b.out = append(b.out, richdoc.Paragraph{Inlines: pdfInlines(pdfJoinAll(b.para, b.lex))})
		b.para = nil
	}
	if len(b.items) > 0 {
		items := make([]richdoc.ListItem, len(b.items))
		for i, s := range b.items {
			items[i] = richdoc.ListItem{
				Blocks: []richdoc.Block{richdoc.Paragraph{Inlines: pdfInlines(s)}},
			}
		}
		b.out = append(b.out, richdoc.List{Tight: true, Items: items})
		b.items, b.mark = nil, ""
	}
}

func pdfJoinAll(lines []string, lex *pdfLexicon) string {
	out := lines[0]
	for _, line := range lines[1:] {
		out = pdfJoinLex(out, line, lex)
	}
	return out
}

func pdfJoin(before, next string) string {
	return pdfJoinLex(before, next, nil)
}

func pdfJoinLex(before, next string, lex *pdfLexicon) string {
	if strings.HasSuffix(before, "-") && !strings.HasSuffix(before, "--") {
		left := pdfTrailingWord(strings.TrimRight(before, "-"))
		right := pdfLeadingWord(next)
		if pdfKeepHyphenLex(left, right, lex) {
			return before + next
		}
		return strings.TrimRight(before, "-") + next
	}
	return before + " " + next
}

func pdfTrailingWord(s string) string {
	i := len(s)
	for i > 0 && (isAlphaNum(s[i-1]) || s[i-1] == '\'') {
		i--
	}
	return strings.ToLower(strings.Trim(s[i:], "’"))
}

func pdfLeadingWord(s string) string {
	i := 0
	for i < len(s) && (isAlphaNum(s[i]) || s[i] == '\'') {
		i++
	}
	return strings.ToLower(strings.Trim(s[:i], "’"))
}

func isAlphaNum(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func pdfKeepHyphenLex(left, right string, lex *pdfLexicon) bool {
	if lex != nil && left != "" && right != "" {
		with := lex.hyphenated[left+"-"+right]
		without := lex.plain[left+right]
		if with > 0 && with >= without {
			return true
		}
		if without > 0 {
			return false
		}
	}
	for _, p := range preservedHyphenPrefixes {
		if left == p {
			return true
		}
	}
	for _, s := range compoundHyphenSuffixes {
		if strings.HasSuffix(right, s) {
			return true
		}
	}
	if left == "year" || left == "month" || left == "day" || left == "week" ||
		left == "century" || left == "old" || left == "long" || left == "time" ||
		left == "term" || left == "life" || left == "hand" || left == "side" ||
		left == "ended" || left == "wide" {
		return true
	}
	if right == "old" || right == "long" || right == "term" ||
		strings.HasPrefix(right, "year") || strings.HasPrefix(right, "month") ||
		strings.HasPrefix(right, "week") || strings.HasPrefix(right, "century") ||
		right == "based" || right == "driven" {
		return true
	}
	return false
}

func pdfInlineText(in []richdoc.Inline) string {
	var out strings.Builder
	for _, i := range in {
		if t, ok := i.(richdoc.Text); ok {
			out.WriteString(t.Value)
		}
	}
	return out.String()
}

func pdfInlines(s string) []richdoc.Inline {
	if s == "" {
		return nil
	}
	return []richdoc.Inline{richdoc.Text{Value: s}}
}

func pdfAsTable(t extract.Table) richdoc.Table {
	out := richdoc.Table{Header: pdfCells(t.Rows[0])}
	for _, row := range t.Rows[1:] {
		out.Rows = append(out.Rows, pdfCells(row))
	}
	return out
}

func pdfCells(row []string) []richdoc.Cell {
	out := make([]richdoc.Cell, len(row))
	for i, s := range row {
		out[i] = richdoc.Cell{Inlines: pdfInlines(s)}
	}
	return out
}

func pdfListMark(line []extract.Run, threshold float64) (mark, rest string, ok bool) {
	if len(line) < 2 {
		return "", "", false
	}
	first := strings.TrimSpace(line[0].Text)
	if first == "" || len([]rune(first)) > 2 {
		return "", "", false
	}
	for _, r := range first {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return "", "", false
		}
	}
	return first, pdfJoinLine(line[1:], threshold), true
}
