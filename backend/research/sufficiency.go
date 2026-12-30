package research

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/commoddity/tributary/backend/clarify"
)

const minSufficientQuotes = 2

const (
	reasonThin               = "thin"
	reasonReportedSpeechOnly = "reported_speech_only"
)

var (
	genericReportPhrase = regexp.MustCompile(
		`(?i)\b(reports? that|reported that|according to|summari[sz]es|describes the view of|as quoted by|holds? that)\b`,
	)
	namedGroupQuestion = regexp.MustCompile(
		`(?i)^\s*(what did|what do|what does|how did|how do|how does)\s+(the\s+[a-z][a-z' -]{1,40}?)\s+` +
			`(hold|held|believe|believed|argue|argued|maintain|maintained|see|saw|understand|understood|define|defined|conceive|conceived|think|thought|claim|claimed|teach|taught|say|said)\b`,
	)
)

func parseReadAnswer(raw string) (items []evidenceItem, sufficient *bool, reason string, err error) {
	if object, ok := extractReadObject(raw); ok {
		var body struct {
			Kept       []evidenceItem `json:"kept"`
			Sufficient *bool          `json:"sufficient"`
			Reason     string         `json:"reason"`
		}
		if uerr := json.Unmarshal([]byte(object), &body); uerr != nil {
			return nil, nil, "", uerr
		}
		return filterEvidenceItems(body.Kept), body.Sufficient, strings.TrimSpace(body.Reason), nil
	}
	start := strings.Index(raw, "[")
	end := strings.LastIndex(raw, "]")
	if start < 0 || end <= start {
		return nil, nil, "", errors.New("research: no evidence array")
	}
	var found []evidenceItem
	if uerr := json.Unmarshal([]byte(raw[start:end+1]), &found); uerr != nil {
		return nil, nil, "", uerr
	}
	return filterEvidenceItems(found), nil, "", nil
}

func extractReadObject(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
		return "", false
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &probe); err != nil {
		return "", false
	}
	if _, ok := probe["kept"]; ok {
		return trimmed, true
	}
	if _, ok := probe["sufficient"]; ok {
		return trimmed, true
	}
	return "", false
}

func filterEvidenceItems(items []evidenceItem) []evidenceItem {
	out := items[:0]
	for _, item := range items {
		if item.ChunkID > 0 && strings.TrimSpace(item.Quote) != "" {
			out = append(out, item)
		}
	}
	return out
}

func sufficiencyFor(sub SubQuestion, items []evidenceItem, kept int, modelSufficient *bool, authors []string) (bool, string) {
	if kept == 0 || len(items) == 0 {
		return false, reasonThin
	}
	if len(items) < minSufficientQuotes {
		return false, reasonThin
	}
	if subQuestionAsksWhatGroupHeld(sub.Text) && allReportedSpeech(items, authors) {
		return false, reasonReportedSpeechOnly
	}
	if modelSufficient != nil {
		if !*modelSufficient {
			return false, "model_insufficient"
		}
		return true, ""
	}
	return kept >= minSufficientQuotes, ""
}

func subQuestionAsksWhatGroupHeld(text string) bool {
	return namedGroupQuestion.MatchString(strings.TrimSpace(text))
}

func allReportedSpeech(items []evidenceItem, authors []string) bool {
	if len(items) == 0 {
		return false
	}
	for _, item := range items {
		if !quoteIsReportedSpeech(item.Quote, authors) {
			return false
		}
	}
	return true
}

func quoteIsReportedSpeech(quote string, authors []string) bool {
	trimmed := strings.TrimSpace(quote)
	if trimmed == "" {
		return false
	}
	if clarify.ReportedContradictionClaim(trimmed, authors) {
		return true
	}
	return genericReportPhrase.MatchString(trimmed)
}
