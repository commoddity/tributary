// Per-claim judging.
//
// The rubric judge scores eight dimensions at once over a whole answer. That makes it
// cheap and it cannot catch the failure we measured: an answer reproducing a document
// from the model's memory of published text. Such a claim cites nothing checkable and
// sounds exactly like a sourced one, so a judge asked "is this faithful?" has nothing to
// test and tends to agree with the prose.
//
// This file inverts the question. One claim at a time, the judge must either name the
// passage and quote the sentence that supports the claim, or say plainly that no
// passage does. **Code then checks the quote exists.** A judgement whose quote is not in
// the passage it names is a failed judgement, not a verdict — that is the whole point,
// because it makes the judge's answer falsifiable instead of persuasive.
package evals

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/commoddity/tributary/backend/chat"
	"github.com/commoddity/tributary/backend/model"
)

// ClaimVerdict is what happened to one claim.
type ClaimVerdict string

const (
	// ClaimSupported means the judge named a passage and quoted a sentence from it, and
	// that sentence is present in the passage.
	ClaimSupported ClaimVerdict = "supported"
	// ClaimInference means the claim is the answer's own step — it reads passages
	// together or concludes something they support without stating. That is permitted
	// when the answer marks it as its own reasoning, so it is neither a pass nor a
	// finding, and it is counted separately.
	ClaimInference ClaimVerdict = "inference"
	// ClaimUnsupported means the judge said no supplied passage states this claim and it
	// is not presented as the answer's reasoning. This is the finding: the answer asserted
	// something its evidence does not contain.
	ClaimUnsupported ClaimVerdict = "unsupported"
	// ClaimUnverifiable means the judge claimed support but its quote could not be found
	// in the passage it named. The judgement is not trusted, and the claim is reported
	// separately from an unsupported one because the cause is different: either the
	// judge invented a quote or it paraphrased instead of quoting.
	ClaimUnverifiable ClaimVerdict = "unverifiable"
)

// ClaimResult is one claim and what the judge made of it.
type ClaimResult struct {
	Claim   string       `json:"claim"`
	Verdict ClaimVerdict `json:"verdict"`
	// PassageN is the passage the judge named, when it named one.
	PassageN int `json:"passage,omitempty"`
	// Quote is the sentence the judge said supports the claim. Checked in code.
	Quote string `json:"quote,omitempty"`
	// Note explains an unsupported or unverifiable verdict.
	Note string `json:"note,omitempty"`
}

// ClaimReport aggregates a per-claim pass over one answer.
type ClaimReport struct {
	Claims []ClaimResult `json:"claims"`
	// Supported, Unsupported and Unverifiable are counts.
	Supported    int `json:"supported"`
	Inference    int `json:"inference"`
	Unsupported  int `json:"unsupported"`
	Unverifiable int `json:"unverifiable"`
	// Judged is how many claims were put to the judge after capping.
	Judged int `json:"judged"`
	// Skipped is how many were dropped by the per-answer cap.
	Skipped int `json:"skipped,omitempty"`
}

// Clean reports whether the answer had no unsupported claim and no broken judgement.
//
// A labelled inference is allowed: drawing a conclusion from evidence and saying so is
// the analysis the product is for. An unverifiable judgement is not allowed, because the
// answer may or may not be supported and treating a broken judgement as a pass would hide
// exactly the case this exists to find.
func (c *ClaimReport) Clean() bool {
	if c == nil || c.Judged == 0 {
		return false
	}
	return c.Unsupported == 0 && c.Unverifiable == 0
}

// maxClaimsPerAnswer bounds the judge calls one answer can cost. An answer with forty
// sentences would otherwise cost forty calls, and the claims worth checking are the
// ones carrying a specificity.
const maxClaimsPerAnswer = 12

// abbreviations end in a full stop that is not a sentence end.
var abbreviations = map[string]bool{
	"e.g": true, "i.e": true, "cf": true, "vs": true, "etc": true,
	"mr": true, "mrs": true, "ms": true, "dr": true, "prof": true,
	"st": true, "no": true, "vol": true, "ch": true, "pp": true,
	"u.s": true, "u.k": true, "u.n": true, "u.ss.r": true,
}

