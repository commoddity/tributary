package corpus

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

func extractEPUB(ctx context.Context, item Item, ref string, opts Options) (Body, error) {
	if err := ctx.Err(); err != nil {
		return Body{}, err
	}

	zr, closeFn, err := openEPUB(ctx, item, ref, opts)
	if err != nil {
		return Body{}, err
	}
	defer closeFn()

	opfPath, err := epubOPFPath(zr)
	if err != nil {
		return Body{}, err
	}
	opf, err := readZipXML(zr, opfPath)
	if err != nil {
		return Body{}, err
	}

	var pkg struct {
		Metadata struct {
			Dates []string `xml:"date"`
			Title string   `xml:"title"`
		} `xml:"metadata"`
		Manifest struct {
			Items []struct {
				ID         string `xml:"id,attr"`
				Href       string `xml:"href,attr"`
				MediaType  string `xml:"media-type,attr"`
				Properties string `xml:"properties,attr"`
			} `xml:"item"`
		} `xml:"manifest"`
		Spine struct {
			ItemRefs []struct {
				IDRef string `xml:"idref,attr"`
			} `xml:"itemref"`
		} `xml:"spine"`
	}
	if err := xml.Unmarshal(opf, &pkg); err != nil {
		return Body{}, fmt.Errorf("parse epub opf: %w", err)
	}

	hrefs := map[string]string{}
	var navPath, ncxPath string
	for _, it := range pkg.Manifest.Items {
		hrefs[it.ID] = it.Href
		for _, prop := range strings.Fields(it.Properties) {
			if prop == "nav" && navPath == "" {
				navPath = path.Join(path.Dir(opfPath), it.Href)
			}
		}
		if it.MediaType == "application/x-dtbncx+xml" && ncxPath == "" {
			ncxPath = path.Join(path.Dir(opfPath), it.Href)
		}
	}
	base := path.Dir(opfPath)
	body := Body{}
	if len(pkg.Metadata.Dates) > 0 {
		body.Meta.PublishedAt = strings.TrimSpace(pkg.Metadata.Dates[0])
	}

	toc := readTOC(zr, opfPath, navPath, ncxPath)
	byDoc := map[string][]tocEntry{}
	for _, e := range toc.entries {
		if e.entry == "" {
			continue
		}
		byDoc[e.entry] = append(byDoc[e.entry], e)
	}

	docs := loadSpineDocs(zr, pkg.Spine.ItemRefs, hrefs, base)
	if len(docs) == 0 {
		return Body{}, fmt.Errorf("extract epub: no readable sections in %s", display(ref))
	}

	var sections []Section
	var warnings []string
	spineFiles := map[string]bool{}
	totalChars := 0
	for _, d := range docs {
		spineFiles[d.entry] = true
		totalChars += len([]rune(d.text))
	}
	targetOrder, targetIndex := uniqueTOCSpineTargets(toc, spineFiles)
	lastTargetIdx := -1
	for i, d := range docs {
		if idx, ok := targetIndex[d.entry]; ok && idx > lastTargetIdx {
			lastTargetIdx = i
		}
	}
	docs = filterLeadingApparatus(docs, toc, spineFiles, targetIndex, lastTargetIdx)
	docs = filterSingleDocTitleStub(docs)
	if pagePerFile(docs) {
		docs = mergePagePerFileDocs(docs)
	}
	lastTargetIdx = -1
	for i, d := range docs {
		if _, ok := targetIndex[d.entry]; ok {
			lastTargetIdx = i
		}
	}
	if len(docs) == 0 {
		return Body{}, fmt.Errorf("extract epub: no readable sections in %s", display(ref))
	}
	singleDoc := len(docs) == 1
	for _, d := range docs {
		if singleDoc {
			break
		}
		if totalChars > 0 && len([]rune(d.text))*10 >= totalChars*9 {
			singleDoc = true
		}
	}
	notesMode := false
	notesCount := 0
	var notesSection *Section
	for i, d := range docs {
		if isApparatusDoc(d) {
			continue
		}
		entries := byDoc[d.entry]
		title := d.heading
		if title == "" {
			if name, ok := toc.nameFor(d.entry); ok {
				title = name
			}
		}
		if title == "" {
			if name, ok := toc.entriesFirstTitle(d.entry); ok {
				title = name
			}
		}
		if isFrontMatterTitle(title) || isIndexTitle(title) {
			continue
		}
		if len(entries) == 0 && singleDoc {
			entries = toc.entriesFor(d.entry)
		}
		if isTrailingNotesCandidate(singleDoc, targetOrder, entries, targetIndex, d.entry, i, lastTargetIdx) {
			notesMode = true
		}
		if notesMode && len(entries) == 0 {
			notesCount++
			notesSection = appendTrailingNote(notesSection, d, notesCount)
			continue
		}
		secs, misses := sectionsForDocWarn(d, entries, toc, singleDoc, i+1)
		if misses > 0 {
			warnings = append(warnings, fmt.Sprintf("unresolved toc fragment in %s", path.Base(d.entry)))
		}
		if len(secs) == 0 {
			continue
		}
		if len(entries) == 0 && len(secs) == 1 && len(targetOrder) > 0 && i < lastTargetIdx && !hasTOCEntry(targetIndex, d.entry) && len(sections) > 0 {
			mergeIntoPrevious(&sections[len(sections)-1], secs[0])
			continue
		}
		for _, sec := range secs {
			if isFrontMatterTitle(sec.Title) || isIndexTitle(sec.Title) {
				continue
			}
			sections = append(sections, sec)
		}
	}
	if notesSection != nil {
		sections = append(sections, *notesSection)
	}
	sections = dropLeadingTitleStubs(sections, bookTitleFromOPF(pkg.Metadata.Title))
	sections = mergeTitleOnlySections(sections)
	sections = dropEPUBDotLeaderSections(sections)
	sections = dropGutenbergSections(sections)
	sections = dropEmptySections(sections)
	sections = dropDebrisSections(sections)
	if len(sections) == 0 {
		return Body{}, fmt.Errorf("extract epub: no readable sections in %s", display(ref))
	}
	body.Sections = sections
	if pagePerFile(docs) {
		body.Meta.Shape = ShapePagePerFile
		warnings = append(warnings, "book is page-per-file")
	}
	body.Warnings = warnings
	return body, nil
}

// mergeIntoPrevious folds a TOC-less spine document into the preceding section,
// keeping its paragraphs and heading offsets aligned with the concatenated text.
func mergeIntoPrevious(prev *Section, next Section) {
	if strings.TrimSpace(next.Text) == "" {
		return
	}
	base := len([]rune(prev.Text)) + 1
	if strings.TrimSpace(prev.Text) == "" {
		base = 0
	}
	for _, ps := range next.ParagraphStarts {
		prev.ParagraphStarts = append(prev.ParagraphStarts, base+ps)
	}
	for _, hs := range next.HeadingStarts {
		prev.HeadingStarts = append(prev.HeadingStarts, base+hs)
	}
	prev.Text = strings.TrimSpace(prev.Text + " " + next.Text)
	prev.Paragraphs = append(append([]string(nil), prev.Paragraphs...), next.Paragraphs...)
}

