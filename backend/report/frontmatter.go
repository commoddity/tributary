package report

import (
	"fmt"
	"html"
	"strings"
	"time"
)

type frontMatter struct {
	Question string
	Method   string
	Created  time.Time
	Abstract string
	Sections []tocEntry
	Stats    documentStats
}

type tocEntry struct {
	Title string
	ID    string
}

type documentStats struct {
	Articles int
	Books    int
	Other    int
	Sources  int
	Words    int
	Reading  int
}

func methodLabel(method string) string {
	words := strings.Fields(strings.ReplaceAll(strings.TrimSpace(method), "-", " "))
	if len(words) == 0 {
		return ""
	}
	for i, word := range words {
		if word == "" {
			continue
		}
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}

func countSources(sources []Source) documentStats {
	seenDoc := make(map[int64]bool, len(sources))
	seenTitle := make(map[string]bool, len(sources))
	stats := documentStats{Sources: len(sources)}
	for _, src := range sources {
		kind := strings.ToLower(strings.TrimSpace(src.Kind))
		if src.DocumentID != 0 {
			if seenDoc[src.DocumentID] {
				continue
			}
			seenDoc[src.DocumentID] = true
		} else {
			key := strings.ToLower(strings.TrimSpace(src.Title))
			if key != "" {
				if seenTitle[key] {
					continue
				}
				seenTitle[key] = true
			}
		}
		switch kind {
		case "article":
			stats.Articles++
		case "book":
			stats.Books++
		default:
			stats.Other++
		}
	}
	return stats
}

func countWords(text string) int {
	return len(strings.Fields(text))
}

func (s documentStats) line() string {
	parts := make([]string, 0, 4)
	parts = append(parts, plural(s.Articles, "article", "articles"))
	parts = append(parts, plural(s.Books, "book", "books"))
	if s.Other > 0 {
		parts = append(parts, plural(s.Other, "other work", "other works"))
	}
	parts = append(parts, plural(s.Sources, "passage", "passages"))
	parts = append(parts, fmt.Sprintf("about %d minutes to read", s.Reading))
	return strings.Join(parts, " · ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func readingMinutes(words int) int {
	const wordsPerMinute = 220
	if words <= 0 {
		return 1
	}
	minutes := words / wordsPerMinute
	if words%wordsPerMinute != 0 {
		minutes++
	}
	if minutes < 1 {
		minutes = 1
	}
	return minutes
}

func (r Report) buildFrontMatter() frontMatter {
	stats := countSources(r.Sources)
	words := countWords(r.Summary)
	for _, section := range r.Sections {
		for _, block := range section.Blocks {
			words += countWords(block.Text)
		}
	}
	for _, block := range r.Synthesis {
		words += countWords(block.Text)
	}
	stats.Words = words
	stats.Reading = readingMinutes(words)

	out := frontMatter{
		Question: r.Question,
		Method:   methodLabel(r.Method),
		Created:  r.GeneratedAt,
		Abstract: r.Summary,
		Stats:    stats,
	}
	if out.Abstract == "" {
		out.Abstract = r.Preamble()
	}
	for _, section := range r.Sections {
		if section.Level > 1 {
			continue
		}
		out.Sections = append(out.Sections, tocEntry{Title: section.Title, ID: sectionAnchor(section.Title)})
	}
	if len(r.Synthesis) > 0 {
		out.Sections = append(out.Sections, tocEntry{Title: "Synthesis", ID: "synthesis"})
	}
	if len(r.Contradictions) > 0 {
		out.Sections = append(out.Sections, tocEntry{Title: "Where the sources disagree", ID: "contradictions"})
	}
	if len(r.OpenQuestions) > 0 {
		out.Sections = append(out.Sections, tocEntry{Title: "Open questions", ID: "open-questions"})
	}
	if len(r.Glossary) > 0 {
		out.Sections = append(out.Sections, tocEntry{Title: "Glossary", ID: "glossary"})
	}
	if len(r.Sources) > 0 {
		out.Sections = append(out.Sections, tocEntry{Title: "Sources", ID: "sources"})
	}
	return out
}

func sectionAnchor(title string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "section"
	}
	return out
}

func (f frontMatter) html() string {
	var b strings.Builder
	b.WriteString("<header class=\"cover\">\n")
	b.WriteString("<p class=\"kicker\">Research report</p>\n")
	fmt.Fprintf(&b, "<h1 class=\"cover-title\">%s</h1>\n", html.EscapeString(f.Question))
	if f.Method != "" {
		fmt.Fprintf(&b, "<p class=\"cover-method\">Method: %s</p>\n", html.EscapeString(f.Method))
	}
	meta := make([]string, 0, 2)
	if !f.Created.IsZero() {
		meta = append(meta, f.Created.UTC().Format("2 January 2006"))
	}
	meta = append(meta, f.Stats.line())
	fmt.Fprintf(&b, "<p class=\"cover-meta\">%s</p>\n", html.EscapeString(strings.Join(meta, " · ")))
	b.WriteString("</header>\n")

	b.WriteString("<section class=\"abstract\">\n<h2>Abstract</h2>\n")
	if f.Abstract != "" {
		fmt.Fprintf(&b, "<p>%s</p>\n", html.EscapeString(f.Abstract))
	} else {
		b.WriteString("<p>This report answers the question above from the works it cites. The argument follows in the sections listed below, and every claim carries the number of the passage it rests on.</p>\n")
	}
	b.WriteString("</section>\n")

	if len(f.Sections) > 0 {
		b.WriteString("<nav class=\"contents\">\n<h2>Contents</h2>\n<ol>\n")
		for _, entry := range f.Sections {
			fmt.Fprintf(&b, "<li><a href=\"#%s\">%s</a></li>\n", html.EscapeString(entry.ID), html.EscapeString(entry.Title))
		}
		b.WriteString("</ol>\n</nav>\n")
	}
	return b.String()
}
