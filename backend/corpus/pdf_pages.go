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
	pdfDropCapMinScale          = 1.8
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
		lines = pdfStitchDropCaps(lines, bodySize)
		out = append(out, document.Page{
			Number: i + 1,
			Blocks: pdfBlocks(lines, pdfTablesBelowHeadings(lines, levels, i+1), levels, threshold, lex, bodySize),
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

var pdfOrdinalSuffixes = map[string]bool{"st": true, "nd": true, "rd": true, "th": true}

func pdfDropSuperscriptLines(runs []extract.Run, bodySize, threshold float64) []extract.Run {
	if bodySize <= 0 {
		return runs
	}
	lines := pdfGroupLines(runs)
	out := make([]extract.Run, 0, len(runs))
	for i, line := range lines {
		if suffix, ok := pdfOrdinalSuffixLine(line, bodySize, threshold); ok {
			if i+1 < len(lines) && attachPDFOrdinalSuffixLine(lines[i+1], line[0], suffix, bodySize) {
				continue
			}
			if attachPDFOrdinalSuffix(out, line[0], suffix, bodySize) {
				continue
			}
		}
		if isSuperscriptMarkerLine(line, bodySize, threshold) {
			continue
		}
		out = append(out, line...)
	}
	return out
}

func attachPDFOrdinalSuffixLine(line []extract.Run, sup extract.Run, suffix string, bodySize float64) bool {
	for i := range line {
		if pdfAttachOrdinalAt(line, i, sup, suffix, bodySize) {
			return true
		}
	}
	return false
}

func attachPDFOrdinalSuffix(out []extract.Run, sup extract.Run, suffix string, bodySize float64) bool {
	for i := len(out) - 1; i >= 0; i-- {
		if pdfAttachOrdinalAt(out, i, sup, suffix, bodySize) {
			return true
		}
	}
	return false
}

func pdfAttachOrdinalAt(runs []extract.Run, i int, sup extract.Run, suffix string, bodySize float64) bool {
	r := runs[i]
	if r.Size < bodySize*0.8 {
		return false
	}
	trimmed := strings.TrimRight(r.Text, " ")
	if trimmed == "" {
		return false
	}
	runes := []rune(trimmed)
	if last := runes[len(runes)-1]; last < '0' || last > '9' {
		return false
	}
	if r.Y-sup.Y > sup.Size+2 || sup.Y-r.Y > sup.Size+2 {
		return false
	}
	gap := sup.X - (r.X + r.Width)
	if gap < -1 || gap > sup.Size*1.5 {
		return false
	}
	runs[i].Text = r.Text + suffix
	runs[i].Width = r.Width + sup.Width
	return true
}

func pdfOrdinalSuffixLine(line []extract.Run, bodySize, threshold float64) (string, bool) {
	if len(line) == 0 || len(line) > 2 {
		return "", false
	}
	text := strings.TrimSpace(pdfJoinLine(line, threshold))
	if text == "" || len([]rune(text)) > 3 {
		return "", false
	}
	for _, r := range line {
		if r.Size >= bodySize*0.8 {
			return "", false
		}
	}
	if !pdfOrdinalSuffixes[strings.ToLower(text)] {
		return "", false
	}
	return text, true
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
	return allDigits || pdfFootnoteSymbols[text] || pdfOrdinalSuffixes[strings.ToLower(text)]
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

func pdfStitchDropCaps(lines [][]extract.Run, bodySize float64) [][]extract.Run {
	if bodySize <= 0 || len(lines) < 2 {
		return lines
	}
	for i := 1; i < len(lines); i++ {
		if len(lines[i]) == 0 || len(lines[i-1]) == 0 {
			continue
		}
		first := lines[i][0]
		if !pdfIsDropCapRun(first, bodySize) {
			continue
		}
		prev := lines[i-1]
		if prev[0].Size >= first.Size*0.6 {
			continue
		}
		if first.X > prev[0].X+first.Size {
			continue
		}
		lines[i-1] = append([]extract.Run{first}, prev...)
		lines[i] = lines[i][1:]
	}
	out := lines[:0]
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		out = append(out, line)
	}
	return out
}

func pdfIsDropCapRun(r extract.Run, bodySize float64) bool {
	text := strings.TrimSpace(r.Text)
	if len([]rune(text)) != 1 || !unicode.IsLetter([]rune(text)[0]) {
		return false
	}
	return r.Size >= bodySize*pdfDropCapMinScale
}

func pdfJoinLine(line []extract.Run, threshold float64) string {
	maxSize := pdfLineMaxSize(line)
	var (
		out        strings.Builder
		last       extract.Run
		hasLast    bool
		prevSpace  bool
		joinedGlue bool
	)
	smallCaps := pdfSmallCapsLine(line)
	prevLetter := false
	for _, r := range line {
		text := pdfRunText(r, maxSize)
		if smallCaps && r.Size > maxSize*0.85 {
			text, prevLetter = pdfSmallCapsCase(text, true, prevLetter)
		} else if smallCaps && r.Size >= maxSize*0.55 && r.Size <= maxSize*0.85 {
			text, prevLetter = pdfSmallCapsCase(text, false, prevLetter)
		} else {
			prevLetter = pdfSmallCapsNextState(text, prevLetter)
		}
		if hasLast {
			gap := r.X - (last.X + last.Width)
			if joinedGlue {
				joinedGlue = false
			} else if gap > -1 && pdfWantsSpace(last, r, gap, threshold) {
				if !strings.HasSuffix(out.String(), " ") && !strings.HasPrefix(text, " ") {
					out.WriteByte(' ')
					prevSpace = true
					prevLetter = false
				}
			} else if gap <= -1 {
				text = strings.TrimLeft(text, " ")
			}
		}
		if strings.TrimSpace(text) == "" {
			if hasLast && r.X+r.Width/2 < last.X+last.Width {
				joinedGlue = true
			}
			prevSpace = true
			continue
		}
		if prevSpace {
			text = strings.TrimLeft(text, " ")
		}
		out.WriteString(text)
		prevSpace = strings.HasSuffix(text, " ")
		last = r
		hasLast = true
	}
	return strings.TrimRight(out.String(), " ")
}

func pdfLineMaxSize(line []extract.Run) float64 {
	max := 0.0
	for _, r := range line {
		if r.Size > max {
			max = r.Size
		}
	}
	return max
}

func pdfRunText(r extract.Run, maxSize float64) string {
	if maxSize <= 0 || r.Size > maxSize*0.85 || r.Size < maxSize*0.55 {
		return r.Text
	}
	var b strings.Builder
	for _, ch := range r.Text {
		if unicode.IsUpper(ch) {
			ch = unicode.ToLower(ch)
		}
		b.WriteRune(ch)
	}
	return b.String()
}

func pdfSmallCapsLine(line []extract.Run) bool {
	maxSize := pdfLineMaxSize(line)
	if maxSize <= 0 {
		return false
	}
	small, cap := 0, 0
	for _, r := range line {
		n := pdfLetterCount(r.Text)
		if n == 0 || r.Size <= 0 {
			continue
		}
		switch {
		case r.Size <= maxSize*0.85 && r.Size >= maxSize*0.55:
			small += n
		case r.Size > maxSize*0.85:
			cap += n
		}
	}
	return small >= 2 && cap >= 1 && small*10 >= cap*2
}

func pdfLetterCount(text string) int {
	n := 0
	for _, ch := range text {
		if unicode.IsLetter(ch) {
			n++
		}
	}
	return n
}

func pdfSmallCapsCase(text string, capRun, prevLetter bool) (string, bool) {
	upperAll := capRun && pdfAllLowerLetters(text)
	var b strings.Builder
	for _, ch := range text {
		if unicode.IsLetter(ch) {
			switch {
			case !capRun:
				ch = unicode.ToLower(ch)
			case upperAll || !prevLetter:
				ch = unicode.ToUpper(ch)
			default:
				ch = unicode.ToLower(ch)
			}
			prevLetter = true
		} else if !pdfWordContinuation(ch) {
			prevLetter = false
		}
		b.WriteRune(ch)
	}
	return b.String(), prevLetter
}

func pdfAllLowerLetters(text string) bool {
	seen := false
	for _, ch := range text {
		if !unicode.IsLetter(ch) {
			continue
		}
		seen = true
		if !unicode.IsLower(ch) {
			return false
		}
	}
	return seen
}

func pdfWordContinuation(ch rune) bool {
	return ch == '-' || ch == '’' || ch == '\''
}

func pdfSmallCapsNextState(text string, prevLetter bool) bool {
	if strings.TrimSpace(text) == "-" || text == "’" || text == "'" {
		return prevLetter
	}
	return pdfEndsWithLetter(text)
}

func pdfEndsWithLetter(s string) bool {
	for i := len(s) - 1; i >= 0; i-- {
		switch {
		case unicode.IsLetter(rune(s[i])):
			return true
		case unicode.IsSpace(rune(s[i])):
			return false
		}
	}
	return false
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
	if pdfSmallCapsLine(line) {
		return pdfLineMaxSize(line)
	}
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
	var out []extract.Table
	for _, t := range extract.TablesInRuns(rest, page, extract.TableOptions{}) {
		if pdfPlausibleTable(t) {
			out = append(out, t)
		}
	}
	return out
}

func pdfPlausibleTable(t extract.Table) bool {
	if len(t.Rows) < 2 {
		return false
	}
	multi := 0
	for _, row := range t.Rows {
		filled := 0
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				filled++
			}
		}
		if filled >= 2 {
			multi++
		}
	}
	return multi >= 2
}