// loadSpineDocs reads every readable spine document in spine order.
func loadSpineDocs(zr *zip.Reader, refs []struct {
	IDRef string `xml:"idref,attr"`
}, hrefs map[string]string, base string) []spineDoc {
	var docs []spineDoc
	for _, ref := range refs {
		href, ok := hrefs[ref.IDRef]
		if !ok {
			continue
		}
		entry := cleanEPUBPath(path.Join(base, decodePercent(href)))
		raw, err := readZipFile(zr, entry)
		if err != nil {
			continue
		}
		text, title := xhtmlText(raw)
		if strings.TrimSpace(text) == "" {
			continue
		}
		paras, headings := xhtmlBlockParagraphs(raw)
		docs = append(docs, spineDoc{entry: entry, raw: raw, text: text, heading: title, pageHead: xhtmlTitle(raw), paragraphs: paras, paragraphHeadings: headings})
	}
	return docs
}

type spineDoc struct {
	entry             string
	raw               []byte
	text              string
	heading           string
	pageHead          string
	paragraphs        []string
	paragraphHeadings []int
}

func sectionsForDocWarn(d spineDoc, entries []tocEntry, t toc, singleDoc bool, docIndex int) ([]Section, int) {
	var fragEntries []tocEntry
	for _, e := range entries {
		if e.frag != "" {
			fragEntries = append(fragEntries, e)
		}
	}
	var anchorSecs []Section
	var anchorMisses int
	if len(fragEntries) > 0 {
		anchorSecs, anchorMisses = splitByAnchorsWarn(d, fragEntries)
	}
	title := d.heading
	if title == "" {
		if name, ok := t.nameFor(d.entry); ok {
			title = name
		}
	}
	if singleDoc {
		secs, ok := splitByHeadings(d.raw)
		if ok {
			return secs, anchorMisses
		}
		if len(anchorSecs) > 0 {
			return anchorSecs, anchorMisses
		}
		paras, _, _ := xhtmlParagraphs(d.raw)
		if len(paras) == 0 {
			paras = d.paragraphs
		}
		if secs, ok := splitByParagraphs(paras, title); ok {
			return secs, anchorMisses
		}
		if secs, ok := splitByUnnumberedTitles(paras); ok {
			return secs, anchorMisses
		}
		if secs, ok := splitByEmbeddedChapterLabels(paras); ok {
			return secs, anchorMisses
		}
	}
	if len(anchorSecs) > 0 {
		return anchorSecs, anchorMisses
	}
	if !singleDoc && len([]rune(d.text)) > 60_000 {
		if secs, ok := splitByParagraphs(d.paragraphs, d.heading); ok {
			return secs, anchorMisses
		}
		if secs, ok := splitByUnnumberedTitles(d.paragraphs); ok {
			return secs, anchorMisses
		}
	}
	if title == "" {
		if name, ok := t.entriesFirstTitle(d.entry); ok {
			title = name
		}
	}
	if strings.TrimSpace(title) == "" {
		title = fmt.Sprintf("Section %d", docIndex)
	}
	path := []string{title}
	paras, headings := d.paragraphs, d.paragraphHeadings
	paras, headings = cleanBlockHeadings(paras, headings, path)
	return []Section{{Path: path, Title: title, Text: d.text, Paragraphs: paras, ParagraphHeadings: headings}}, anchorMisses
}

func (t toc) entriesFor(entry string) []tocEntry {
	entry = cleanEPUBPath(entry)
	var out []tocEntry
	for _, e := range t.entries {
		if e.entry == entry {
			out = append(out, e)
		}
	}
	return out
}

func (t toc) entriesFirstTitle(entry string) (string, bool) {
	entry = cleanEPUBPath(entry)
	for _, e := range t.entries {
		if e.entry == entry && strings.TrimSpace(e.title) != "" {
			return e.title, true
		}
	}
	return "", false
}

func splitByAnchorsWarn(d spineDoc, entries []tocEntry) ([]Section, int) {
	doc, err := html.Parse(bytes.NewReader(d.raw))
	if err != nil {
		return nil, len(entries)
	}
	text, bounds, blocks := anchoredTextWithBlocks(doc)
	ordered := make([]tocEntry, 0, len(entries))
	for _, e := range entries {
		if _, ok := bounds[e.frag]; ok {
			ordered = append(ordered, e)
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		return bounds[ordered[i].frag] < bounds[ordered[j].frag]
	})
	var out []Section
	misses := len(entries) - len(ordered)
	var parent string
	for i, e := range ordered {
		if e.depth == 0 {
			parent = e.title
		}
		start := bounds[e.frag]
		end := len(text)
		if i+1 < len(ordered) {
			if next := bounds[ordered[i+1].frag]; next > start {
				end = next
			}
		}
		seg := strings.TrimSpace(text[start:end])
		if seg == "" {
			continue
		}
		title := e.title
		if title == "" {
			title = d.heading
		}
		path := []string{title}
		if e.depth > 0 && parent != "" && parent != title {
			path = []string{parent, title}
		}
		paras, headings := blocksInRange(blocks, start, end)
		paras, headings = cleanBlockHeadings(paras, headings, path)
		out = append(out, Section{Path: path, Title: title, Text: seg, Paragraphs: paras, ParagraphHeadings: headings})
	}
	return out, misses
}

// cleanBlockHeadings drops headings that carry no words, endnote lines, a
// leading bare chapter numeral when the next paragraph is its title heading,
// and an offset-0 heading that only repeats the section title the reader
// already renders as the chapter banner.
func cleanBlockHeadings(paras []string, headings []int, path []string) ([]string, []int) {
	if len(headings) == 0 {
		return paras, headings
	}
	marked := make(map[int]bool, len(headings))
	for _, idx := range headings {
		marked[idx] = true
	}
	title := ""
	if len(path) > 0 {
		title = path[len(path)-1]
	}
	var out []int
	for _, idx := range headings {
		if idx < 0 || idx >= len(paras) {
			continue
		}
		t := paras[idx]
		if !holdsWords(t) || isEndnoteHeading(t) {
			continue
		}
		if idx == 0 && (sectionTitleMatches(t, title) || isNotesHeading(t)) {
			continue
		}
		if isNumeralHeading(t) && marked[idx+1] {
			continue
		}
		out = append(out, idx)
	}
	return paras, out
}

