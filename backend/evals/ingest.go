// ingest.go holds the ingest scorecard scorer and survey types used by
// `eval ingest`. It scores an extracted corpus.Body with no model, database
// or network access.
package evals

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/corpus"
)

// IngestScore is the per-body scorecard an operator reads before an import.
type IngestScore struct {
	Sections         int      `json:"sections"`
	DistinctPaths    int      `json:"distinct_paths"`
	BarePaths        int      `json:"bare_paths"`
	BareLabels       int      `json:"bare_labels"`
	ChaptersFound    int      `json:"chapters_found"`
	Apparatus        int      `json:"apparatus_sections"`
	ApparatusShare   float64  `json:"apparatus_share"`
	FrontMatter      []string `json:"front_matter_survivors,omitempty"`
	NamedReachable   bool     `json:"named_chapter_reachable"`
	PagePerFileShare float64  `json:"page_per_file_share"`
	OneDocShare      float64  `json:"one_doc_share"`
	Fragmented       bool     `json:"fragmented"`
	NavInSpine       bool     `json:"nav_in_spine"`
	Chars            int      `json:"chars"`
}

var (
	bareSectionRE = regexp.MustCompile(`(?i)^section\s+\d+$`)
	bareLabelRE   = regexp.MustCompile(`(?i)^(chapter|part|section)(\s+\d+)?$`)
	pageHeadRE    = regexp.MustCompile(`(?i)^\s*page\s+\d+`)
)

// ScoreIngest scores one extracted body for the ingest eval. A body with bare
// Section N paths fails the gate; a body with several named paths passes.
func ScoreIngest(body corpus.Body) IngestScore {
	var s IngestScore
	pathSet := map[string]struct{}{}
	var longest int
	for _, sec := range body.Sections {
		if strings.TrimSpace(sec.Text) == "" {
			continue
		}
		s.Sections++
		n := len([]rune(sec.Text))
		s.Chars += n
		if n > longest {
			longest = n
		}
		key := strings.Join(sec.Path, " > ")
		pathSet[key] = struct{}{}
		last := ""
		if len(sec.Path) > 0 {
			last = strings.TrimSpace(sec.Path[len(sec.Path)-1])
		}
		if bareSectionRE.MatchString(last) {
			s.BarePaths++
		}
		if bareLabelRE.MatchString(last) {
			s.BareLabels++
		}
		if chunk.IsNonProse(sec.Path) {
			s.Apparatus++
			s.FrontMatter = append(s.FrontMatter, last)
		}
		if pageHeadRE.MatchString(sec.Text) {
			s.PagePerFileShare += 1
		}
	}
	if s.Sections == 0 {
		return s
	}
	s.PagePerFileShare /= float64(s.Sections)
	if body.Meta.Shape == corpus.ShapePagePerFile {
		s.PagePerFileShare = 1
	}
	if s.Chars > 0 {
		s.OneDocShare = float64(longest) / float64(s.Chars)
	}
	s.DistinctPaths = len(pathSet)
	s.ChaptersFound = s.DistinctPaths - len(uniqueStrings(pathSet, func(k string) bool {
		return bareSectionRE.MatchString(k)
	}))
	s.ApparatusShare = float64(s.Apparatus) / float64(s.Sections)
	sorted := append([]string(nil), s.FrontMatter...)
	sort.Strings(sorted)
	s.FrontMatter = sorted
	s.Fragmented = s.Sections >= 20 && tinySections(body) >= 20
	s.NavInSpine = navSectionPresent(body)
	s.NamedReachable = s.ChaptersFound > 0 && s.BarePaths == 0
	return s
}

func uniqueStrings(items map[string]struct{}, pred func(string) bool) []string {
	var out []string
	for k := range items {
		if pred(k) {
			out = append(out, k)
		}
	}
	return out
}

func tinySections(body corpus.Body) int {
	n := 0
	for _, s := range body.Sections {
		if len([]rune(strings.TrimSpace(s.Text))) < 600 {
			n++
		}
	}
	return n
}

func navSectionPresent(body corpus.Body) bool {
	for _, s := range body.Sections {
		title := strings.ToLower(strings.TrimSpace(s.Title))
		if title == "contents" || title == "table of contents" || title == "navigation" {
			return true
		}
	}
	return false
}

// ShapeFlags lists the pre-step shape classes a body matches, in a stable order.
func ShapeFlags(score IngestScore) []string {
	var out []string
	if score.OneDocShare >= 0.9 && score.Sections > 0 {
		out = append(out, "one-document")
	}
	if score.PagePerFileShare >= 0.9 && score.Sections > 0 {
		out = append(out, "page-per-file")
	}
	if score.BarePaths > 0 {
		out = append(out, "bare-paths")
	}
	if score.BareLabels > 0 {
		out = append(out, "bare-labels")
	}
	if score.Fragmented {
		out = append(out, "fragmented")
	}
	if score.NavInSpine {
		out = append(out, "nav-in-spine")
	}
	if score.Apparatus > 0 {
		out = append(out, "apparatus")
	}
	if score.OneDocShare >= 0.9 && score.Sections == 1 && score.BarePaths == 1 {
		out = append(out, "one-section-no-signal")
	}
	return out
}

// SurveyGateFails reports whether the survey should exit non-zero for a work.
// A legitimately one-section book does not fail on its placeholder path, and a
// page-per-file book is labelled as that shape rather than expected to name
// chapters; a multi-section named book with bare Section N paths does.
func SurveyGateFails(score IngestScore) bool {
	if score.Sections <= 1 || score.PagePerFileShare >= 0.9 {
		return false
	}
	return score.BarePaths > 0
}

// SurveyWork is one manifest work's scorecard entry.
type SurveyWork struct {
	Title  string      `json:"title,omitempty"`
	Kind   string      `json:"kind,omitempty"`
	Shapes []string    `json:"shapes,omitempty"`
	Gate   bool        `json:"gate_failed,omitempty"`
	Score  IngestScore `json:"score"`
	Error  string      `json:"error,omitempty"`
}

// Scorecard is the persisted survey result, compared run to run.
type Scorecard struct {
	Works []SurveyWork `json:"works"`
}

// WriteScorecard writes the survey result as deterministic JSON.
func WriteScorecard(path string, card Scorecard) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(card, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o600)
}

// ReadScorecard loads a previous scorecard; a missing file is an empty card.
func ReadScorecard(path string) (Scorecard, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Scorecard{}, nil
		}
		return Scorecard{}, err
	}
	var card Scorecard
	if err := json.Unmarshal(raw, &card); err != nil {
		return Scorecard{}, err
	}
	return card, nil
}

// ScoreChange is one work whose scorecard numbers moved between runs.
type ScoreChange struct {
	Title  string      `json:"title"`
	Before IngestScore `json:"before"`
	After  IngestScore `json:"after"`
}

func sameScore(a, b IngestScore) bool {
	ra, _ := json.Marshal(a)
	rb, _ := json.Marshal(b)
	return string(ra) == string(rb)
}

// CompareScorecards lists works whose score changed between two runs.
func CompareScorecards(prev, cur Scorecard) []ScoreChange {
	byTitle := map[string]IngestScore{}
	for _, w := range prev.Works {
		byTitle[w.Title] = w.Score
	}
	var out []ScoreChange
	for _, w := range cur.Works {
		before, ok := byTitle[w.Title]
		if !ok || !sameScore(before, w.Score) {
			out = append(out, ScoreChange{Title: w.Title, Before: before, After: w.Score})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}