func pdfBlocks(lines [][]extract.Run, tables []extract.Table, levels map[int]int, threshold float64, lex *pdfLexicon, bodySize float64) []richdoc.Block {
	b := pdfBuilder{levels: levels, tables: tables, inTable: -1, threshold: threshold, lex: lex, bodySize: bodySize}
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
	bodySize  float64

	para        []string
	items       []string
	mark        string
	prev        []extract.Run
	inTable     int
	headingSize int
	margin      float64
}

const pdfParagraphBreak = 1.8

const pdfIndentBreak = 0.8

func (b *pdfBuilder) take(line []extract.Run) {
	defer func() { b.prev = line }()
	said := pdfJoinLine(line, b.threshold)
	if strings.TrimSpace(said) == "" {
		return
	}
	if b.footnoteLine(line) {
		b.flush()
		b.out = append(b.out, richdoc.Paragraph{Inlines: pdfInlines(said)})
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
	b.observeMargin(line)
	if b.far(line) || b.indented(line) {
		b.flush()
	}
	if len(b.items) > 0 {
		b.items[len(b.items)-1] = pdfJoinLex(b.items[len(b.items)-1], said, b.lex)
		return
	}
	b.para = append(b.para, said)
}

func (b *pdfBuilder) observeMargin(line []extract.Run) {
	x := line[0].X
	if b.margin == 0 || x < b.margin {
		b.margin = x
	}
}

func (b *pdfBuilder) indented(line []extract.Run) bool {
	if len(b.para) == 0 || b.margin <= 0 || len(b.prev) == 0 {
		return false
	}
	size := pdfLineSize(line)
	if size <= 0 {
		return false
	}
	if b.prev[0].X-b.margin > pdfIndentBreak*size {
		return false
	}
	return line[0].X-b.margin >= pdfIndentBreak*size
}

func (b *pdfBuilder) footnoteLine(line []extract.Run) bool {
	if b.bodySize <= 0 || len(line) == 0 {
		return false
	}
	return pdfLineSize(line) <= b.bodySize*0.85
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

var pdfListMarks = map[rune]bool{
	'•': true, '·': true, '▪': true, '▫': true, '◦': true, '‣': true,
	'⁃': true, '∙': true, '●': true, '○': true, '■': true, '□': true,
	'-': true, '*': true, '»': true,
}

func pdfListMark(line []extract.Run, threshold float64) (mark, rest string, ok bool) {
	if len(line) < 2 {
		return "", "", false
	}
	first := strings.TrimSpace(line[0].Text)
	if len([]rune(first)) != 1 || !pdfListMarks[[]rune(first)[0]] {
		return "", "", false
	}
	return first, pdfJoinLine(line[1:], threshold), true
}