func sectionTitleMatches(text, title string) bool {
	if strings.TrimSpace(title) == "" {
		return false
	}
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.TrimRight(s, ":;/,.")
		s = strings.TrimSpace(s)
		s = strings.TrimRight(s, "0123456789*†‡")
		return strings.Join(strings.Fields(s), " ")
	}
	key := func(s string) string {
		var b strings.Builder
		for _, r := range strings.ToLower(s) {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
		}
		return strings.TrimRight(b.String(), "0123456789")
	}
	a, b := norm(text), norm(title)
	if a == "" || b == "" {
		return false
	}
	if a == b || strings.HasPrefix(a, b) && len([]rune(a))-len([]rune(b)) <= 4 {
		return true
	}
	ka, kb := key(text), key(title)
	return ka != "" && ka == kb
}

func isNumeralHeading(s string) bool {
	t := strings.TrimSpace(strings.TrimRight(s, ".–—-"))
	if t == "" {
		return false
	}
	for _, r := range t {
		if r >= '0' && r <= '9' {
			continue
		}
		if strings.ContainsRune("IVXLCDMivxlcdm", r) {
			continue
		}
		return false
	}
	return true
}

func isEndnoteHeading(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(low, "notes ") || strings.HasPrefix(low, "note ")
}

type textBlock struct {
	start, end int
	text       string
	heading    bool
}

func blocksInRange(blocks []textBlock, start, end int) ([]string, []int) {
	var out []string
	var headings []int
	for _, b := range blocks {
		if b.end <= start || b.start >= end {
			continue
		}
		if t := strings.TrimSpace(b.text); t != "" {
			if b.heading {
				headings = append(headings, len(out))
			}
			out = append(out, t)
		}
	}
	return out, headings
}

func anchoredTextWithBlocks(doc *html.Node) (string, map[string]int, []textBlock) {
	var sb strings.Builder
	bounds := map[string]int{}
	var blocks []textBlock
	type openBlock struct {
		start int
		sb    *strings.Builder
	}
	var stack []openBlock
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "head":
				return
			case "p", "li", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6",
				"td", "th", "caption", "figcaption", "dt", "dd":
				isHeading := n.Data[0] == 'h'
				start := sb.Len()
				inner := &strings.Builder{}
				stack = append(stack, openBlock{start: start, sb: inner})
				defer func() {
					b := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					blocks = append(blocks, textBlock{start: b.start, end: sb.Len(), text: b.sb.String(), heading: isHeading})
				}()
			case "div", "section", "article", "aside":
				if hasBlockDescendant(n) {
					break
				}
				start := sb.Len()
				inner := &strings.Builder{}
				stack = append(stack, openBlock{start: start, sb: inner})
				defer func() {
					b := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					t := strings.TrimSpace(b.sb.String())
					if t == "" {
						return
					}
					blocks = append(blocks, textBlock{start: b.start, end: sb.Len(), text: t, heading: false})
				}()
			}
			if id := attrValue(n, "id"); id != "" {
				if _, ok := bounds[id]; !ok {
					bounds[id] = sb.Len()
				}
			}
			if name := attrValue(n, "name"); name != "" {
				if _, ok := bounds[name]; !ok {
					bounds[name] = sb.Len()
				}
			}
		}
		if n.Type == html.TextNode {
			chunk := strings.Join(strings.Fields(n.Data), " ")
			if chunk == "" {
				return
			}
			if sb.Len() > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(chunk)
			if len(stack) > 0 {
				b := &stack[len(stack)-1]
				if b.sb.Len() > 0 {
					b.sb.WriteByte(' ')
				}
				b.sb.WriteString(chunk)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return sb.String(), bounds, blocks
}

func hasBlockDescendant(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			switch c.Data {
			case "p", "li", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6",
				"td", "th", "caption", "figcaption", "dt", "dd", "table":
				return true
			}
		}
		if hasBlockDescendant(c) {
			return true
		}
	}
	return false
}