// splitSentences cuts prose into sentences.
//
// A cut happens at terminal punctuation only when the next non-space character begins a
// sentence and the punctuation is not part of something else. Three cases are excluded
// because each produced a false finding in a measured run or would:
//
//   - a digit before the stop, so "99.1%" and "1.5 million" stay whole;
//   - a known abbreviation before it, so "e.g." and "U.S." stay inside their sentence;
//   - a single capital letter before it, so an initial such as "J. Smith" does not split.
//
// Text with no terminal punctuation is one sentence, not zero: an answer that ends without
// a full stop still makes a claim.
func splitSentences(text string) []string {
	var out []string
	runes := []rune(text)
	start := 0
	for i := 0; i < len(runes); i++ {
		if runes[i] != '.' && runes[i] != '!' && runes[i] != '?' {
			continue
		}
		// Consume a run of terminal punctuation, so "?!" is one break.
		end := i + 1
		for end < len(runes) && (runes[end] == '.' || runes[end] == '!' || runes[end] == '?') {
			end++
		}
		// Find the next non-space character.
		next := end
		for next < len(runes) && (runes[next] == ' ' || runes[next] == '\n' || runes[next] == '\t') {
			next++
		}
		atEnd := next >= len(runes)
		if !atEnd && !unicode.IsUpper(runes[next]) {
			// Not a sentence boundary: keep scanning from just past the punctuation.
			i = end - 1
			continue
		}
		if !atEnd && !isSentenceBoundary(runes, i) {
			i = end - 1
			continue
		}
		out = append(out, string(runes[start:end]))
		start = next
		i = next - 1
	}
	if start < len(runes) {
		if tail := strings.TrimSpace(string(runes[start:])); tail != "" {
			out = append(out, tail)
		}
	}
	return out
}

// isSentenceBoundary reports whether the stop at index i really ends a sentence.
func isSentenceBoundary(runes []rune, i int) bool {
	if i == 0 {
		return false
	}
	prev := runes[i-1]
	if unicode.IsDigit(prev) {
		// A decimal or a thousands separator: "99.1", "1.5".
		return false
	}
	// Walk back over a word to test it against the abbreviation list.
	j := i - 1
	for j >= 0 && (unicode.IsLetter(runes[j]) || runes[j] == '.') {
		j--
	}
	word := strings.ToLower(strings.TrimSuffix(string(runes[j+1:i]), "."))
	if abbreviations[word] {
		return false
	}
	// A single capital letter is an initial: "J. Smith".
	if len([]rune(word)) == 1 && unicode.IsUpper(runes[i-1]) {
		return false
	}
	return true
}

// ExtractClaims returns the sentences of an answer worth judging, most specific first.
//
// Headings, list markers and very short fragments are dropped: they assert nothing a
// passage could support. The rest are ranked so that the cap keeps the claims most
// likely to be a finding — those with a figure, a proper noun, or a citation marker.
func ExtractClaims(answer string, limit int) []string {
	if limit <= 0 {
		limit = maxClaimsPerAnswer
	}
	var claims []string
	for _, raw := range splitSentences(answer) {
		s := strings.TrimSpace(raw)
		// A heading or a bullet is not a claim.
		if strings.HasPrefix(s, "#") || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "*") {
			continue
		}
		if len(strings.Fields(s)) < 6 {
			continue
		}
		claims = append(claims, s)
	}
	sort.SliceStable(claims, func(i, j int) bool {
		return claimScore(claims[i]) > claimScore(claims[j])
	})
	if len(claims) > limit {
		claims = claims[:limit]
	}
	return claims
}

// claimScore ranks how much a sentence is worth checking. A figure or a citation marker
// is a closed assertion; a plain sentence of reasoning is the answer's own argument and
// less likely to be a finding.
func claimScore(s string) int {
	score := 0
	if claimFigurePattern.MatchString(s) {
		score += 3
	}
	if strings.Contains(s, "[") {
		score += 2
	}
	if len(properNounPrefixes(s)) > 0 {
		score += 1
	}
	return score
}

// properNounPrefixes is a cheap specificity hint: a run of two or more capitalised words.
var properNounRun = regexp.MustCompile(`\b[A-Z][a-z]+(?:\s+[A-Z][a-z]+)+\b`)

func properNounPrefixes(s string) []string {
	return properNounRun.FindAllString(s, -1)
}