func splitByHeadings(raw []byte) ([]Section, bool) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, false
	}
	type piece struct {
		title    string
		text     strings.Builder
		paras    []string
		headings []int
	}
	var pieces []*piece
	var current *piece
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "head":
				return
			case "h1", "h2", "h3":
				current = &piece{title: strings.Join(strings.Fields(nodeText(n)), " ")}
				pieces = append(pieces, current)
				return
			case "p", "li", "blockquote":
				if current != nil {
					if t := nodeChunkText(n); t != "" {
						if len(current.paras) > 0 {
							current.text.WriteByte(' ')
						}
						current.text.WriteString(t)
						current.paras = append(current.paras, t)
					}
				}
				return
			}
		}
		if n.Type == html.TextNode && current != nil {
			chunk := strings.Join(strings.Fields(n.Data), " ")
			if chunk != "" {
				if current.text.Len() > 0 {
					current.text.WriteByte(' ')
				}
				current.text.WriteString(chunk)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	var out []Section
	for _, p := range pieces {
		text := strings.TrimSpace(p.text.String())
		if p.title == "" || text == "" {
			continue
		}
		out = append(out, Section{Path: []string{p.title}, Title: p.title, Text: text, Paragraphs: append([]string(nil), p.paras...), ParagraphHeadings: append([]int(nil), p.headings...)})
	}
	if len(out) < 3 {
		return nil, false
	}
	return out, true
}

func splitByParagraphs(paras []string, title string) ([]Section, bool) {
	if len(paras) < 6 {
		return nil, false
	}
	isCandidate := func(i int) (kind string, ok bool) {
		s := strings.TrimSpace(paras[i])
		if s == "" || len([]rune(s)) > 110 {
			return "", false
		}
		if strings.HasSuffix(s, ".") || strings.HasSuffix(s, "!") || strings.HasSuffix(s, "?") {
			return "", false
		}
		if strings.Contains(s, "—") || strings.Contains(s, "--") {
			return "", false
		}
		if strings.HasPrefix(strings.ToUpper(s), "CHAPTER ") || strings.HasPrefix(strings.ToUpper(s), "PART ") {
			return "marker", true
		}
		if isArabicTitle(s) {
			return "arabic", true
		}
		if isRomanTitle(s) {
			return "roman", true
		}
		return "", false
	}
	hasLongAfter := func(i int) bool {
		for j := i + 1; j < len(paras) && j <= i+4; j++ {
			if len([]rune(strings.TrimSpace(paras[j]))) >= 400 {
				return true
			}
		}
		return false
	}
	type cand struct {
		idx  int
		kind string
	}
	var cands []cand
	for i := range paras {
		if kind, ok := isCandidate(i); ok && hasLongAfter(i) {
			cands = append(cands, cand{idx: i, kind: kind})
		}
	}
	runLen := func(kind string) int {
		if kind == "marker" {
			best := 0
			for _, c := range cands {
				if c.kind == kind {
					best++
				}
			}
			return best
		}
		best, cur := 0, 0
		prev := 0
		for _, c := range cands {
			if c.kind != kind {
				continue
			}
			n := leadingNumber(paras[c.idx])
			if n == prev+1 {
				cur++
			} else {
				cur = 1
			}
			prev = n
			if cur > best {
				best = cur
			}
		}
		return best
	}
	ar := runLen("arabic")
	rm := runLen("roman")
	mk := runLen("marker")
	if ar < 3 && rm < 3 && mk < 3 {
		return nil, false
	}
	hurdles := append([]cand(nil), cands...)
	var out []Section
	var part, chapter string
	var chPath []string
	for i, h := range hurdles {
		end := len(paras)
		if i+1 < len(hurdles) {
			end = hurdles[i+1].idx
		}
		hText := strings.TrimSpace(paras[h.idx])
		switch h.kind {
		case "marker":
			chapter = hText
			part = ""
			chPath = []string{chapter}
		case "arabic":
			part = hText
			chPath = nil
			if chapter != "" {
				chPath = append(chPath, chapter)
			}
			chPath = append(chPath, part)
		case "roman":
			chPath = nil
			if chapter != "" {
				chPath = []string{chapter}
			}
			if part != "" {
				chPath = append(chPath, part)
			}
			chPath = append(chPath, hText)
		}
		path := append([]string(nil), chPath...)
		if len(path) == 0 {
			path = []string{hText}
		}
		text := strings.TrimSpace(strings.Join(paras[h.idx+1:end], "\n\n"))
		if text == "" {
			continue
		}
		bodyParas := paras[h.idx+1 : end]
		var bodyHeadings []int
		for _, hh := range hurdles {
			if hh.idx <= h.idx || hh.idx >= end {
				continue
			}
			bodyHeadings = append(bodyHeadings, hh.idx-(h.idx+1))
		}
		out = append(out, Section{Path: path, Title: hText, Text: text, Paragraphs: append([]string(nil), bodyParas...), ParagraphHeadings: bodyHeadings})
	}
	if len(out) < 3 {
		return nil, false
	}
	return out, true
}

func isArabicTitle(s string) bool {
	i := strings.IndexByte(s, '.')
	if i <= 0 || i > 4 {
		return false
	}
	rest := s[i+1:]
	if strings.TrimSpace(rest) == "" {
		return false
	}
	for _, r := range s[:i] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func splitByUnnumberedTitles(paras []string) ([]Section, bool) {
	if len(paras) < 12 {
		return nil, false
	}
	var marks []int
	for i, p := range paras {
		if !isUnnumberedTitleLine(p) {
			continue
		}
		if !hasLongParagraphAfter(paras, i) {
			continue
		}
		marks = append(marks, i)
	}
	if len(marks) < 3 {
		return nil, false
	}
	var out []Section
	if marks[0] > 2 {
		lead := strings.TrimSpace(strings.Join(paras[:marks[0]], "\n\n"))
		if len([]rune(lead)) >= 200 {
			head := strings.TrimSpace(paras[marks[0]])
			body := []string{lead}
			body = append(body, paras[marks[0]+1:nextMark(marks, 0, len(paras))]...)
			out = append(out, Section{
				Path:       []string{head},
				Title:      head,
				Text:       strings.TrimSpace(strings.Join(body, "\n\n")),
				Paragraphs: append([]string(nil), body...),
			})
			marks = marks[1:]
		}
	}
	for k, start := range marks {
		end := nextMark(marks, k, len(paras))
		title := strings.TrimSpace(paras[start])
		body := paras[start+1 : end]
		text := strings.TrimSpace(strings.Join(body, "\n\n"))
		if text == "" {
			continue
		}
		out = append(out, Section{
			Path:       []string{title},
			Title:      title,
			Text:       text,
			Paragraphs: append([]string(nil), body...),
		})
	}
	if len(out) < 3 {
		return nil, false
	}
	return out, true
}

func nextMark(marks []int, k, total int) int {
	if k+1 < len(marks) {
		return marks[k+1]
	}
	return total
}

func isUnnumberedTitleLine(p string) bool {
	t := strings.TrimSpace(p)
	if t == "" {
		return false
	}
	r := []rune(t)
	if len(r) > 80 {
		return false
	}
	switch r[len(r)-1] {
	case '.', '!', '?', ',', ';', ':', '—', '–', '-', ')':
		return false
	}
	if strings.HasPrefix(t, "—") || strings.HasPrefix(t, "--") {
		return false
	}
	lower := strings.ToLower(t)
	for _, bad := range []string{"http", "www.", "isbn", "(translator", "translator’s note", "notes", "footnote"} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	if bareNumeral.MatchString(t) {
		return false
	}
	words := strings.Fields(t)
	capWords := 0
	alphaWords := 0
	for _, w := range words {
		for _, c := range w {
			if unicode.IsLetter(c) {
				alphaWords++
				break
			}
		}
		for _, c := range w {
			if unicode.IsLetter(c) {
				if unicode.IsUpper(c) || unicode.IsTitle(c) {
					capWords++
				}
				break
			}
		}
	}
	if alphaWords == 0 || capWords*2 < alphaWords {
		return false
	}
	return true
}

func hasLongParagraphAfter(paras []string, i int) bool {
	if i+1 >= len(paras) {
		return false
	}
	next := strings.TrimSpace(paras[i+1])
	if next == "" || next[0] == 0xe2 {
		return false
	}
	first := []rune(next)[0]
	if unicode.IsLower(first) {
		return false
	}
	for j := i + 1; j < len(paras) && j <= i+5; j++ {
		if len([]rune(strings.TrimSpace(paras[j]))) >= 350 {
			return true
		}
	}
	return false
}

func isRomanTitle(s string) bool {
	i := strings.IndexByte(s, '.')
	if i <= 0 || i > 6 {
		return false
	}
	if strings.TrimSpace(s[i+1:]) == "" {
		return false
	}
	for _, r := range s[:i] {
		if !strings.ContainsRune("IVXLCDM", r) {
			return false
		}
	}
	return true
}

func leadingNumber(s string) int {
	i := strings.IndexByte(s, '.')
	if i <= 0 {
		return 0
	}
	n := 0
	for _, r := range s[:i] {
		if r < '0' || r > '9' {
			if r == 'I' {
				n = n*10 + 1
				continue
			}
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

type tocEntry struct {
	title string
	entry string
	frag  string
	depth int
}

type toc struct {
	entries []tocEntry
}

func (t toc) nameFor(entry string) (string, bool) {
	entry = cleanEPUBPath(entry)
	for _, e := range t.entries {
		if e.entry == entry && e.frag == "" && strings.TrimSpace(e.title) != "" {
			return e.title, true
		}
	}
	return "", false
}

func readTOC(zr *zip.Reader, opfPath, navPath, ncxPath string) toc {
	var best toc
	if navPath != "" {
		if raw, err := readZipFile(zr, navPath); err == nil {
			if t := parseNav(raw, navPath, opfPath, zipEntryExists(zr)); len(t.entries) > len(best.entries) {
				best = t
			}
		}
	}
	if ncxPath != "" {
		if raw, err := readZipFile(zr, ncxPath); err == nil {
			if t := parseNCX(raw, ncXPathForResolve(ncxPath), opfPath, zipEntryExists(zr)); len(t.entries) > len(best.entries) {
				best = t
			}
		}
	}
	return best
}

func ncXPathForResolve(p string) string { return p }

func resolveHref(raw, navPath, opfPath string) (entry, frag string) {
	raw = strings.TrimSpace(raw)
	if i := strings.IndexByte(raw, '#'); i >= 0 {
		frag = raw[i+1:]
		raw = raw[:i]
	}
	raw = decodePercent(raw)
	if raw == "" {
		return cleanEPUBPath(navPath), frag
	}
	navDir := path.Dir(navPath)
	return cleanEPUBPath(path.Join(navDir, raw)), frag
}

func resolveHrefWithFallback(raw, navPath, opfPath string, exists func(string) bool) (entry, frag string) {
	entry, frag = resolveHref(raw, navPath, opfPath)
	if exists == nil || exists(entry) {
		return entry, frag
	}
	clean := strings.TrimSpace(raw)
	if i := strings.IndexByte(clean, '#'); i >= 0 {
		clean = clean[:i]
	}
	clean = decodePercent(clean)
	if clean == "" || opfPath == "" {
		return entry, frag
	}
	alt := cleanEPUBPath(path.Join(path.Dir(opfPath), clean))
	if exists(alt) {
		return alt, frag
	}
	return entry, frag
}

func zipEntryExists(zr *zip.Reader) func(string) bool {
	return func(name string) bool {
		name = cleanEPUBPath(name)
		for _, f := range zr.File {
			if cleanEPUBPath(f.Name) == name {
				return true
			}
		}
		return false
	}
}

func decodePercent(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '%' || i+2 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		v, ok := hexByte(s[i+1], s[i+2])
		if !ok {
			b.WriteByte(s[i])
			continue
		}
		b.WriteByte(v)
		i += 2
	}
	return b.String()
}

func hexByte(a, b byte) (byte, bool) {
	hi, ok1 := hexVal(a)
	lo, ok2 := hexVal(b)
	if !ok1 || !ok2 {
		return 0, false
	}
	return hi<<4 | lo, true
}

func hexVal(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

func parseNav(raw []byte, navPath, opfPath string, exists func(string) bool) toc {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return toc{}
	}
	var out toc
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "nav" {
			epubType := attrValue(n, "epub:type")
			if epubType == "" {
				epubType = attrValue(n, "type")
			}
			if strings.Contains(epubType, "toc") {
				var list func(*html.Node, int)
				list = func(x *html.Node, depth int) {
					if x.Type == html.ElementNode && x.Data == "li" {
						hadLink := false
						var itemDepth int
						for c := x.FirstChild; c != nil; c = c.NextSibling {
							if c.Type == html.ElementNode && c.Data == "a" {
								href := attrValue(c, "href")
								title := strings.Join(strings.Fields(nodeText(c)), " ")
								if href != "" && title != "" {
									entry, frag := resolveHrefWithFallback(href, navPath, opfPath, exists)
									out.entries = append(out.entries, tocEntry{title: title, entry: entry, frag: frag, depth: depth})
									hadLink = true
								}
							} else if c.Type == html.ElementNode && (c.Data == "ol" || c.Data == "ul") {
								next := depth + 1
								if !hadLink {
									next = depth
								}
								itemDepth = next
								list(c, next)
							}
						}
						_ = itemDepth
						return
					}
					for c := x.FirstChild; c != nil; c = c.NextSibling {
						list(c, depth)
					}
				}
				list(n, 0)
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out
}

func attrValue(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func parseNCX(raw []byte, ncxPath, opfPath string, exists func(string) bool) toc {
	type pointXML struct {
		Label struct {
			Text string `xml:"text"`
		} `xml:"navLabel"`
		Content struct {
			Src string `xml:"src,attr"`
		} `xml:"content"`
	}
	var out toc
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var stack []pointXML
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return toc{}
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "navPoint":
				stack = append(stack, pointXML{})
			case "text":
				if len(stack) > 0 {
					var s string
					if err := dec.DecodeElement(&s, &t); err == nil {
						stack[len(stack)-1].Label.Text = s
					}
				}
			case "content":
				if len(stack) > 0 {
					for _, a := range t.Attr {
						if a.Name.Local == "src" {
							stack[len(stack)-1].Content.Src = a.Value
						}
					}
				}
			}
		case xml.EndElement:
			if t.Name.Local == "navPoint" && len(stack) > 0 {
				p := stack[len(stack)-1]
				depth := len(stack) - 1
				stack = stack[:len(stack)-1]
				title := strings.Join(strings.Fields(p.Label.Text), " ")
				if p.Content.Src != "" && title != "" {
					entry, frag := resolveHrefWithFallback(p.Content.Src, ncxPath, opfPath, exists)
					out.entries = append(out.entries, tocEntry{title: title, entry: entry, frag: frag, depth: depth})
				}
			}
		}
	}
	return out
}

func cleanEPUBPath(p string) string {
	p = path.Clean(strings.TrimPrefix(p, "./"))
	return strings.TrimPrefix(p, "/")
}

func hasTOCEntry(targetIndex map[string]int, entry string) bool {
	_, ok := targetIndex[entry]
	return ok
}

func uniqueTOCSpineTargets(toc toc, spineFiles map[string]bool) ([]string, map[string]int) {
	targetOrder := []string{}
	targetIndex := map[string]int{}
	for _, e := range toc.entries {
		if e.entry == "" || !spineFiles[e.entry] {
			continue
		}
		if _, ok := targetIndex[e.entry]; !ok {
			targetIndex[e.entry] = len(targetOrder)
			targetOrder = append(targetOrder, e.entry)
		}
	}
	return targetOrder, targetIndex
}

func isTrailingNotesCandidate(singleDoc bool, targetOrder []string, entries []tocEntry, targetIndex map[string]int, entry string, i, lastTargetIdx int) bool {
	return !singleDoc && len(targetOrder) >= 2 && len(entries) == 0 && !hasTOCEntry(targetIndex, entry) && i > lastTargetIdx
}

func isApparatusDoc(d spineDoc) bool {
	low := strings.ToLower(strings.TrimSpace(d.text))
	base := strings.ToLower(path.Base(d.entry))
	if base == "notice.html" || base == "notice.xhtml" || base == "nav.xhtml" || base == "follow_library_promo.xhtml" {
		return true
	}
	if strings.HasPrefix(low, "explore the library") {
		return true
	}
	if strings.HasPrefix(low, "notice this book was produced in epub format by the internet archive") {
		return true
	}
	if isContentsPage(low) || isTitlePage(low) {
		return true
	}
	if strings.HasPrefix(low, "cover design:") || strings.HasPrefix(low, "copyright ©") {
		return true
	}
	if strings.Contains(low, "all rights reserved") && len([]rune(low)) < 900 {
		return true
	}
	if strings.HasPrefix(low, "a bestselling classic") {
		return true
	}
	return false
}

func isContentsPage(low string) bool {
	if len([]rune(low)) > 2500 {
		return false
	}
	if strings.Contains(low, "table of contents") {
		return true
	}
	runes := []rune(low)
	head := low
	if len(runes) > 160 {
		head = string(runes[:160])
	}
	if strings.Contains(head, "contents") {
		return true
	}
	if len(runes) < 900 && (strings.HasPrefix(low, "chapter ") || strings.HasPrefix(low, "part ")) {
		digits := 0
		for _, r := range low {
			if r >= '0' && r <= '9' {
				digits++
			}
		}
		if digits >= 6 && !strings.Contains(low, ".") {
			return true
		}
	}
	return false
}

func isTitlePage(low string) bool {
	if len([]rune(low)) > 220 {
		return false
	}
	compact := spacedLetters(low)
	if !strings.Contains(low, "copyright") && !strings.Contains(compact, "authorized") && !strings.Contains(low, "edition") && !strings.Contains(low, "foreword by") {
		return false
	}
	return true
}

func spacedLetters(s string) string {
	var b strings.Builder
	lastSpace := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' {
			if !lastSpace {
				b.WriteRune(' ')
			}
			lastSpace = true
			continue
		}
		lastSpace = false
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(strings.ToLower(b.String())), "")
}

func filterSingleDocTitleStub(docs []spineDoc) []spineDoc {
	if len(docs) != 2 {
		return docs
	}
	first := len([]rune(strings.TrimSpace(docs[0].text)))
	second := len([]rune(strings.TrimSpace(docs[1].text)))
	if first > 0 && first < 250 && second > 0 && second*10 >= (first+second)*8 {
		return docs[1:]
	}
	return docs
}

func bookTitleFromOPF(title string) string {
	title = strings.TrimSpace(title)
	if i := strings.Index(title, " by "); i > 0 {
		title = title[:i]
	}
	return strings.TrimSpace(title)
}

func mergeTitleOnlySections(sections []Section) []Section {
	out := make([]Section, 0, len(sections))
	for i, s := range sections {
		if isTitleOnlySection(s) && i+1 < len(sections) {
			next := sections[i+1]
			if lead := strings.TrimSpace(s.Text); lead != "" {
				next.Text = lead + " " + next.Text
			}
			sections[i+1] = next
			continue
		}
		if isTitleOnlySection(s) {
			continue
		}
		out = append(out, s)
	}
	return out
}

func isTitleOnlySection(s Section) bool {
	text := strings.Join(strings.Fields(s.Text), " ")
	title := strings.Join(strings.Fields(s.Title), " ")
	return text != "" && text == title
}

func dropLeadingTitleStubs(sections []Section, bookTitle string) []Section {
	lowTitle := strings.ToLower(strings.TrimSpace(bookTitle))
	cut := 0
	for cut < len(sections) {
		s := sections[cut]
		text := strings.ToLower(strings.TrimSpace(s.Text))
		title := strings.ToLower(strings.TrimSpace(s.Title))
		if len([]rune(text)) >= 900 {
			break
		}
		isBookTitle := lowTitle != "" && (strings.HasPrefix(title, lowTitle) || strings.HasPrefix(text, lowTitle))
		isRights := strings.Contains(text, "p.o. box") && strings.Contains(text, "creative commons")
		isRights = isRights || strings.Contains(text, "all rights reserved") || strings.Contains(text, "copyright ©")
		if !isBookTitle && !isRights {
			break
		}
		cut++
	}
	if cut == 0 {
		return sections
	}
	return sections[cut:]
}

func filterLeadingApparatus(docs []spineDoc, _ toc, _ map[string]bool, targetIndex map[string]int, lastTargetIdx int) []spineDoc {
	if lastTargetIdx < 0 || len(targetIndex) == 0 {
		return docs
	}
	firstTarget := -1
	for i, d := range docs {
		if _, ok := targetIndex[d.entry]; ok {
			firstTarget = i
			break
		}
	}
	if firstTarget <= 0 {
		return docs
	}
	out := make([]spineDoc, 0, len(docs))
	for _, d := range docs[:firstTarget] {
		if d.heading != "" && !isFrontMatterTitle(d.heading) {
			out = append(out, d)
		}
	}
	for _, d := range docs[firstTarget:] {
		if _, ok := targetIndex[d.entry]; !ok && d.heading != "" {
			if isFrontMatterTitle(d.heading) {
				continue
			}
		}
		out = append(out, d)
	}
	return out
}

func pagePerFile(docs []spineDoc) bool {
	if len(docs) == 0 {
		return false
	}
	total, pageHeaded := 0, 0
	for _, d := range docs {
		if isApparatusDoc(d) {
			continue
		}
		total++
		if hasPageHead(d.pageHead) {
			pageHeaded++
		}
	}
	return total > 0 && pageHeaded*10 >= total*9
}

func hasPageHead(text string) bool {
	trimmed := strings.TrimSpace(text)
	if len(trimmed) < 5 || !strings.EqualFold(trimmed[:4], "page") {
		return false
	}
	i := 4
	for i < len(trimmed) && (trimmed[i] == ' ' || trimmed[i] == '	') {
		i++
	}
	start := i
	for i < len(trimmed) && trimmed[i] >= '0' && trimmed[i] <= '9' {
		i++
	}
	return i > start
}

func mergePagePerFileDocs(docs []spineDoc) []spineDoc {
	var first *spineDoc
	var text strings.Builder
	var paras []string
	for i := range docs {
		d := docs[i]
		if isApparatusDoc(d) {
			continue
		}
		t := strings.TrimSpace(d.text)
		if t == "" {
			continue
		}
		if first == nil {
			first = &docs[i]
		}
		if len(d.paragraphs) > 0 {
			paras = append(paras, d.paragraphs...)
		} else {
			paras = append(paras, t)
		}
		if text.Len() > 0 {
			prev := text.String()
			switch {
			case strings.HasSuffix(prev, "-"):
				trimmed := strings.TrimRight(prev, "-")
				text.Reset()
				text.WriteString(trimmed)
			case endsSentence(prev):
				text.WriteByte(' ')
			default:
				text.WriteByte(' ')
			}
		}
		text.WriteString(t)
	}
	if text.Len() == 0 || first == nil {
		return docs
	}
	merged := spineDoc{
		entry:      first.entry,
		text:       text.String(),
		paragraphs: paras,
		heading:    first.heading,
		pageHead:   first.pageHead,
	}
	return []spineDoc{merged}
}

func endsSentence(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return true
	}
	r := []rune(t)
	last := r[len(r)-1]
	switch last {
	case '.', '!', '?', ':', ';', '"', '”', '’', ')':
		return true
	}
	return false
}

func appendTrailingNote(notesSection *Section, d spineDoc, n int) *Section {
	noteDoc := trailingNoteSection(d, n)
	if notesSection == nil {
		return &Section{
			Path:              []string{"Notes"},
			Title:             "Notes",
			Text:              noteDoc.Text,
			Paragraphs:        noteDoc.Paragraphs,
			ParagraphHeadings: noteDoc.ParagraphHeadings,
			ParagraphStarts:   noteDoc.ParagraphStarts,
			HeadingStarts:     noteDoc.HeadingStarts,
		}
	}
	mergeIntoPrevious(notesSection, noteDoc)
	return notesSection
}

func trailingNoteSection(d spineDoc, n int) Section {
	title := fmt.Sprintf("Notes %d", n)
	if h := strings.TrimSpace(d.heading); h != "" {
		title = h
	}
	path := []string{title}
	paras, headings := d.paragraphs, d.paragraphHeadings
	paras, headings = cleanBlockHeadings(paras, headings, path)
	return Section{
		Path:              path,
		Title:             title,
		Text:              d.text,
		Paragraphs:        paras,
		ParagraphHeadings: headings,
	}
}

func isFrontMatterTitle(title string) bool {
	low := strings.ToLower(strings.TrimSpace(title))
	switch low {
	case "table of contents", "contents", "copyright", "title page",
		"cover", "colophon", "acknowledgements", "acknowledgments",
		"abbreviations", "list of abbreviations", "editorial note",
		"list of figures", "list of tables", "list of plates", "list of illustrations",
		"list of maps", "license", "licence", "gutenberg", "gutemberg":
		return true
	}
	return strings.Contains(low, " - ") && strings.Contains(low, "notice")
}

func isIndexTitle(title string) bool {
	switch strings.ToLower(strings.TrimSpace(title)) {
	case "index", "subject index", "name index", "author index", "index of names",
		"index nominum", "index rerum", "analytical contents list", "contents list",
		"glossary & index", "index & glossary":
		return true
	}
	low := strings.ToLower(strings.TrimSpace(title))
	return strings.HasPrefix(low, "index ") || strings.HasSuffix(low, " contents list")
}

func isGutenbergBoilerplate(text string) bool {
	low := strings.ToLower(strings.TrimSpace(text))
	if strings.Contains(low, "*** end of this project gutenberg ebook") {
		return true
	}
	if strings.HasPrefix(low, "the project gutenberg ebook of ") && len([]rune(low)) < 4000 {
		return true
	}
	return strings.HasPrefix(low, "this ebook is for the use of anyone anywhere")
}

func dropEmptySections(sections []Section) []Section {
	out := make([]Section, 0, len(sections))
	for _, s := range sections {
		if strings.TrimSpace(s.Text) == "" {
			continue
		}
		out = append(out, s)
	}
	return out
}

func dropGutenbergSections(sections []Section) []Section {
	out := make([]Section, 0, len(sections))
	for _, s := range sections {
		if isGutenbergBoilerplate(s.Text) {
			continue
		}
		out = append(out, s)
	}
	return out
}

func openEPUB(ctx context.Context, item Item, ref string, opts Options) (*zip.Reader, func(), error) {
	if item.Locator != LocatorURL {
		rc, err := zip.OpenReader(ref)
		if err != nil {
			return nil, nil, fmt.Errorf("open epub: %w", err)
		}
		return &rc.Reader, func() { _ = rc.Close() }, nil
	}

	if opts.Fetch == nil {
		return nil, nil, fmt.Errorf("fetch a remote epub (%s) without a fetcher", display(ref))
	}
	raw, err := opts.Fetch.GetBookFile(ctx, ref, opts.maxBytes())
	if err != nil {
		return nil, nil, fmt.Errorf("fetch epub: %w", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, nil, fmt.Errorf("open epub from %s: %w", display(ref), err)
	}
	return zr, func() {}, nil
}

func epubOPFPath(zr *zip.Reader) (string, error) {
	raw, err := readZipFile(zr, "META-INF/container.xml")
	if err != nil {
		return "", fmt.Errorf("extract epub: no container.xml: %w", err)
	}
	var c struct {
		Rootfiles []struct {
			FullPath  string `xml:"full-path,attr"`
			MediaType string `xml:"media-type,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err := xml.Unmarshal(raw, &c); err != nil {
		return "", fmt.Errorf("extract epub: parse container.xml: %w", err)
	}
	for _, rf := range c.Rootfiles {
		if rf.FullPath != "" {
			return rf.FullPath, nil
		}
	}
	return "", fmt.Errorf("extract epub: container.xml names no rootfile")
}

func readZipXML(zr *zip.Reader, name string) ([]byte, error) {
	raw, err := readZipFile(zr, name)
	if err != nil {
		return nil, fmt.Errorf("extract epub: read %s: %w", path.Base(name), err)
	}
	return raw, nil
}

func readZipFile(zr *zip.Reader, name string) ([]byte, error) {
	name = cleanEPUBPath(name)
	for _, f := range zr.File {
		if cleanEPUBPath(f.Name) != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer func() { _ = rc.Close() }()
		return io.ReadAll(io.LimitReader(rc, 8<<20))
	}
	return nil, fmt.Errorf("entry %s not found", name)
}

func xhtmlText(raw []byte) (text, title string) {
	doc, err := html.Parse(strings.NewReader(string(raw)))
	if err != nil {
		return "", ""
	}
	var sb strings.Builder
	walkText(doc, &sb, &title)
	out := strings.Join(strings.Fields(sb.String()), " ")
	return out, strings.TrimSpace(title)
}

func xhtmlTitle(raw []byte) string {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return ""
	}
	var title string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "title" && title == "" {
			title = strings.Join(strings.Fields(nodeText(n)), " ")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return strings.TrimSpace(title)
}

func xhtmlBlockParagraphs(raw []byte) ([]string, []int) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, nil
	}
	var out []string
	var headings []int
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "head":
				return
			case "p", "li", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6",
				"td", "th", "caption", "figcaption", "dt", "dd":
				t := nodeChunkText(n)
				if t != "" {
					if n.Data[0] == 'h' && validHeadingText(t) {
						headings = append(headings, len(out))
					}
					out = append(out, t)
				}
				return
			case "div", "section", "article", "aside":
				if !hasBlockDescendant(n) {
					if t := nodeChunkText(n); t != "" {
						out = append(out, t)
					}
					return
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out, headings
}

func validHeadingText(t string) bool {
	if !holdsWords(t) {
		return false
	}
	r := []rune(t)
	if len(r) > maxHeadingRunes {
		return false
	}
	if isEndnoteHeading(t) {
		return false
	}
	if len(r) > 90 && strings.ContainsAny(t, ".!?") {
		return false
	}
	return true
}

const maxHeadingRunes = 120

func xhtmlParagraphs(raw []byte) (paras []string, headings []int, title string) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, ""
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "head":
				return
			case "h1", "h2", "h3", "h4", "p", "li", "blockquote", "div":
				t := nodeChunkText(n)
				if t != "" {
					if (n.Data == "h1" || n.Data == "h2" || n.Data == "h3") && title == "" {
						title = t
					}
					if n.Data[0] == 'h' {
						headings = append(headings, len(paras))
					}
					paras = append(paras, t)
				}
				if n.Data == "div" {
					for c := n.FirstChild; c != nil; c = c.NextSibling {
						walk(c)
					}
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return paras, headings, strings.TrimSpace(title)
}

func walkText(n *html.Node, sb *strings.Builder, title *string) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "script", "style", "head", "title":
			return
		case "h1", "h2", "h3":
			if *title == "" {
				*title = nodeText(n)
			}
		}
	}
	if n.Type == html.TextNode {
		sb.WriteString(n.Data)
		sb.WriteByte(' ')
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkText(c, sb, title)
	}
}

func nodeText(n *html.Node) string {
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			sb.WriteString(c.Data)
		} else {
			sb.WriteString(nodeText(c))
		}
	}
	return strings.Join(strings.Fields(sb.String()), " ")
}

func nodeChunkText(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.ElementNode {
			switch cur.Data {
			case "script", "style", "head":
				return
			}
		}
		if cur.Type == html.TextNode {
			sb.WriteString(cur.Data)
			sb.WriteByte(' ')
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(sb.String()), " ")
}

func dropEPUBDotLeaderSections(sections []Section) []Section {
	out := make([]Section, 0, len(sections))
	for _, s := range sections {
		if dotLeader.MatchString(s.Title) || looksLikeTableOfContentsBody(s.Text) {
			continue
		}
		out = append(out, stripEPUBTrailingTOCLinks(s))
	}
	return out
}

var epubTOCLinkLeaf = regexp.MustCompile(`(?i)^(?:(?:chapter|part|section|book)\s+[\divxlcdm]+\s*[|–—-]\s*)?(?:table of )?contents(?: for [^.]+)?$`)

func stripEPUBTrailingTOCLinks(s Section) Section {
	if len(s.Paragraphs) == 0 {
		if trimmed := stripTrailingTOCLinkText(s.Text); trimmed != s.Text {
			s.Text = trimmed
		}
		return s
	}
	kept := make([]string, 0, len(s.Paragraphs))
	keptHeads := make([]int, 0, len(s.ParagraphHeadings))
	oldToNew := map[int]int{}
	changed := false
	for i, p := range s.Paragraphs {
		trimmed := stripTrailingTOCLinkText(p)
		if epubTOCLinkLeaf.MatchString(strings.TrimSpace(p)) || strings.TrimSpace(trimmed) == "" {
			if i == len(s.Paragraphs)-1 {
				changed = true
				continue
			}
		}
		if trimmed != p {
			changed = true
		}
		oldToNew[i] = len(kept)
		kept = append(kept, trimmed)
	}
	for _, h := range s.ParagraphHeadings {
		if idx, ok := oldToNew[h]; ok && idx < len(kept) {
			keptHeads = append(keptHeads, idx)
		}
	}
	if changed {
		s.Paragraphs = kept
		s.ParagraphHeadings = keptHeads
		s.Text = stripTrailingTOCLinkText(s.Text)
		s.ParagraphStarts = nil
	}
	return s
}

var epubTrailingTOCSuffix = regexp.MustCompile(`(?i)(?:\s+[|–—-]\s+|\s+)(?:table of )?contents(?: for [^.]+?(?:\.\s*(?:vol\.?|volume)\s*[ivxlcdm\d]+\.?)?)?\s*$`)

func stripTrailingTOCLinkText(text string) string {
	trimmed := strings.TrimSpace(text)
	if epubTOCLinkLeaf.MatchString(trimmed) {
		return ""
	}
	return strings.TrimSpace(epubTrailingTOCSuffix.ReplaceAllString(trimmed, ""))
}

func looksLikeTableOfContentsBody(text string) bool {
	if len([]rune(text)) > 6_000 {
		return false
	}
	return dotLeader.MatchString(text) && strings.Count(text, "....")+strings.Count(text, ". . .") >= 3
}

var embeddedChapterLabel = regexp.MustCompile(`(?i)^(chapter|part)\s+(one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|[0-9]{1,3}|[ivxlcdm]{1,8})(?:\s*[:.\-–—]?\s+|$)`)

func splitByEmbeddedChapterLabels(paras []string) ([]Section, bool) {
	if len(paras) < 6 {
		return nil, false
	}
	type mark struct {
		idx   int
		title string
		rest  string
	}
	var marks []mark
	for i, p := range paras {
		t := strings.TrimSpace(p)
		loc := embeddedChapterLabel.FindStringIndex(t)
		if loc == nil {
			continue
		}
		label := strings.TrimSpace(t[:loc[1]])
		rest := strings.TrimSpace(t[loc[1]:])
		if len([]rune(rest)) < 150 {
			continue
		}
		marks = append(marks, mark{idx: i, title: label, rest: rest})
	}
	if len(marks) < 3 {
		return nil, false
	}
	var out []Section
	if marks[0].idx > 0 {
		leadParas := paras[:marks[0].idx]
		lead := strings.TrimSpace(strings.Join(leadParas, "\n\n"))
		if len([]rune(lead)) >= 200 {
			title := strings.TrimSpace(leadParas[0])
			body := leadParas[1:]
			out = append(out, Section{
				Path:       []string{title},
				Title:      title,
				Text:       strings.TrimSpace(strings.Join(body, "\n\n")),
				Paragraphs: append([]string(nil), body...),
			})
		}
	}
	for k, m := range marks {
		end := len(paras)
		if k+1 < len(marks) {
			end = marks[k+1].idx
		}
		body := append([]string{m.rest}, paras[m.idx+1:end]...)
		text := strings.TrimSpace(strings.Join(body, "\n\n"))
		if text == "" {
			continue
		}
		out = append(out, Section{
			Path:       []string{m.title},
			Title:      m.title,
			Text:       text,
			Paragraphs: append([]string(nil), body...),
		})
	}
	if len(out) < 3 {
		return nil, false
	}
	return out, true
}