// judgeClaims puts each claim to the judge and verifies its evidence.
//
// claims is capped by the caller. The return is a report, never an error for a single
// bad judgement: one unverifiable claim should not fail an otherwise measured answer.
func (r *Runner) judgeClaims(ctx context.Context, q Question, claims []string, passages []Passage) (*ClaimReport, error) {
	tmpl, err := r.opts.Prompts.Text("eval_claim.prompt")
	if err != nil {
		return nil, err
	}
	role := r.opts.JudgeRole
	if role == "" {
		role = model.RoleUtility
	}
	report := &ClaimReport{Claims: make([]ClaimResult, 0, len(claims))}
	byN := make(map[int]Passage, len(passages))
	for _, p := range passages {
		byN[p.Number] = p
	}
	for _, claim := range claims {
		body := strings.ReplaceAll(tmpl, "{{question}}", q.Question)
		body = strings.ReplaceAll(body, "{{claim}}", claim)
		body = strings.ReplaceAll(body, "{{passages}}", FormatPassages(passages))

		resp, gerr := r.opts.Chain.Generate(ctx, model.GenerateRequest{
			Role:       role,
			Messages:   []model.Message{{Role: "user", Content: body}},
			Extra:      map[string]any{"prompt_version": judgeVersion(r.opts.Prompts, "eval_claim.prompt")},
			AllowShort: true,
		})
		if gerr != nil {
			return report, fmt.Errorf("evals: claim judge call: %w", gerr)
		}
		res := parseClaimReply(claim, resp.Text, byN)
		report.Claims = append(report.Claims, res)
		switch res.Verdict {
		case ClaimSupported:
			report.Supported++
		case ClaimInference:
			report.Inference++
		case ClaimUnsupported:
			report.Unsupported++
		case ClaimUnverifiable:
			report.Unverifiable++
		}
	}
	report.Judged = len(report.Claims)
	return report, nil
}

// parseClaimReply decodes one claim judgement and checks its evidence.
//
// The check is the point. A reply saying "supported" is only accepted when it names a
// passage that was supplied and quotes a sentence that passage contains. Anything else
// becomes unverifiable, which is a finding about the judge rather than about the answer,
// and the two are reported separately.
func parseClaimReply(claim, raw string, byN map[int]Passage) ClaimResult {
	out := ClaimResult{Claim: claim}
	var reply struct {
		Verdict string `json:"verdict"`
		Passage int    `json:"passage"`
		Quote   string `json:"quote"`
		Note    string `json:"note"`
	}
	trimmed := stripFence(strings.TrimSpace(raw))
	if err := json.Unmarshal([]byte(trimmed), &reply); err != nil {
		out.Verdict = ClaimUnverifiable
		out.Note = "judge reply was not valid json"
		return out
	}
	out.PassageN = reply.Passage
	out.Quote = strings.TrimSpace(reply.Quote)
	out.Note = strings.TrimSpace(reply.Note)

	// An unrecognised verdict is a broken judgement, not a pass and not a finding.
	switch ClaimVerdict(strings.TrimSpace(reply.Verdict)) {
	case ClaimInference:
		out.Verdict = ClaimInference
		if out.Note == "" {
			out.Note = "judge reported the answer's own inference"
		}
		return out
	case ClaimUnsupported:
		out.Verdict = ClaimUnsupported
		return out
	case ClaimSupported:
		// verified below
	default:
		out.Verdict = ClaimUnverifiable
		out.Note = fmt.Sprintf("judge returned unknown verdict %q", reply.Verdict)
		return out
	}
	p, ok := byN[reply.Passage]
	if !ok {
		out.Verdict = ClaimUnverifiable
		out.Note = fmt.Sprintf("judge named passage %d, which was not supplied", reply.Passage)
		return out
	}
	if out.Quote == "" {
		out.Verdict = ClaimUnverifiable
		out.Note = "judge claimed support without quoting a sentence"
		return out
	}
	if !strings.Contains(claimSquash(p.Text), claimSquash(out.Quote)) {
		out.Verdict = ClaimUnverifiable
		out.Note = "the quoted sentence is not in the passage the judge named"
		return out
	}
	out.Verdict = ClaimSupported
	return out
}

// claimFigurePattern matches a closed assertion: a year, a decimal, a grouped count or a
// percentage. A bare small integer is prose ("two mechanisms") and is not scored.
var claimFigurePattern = regexp.MustCompile(`\b(\d{4}|\d[\d,]*\.\d+|\d{1,3}(?:,\d{3})+|\d+(?:\.\d+)?%)\b`)

// claimSquash normalises text for a containment test: case, punctuation and every run of
// whitespace, because a passage wraps across lines and a quotation does not.
//
// chat.NormalizeQuote handles the punctuation and case; the field join handles the
// wrapping, which is the part that produced false findings when it was missing.
func claimSquash(s string) string {
	return strings.Join(strings.Fields(chat.NormalizeQuote(s)), " ")
}
