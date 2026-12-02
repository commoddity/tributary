package policy_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/commoddity/tributary/internal/policy"
)

func TestPresent(t *testing.T) {
	if policy.DefaultQuoteWords != 60 {
		t.Errorf("DefaultQuoteWords = %d, want 60", policy.DefaultQuoteWords)
	}

	long := numbered(80)
	link := "https://example.com/a"
	frag := "https://example.com/a#:~:text=alpha,beta"
	w10s, w10e := wordSpan(long, "w10")
	w70s, w70e := wordSpan(long, "w70")
	spaceS, spaceE := firstInterWordSpace(long)
	quotes := func(n int) policy.Settings {
		return policy.Settings{FullText: policy.QuotesOnly, QuoteWords: n}
	}

	tests := []struct {
		name      string
		settings  policy.Settings
		passage   policy.Passage
		wantBody  string
		wantTrunc bool
		wantLink  string
		errHas    string
		errNot    string
	}{
		{
			name:     "quotes only short keeps leading spaces",
			settings: quotes(60),
			passage:  policy.Passage{Text: "  alpha beta", DeepLink: frag},
			wantBody: "  alpha beta", wantLink: frag,
		},
		{
			name:     "quotes only short keeps leading spaces with canonical",
			settings: quotes(60),
			passage:  policy.Passage{Text: "  alpha beta", CanonicalURL: "https://example.com/a", DeepLink: frag},
			wantBody: "  alpha beta", wantLink: frag,
		},
		{
			name:      "quotes only eighty from the start",
			settings:  quotes(60),
			passage:   policy.Passage{Text: long, DeepLink: link},
			wantBody:  wordsFrom(0, 59),
			wantTrunc: true, wantLink: link,
		},
		{
			name:     "quotes only eighty from the start with canonical",
			settings: quotes(60),
			passage:  policy.Passage{Text: long, CanonicalURL: "https://example.com/a", DeepLink: link},
			wantBody: wordsFrom(0, 59), wantTrunc: true, wantLink: link,
		},
		{
			name:     "quotes only span covers w10",
			settings: quotes(60),
			passage: policy.Passage{
				Text: long, DeepLink: link,
				HitStart: ip(w10s), HitEnd: ip(w10e),
			},
			wantBody: wordsFrom(10, 69), wantTrunc: true, wantLink: link,
		},
		{
			name:     "quotes only span covers w70",
			settings: quotes(60),
			passage: policy.Passage{
				Text: long, DeepLink: link,
				HitStart: ip(w70s), HitEnd: ip(w70e),
			},
			wantBody: wordsFrom(20, 79), wantTrunc: true, wantLink: link,
		},
		{
			name:     "quotes only span is the space between w0 and w1",
			settings: quotes(60),
			passage: policy.Passage{
				Text: long, DeepLink: link,
				HitStart: ip(spaceS), HitEnd: ip(spaceE),
			},
			wantBody: wordsFrom(0, 59), wantTrunc: true, wantLink: link,
		},
		{
			name:      "quotes only keeps doubled spaces",
			settings:  quotes(2),
			passage:   policy.Passage{Text: "alpha  beta  gamma", DeepLink: link},
			wantBody:  "alpha  beta",
			wantTrunc: true, wantLink: link,
		},
		{
			name:      "quotes only sao paulo cafe",
			settings:  quotes(2),
			passage:   policy.Passage{Text: "São Paulo café", DeepLink: link},
			wantBody:  "São Paulo",
			wantTrunc: true, wantLink: link,
		},
		{
			name:     "quotes only paulo by code point",
			settings: quotes(1),
			passage: policy.Passage{
				Text: "São Paulo", DeepLink: link,
				HitStart: ip(4), HitEnd: ip(9),
			},
			wantBody: "Paulo", wantTrunc: true, wantLink: link,
		},
		{
			name:     "quotes only sao paulo within cap",
			settings: quotes(2),
			passage:  policy.Passage{Text: "São Paulo", DeepLink: link},
			wantBody: "São Paulo", wantLink: link,
		},
		{
			name:     "quotes only deep link spaces",
			settings: quotes(60),
			passage:  policy.Passage{Text: long, DeepLink: "   "},
			errHas:   "policy: missing deep link", errNot: long,
		},
		{
			name:     "quotes only empty deep link",
			settings: quotes(60),
			passage:  policy.Passage{Text: long},
			errHas:   "policy: missing deep link", errNot: long,
		},
		{
			name:     "no external blank canonical",
			settings: policy.Settings{FullText: policy.NoExternalOriginal, QuoteWords: 60},
			passage:  policy.Passage{Text: long},
			wantBody: long,
		},
		{
			name:     "no external whitespace canonical",
			settings: policy.Settings{FullText: policy.NoExternalOriginal, QuoteWords: 60},
			passage:  policy.Passage{Text: long, CanonicalURL: "  "},
			wantBody: long,
		},
		{
			name:     "no external quotes when canonical is set",
			settings: policy.Settings{FullText: policy.NoExternalOriginal, QuoteWords: 60},
			passage:  policy.Passage{Text: long, CanonicalURL: "https://example.com/a", DeepLink: link},
			wantBody: wordsFrom(0, 59), wantTrunc: true, wantLink: link,
		},
		{
			name:     "all returns the passage",
			settings: policy.Settings{FullText: policy.All, QuoteWords: 60},
			passage:  policy.Passage{Text: long},
			wantBody: long,
		},
		{
			name:     "all returns the passage with canonical",
			settings: policy.Settings{FullText: policy.All, QuoteWords: 60},
			passage:  policy.Passage{Text: long, CanonicalURL: "https://example.com/a"},
			wantBody: long,
		},
		{
			name:     "all rejects a lone hit start",
			settings: policy.Settings{FullText: policy.All, QuoteWords: 60},
			passage:  policy.Passage{Text: long, HitStart: ip(0)},
			errHas:   "policy: invalid hit span",
		},
		{
			name:     "all rejects a lone hit end",
			settings: policy.Settings{FullText: policy.All, QuoteWords: 60},
			passage:  policy.Passage{Text: long, HitEnd: ip(1)},
			errHas:   "policy: invalid hit span",
		},
		{
			name:     "quote words zero with mode ALL",
			settings: policy.Settings{FullText: "ALL", QuoteWords: 0},
			passage:  policy.Passage{Text: "alpha", DeepLink: link},
			errHas:   "policy: invalid quote_words",
			errNot:   "ALL",
		},
		{
			name:     "quote words 201 with mode ALL",
			settings: policy.Settings{FullText: "ALL", QuoteWords: 201},
			passage:  policy.Passage{Text: "alpha", DeepLink: link},
			errHas:   "policy: invalid full_text",
			errNot:   "ALL",
		},
		{
			name:     "span start equals end",
			settings: quotes(60),
			passage:  policy.Passage{Text: long, DeepLink: link, HitStart: ip(8), HitEnd: ip(8)},
			errHas:   "policy: invalid hit span", errNot: "8",
		},
		{
			name:     "span negative start",
			settings: quotes(60),
			passage:  policy.Passage{Text: "abcd", DeepLink: link, HitStart: ip(-1), HitEnd: ip(2)},
			errHas:   "policy: invalid hit span", errNot: "-1",
		},
		{
			name:     "span end past rune count",
			settings: quotes(60),
			passage:  policy.Passage{Text: "ab", DeepLink: link, HitStart: ip(0), HitEnd: ip(40)},
			errHas:   "policy: invalid hit span", errNot: "40",
		},
		{
			name:     "deep link keeps surrounding spaces",
			settings: quotes(60),
			passage:  policy.Passage{Text: "alpha beta", DeepLink: " https://example.com/a "},
			wantBody: "alpha beta", wantLink: " https://example.com/a ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := tt.passage
			if tt.passage.Text == "São Paulo café" && policy.CountWords(tt.passage.Text) != 3 {
				t.Errorf("CountWords = %d, want 3", policy.CountWords(tt.passage.Text))
			}
			got, err := policy.Present(tt.settings, tt.passage)
			if tt.passage.Text != before.Text || tt.passage.CanonicalURL != before.CanonicalURL || tt.passage.DeepLink != before.DeepLink {
				t.Fatalf("passage changed")
			}
			if !sameSpan(tt.passage.HitStart, before.HitStart) || !sameSpan(tt.passage.HitEnd, before.HitEnd) {
				t.Fatalf("hit span changed")
			}
			if tt.errHas != "" {
				if err == nil {
					t.Fatalf("err = nil, want %q", tt.errHas)
				}
				msg := err.Error()
				if !spanErrorOK(tt.name, msg, tt.errHas) {
					t.Fatalf("err = %q, want %q", msg, tt.errHas)
				}
				if tt.errNot != "" && strings.Contains(msg, tt.errNot) {
					t.Fatalf("err = %q, must not contain %q", msg, tt.errNot)
				}
				return
			}
			if err != nil {
				t.Fatalf("Present: %v", err)
			}
			if got.Body() != tt.wantBody {
				t.Fatalf("body = %q, want %q", got.Body(), tt.wantBody)
			}
			if got.Truncated() != tt.wantTrunc {
				t.Fatalf("truncated = %v, want %v", got.Truncated(), tt.wantTrunc)
			}
			if got.DeepLink() != tt.wantLink {
				t.Fatalf("link = %q, want %q", got.DeepLink(), tt.wantLink)
			}
			if !strings.Contains(tt.passage.Text, got.Body()) {
				t.Fatalf("body is not a substring of the passage")
			}
			if tt.wantTrunc && policy.CountWords(got.Body()) != tt.settings.QuoteWords {
				t.Fatalf("CountWords(body) = %d, want %d", policy.CountWords(got.Body()), tt.settings.QuoteWords)
			}
			if tt.wantTrunc && strings.HasPrefix(tt.wantBody, "w0 ") && strings.Contains(got.Body(), "w60") {
				t.Fatalf("body contains w60")
			}
			raw, mErr := json.Marshal(got) //nolint:staticcheck // SA9005: unexported fields must not marshal the passage
			if mErr != nil {
				t.Fatalf("marshal: %v", mErr)
			}
			if got.Body() != "" && strings.Contains(string(raw), got.Body()) {
				t.Fatalf("json = %s, contains body", raw)
			}
			if quotesResult(tt.settings, tt.passage) {
				if strings.Contains(got.Body(), "...") || strings.Contains(got.Body(), "…") {
					t.Fatalf("body contains an ellipsis: %q", got.Body())
				}
			}
		})
	}
}

// spanErrorOK accepts either invalid-mode or invalid-range text when both
// inputs on the ALL rows are rejected.
func spanErrorOK(name, msg, errHas string) bool {
	if strings.Contains(msg, errHas) {
		return true
	}
	if name == "quote words zero with mode ALL" || name == "quote words 201 with mode ALL" {
		return msg == "policy: invalid quote_words" || msg == "policy: invalid full_text"
	}
	return false
}

func quotesResult(s policy.Settings, p policy.Passage) bool {
	switch s.FullText {
	case policy.QuotesOnly:
		return true
	case policy.NoExternalOriginal:
		return strings.TrimSpace(p.CanonicalURL) != ""
	default:
		return false
	}
}

func sameSpan(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func ip(n int) *int { return &n }

func numbered(n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = fmt.Sprintf("w%d", i)
	}
	return strings.Join(parts, " ")
}

func wordsFrom(from, to int) string {
	parts := make([]string, 0, to-from+1)
	for i := from; i <= to; i++ {
		parts = append(parts, fmt.Sprintf("w%d", i))
	}
	return strings.Join(parts, " ")
}

func wordSpan(text, token string) (int, int) {
	runeI := 0
	i := 0
	for i < len(text) {
		for i < len(text) {
			r, size := utf8.DecodeRuneInString(text[i:])
			if !unicode.IsSpace(r) {
				break
			}
			i += size
			runeI++
		}
		if i >= len(text) {
			break
		}
		startRune := runeI
		startByte := i
		for i < len(text) {
			r, size := utf8.DecodeRuneInString(text[i:])
			if unicode.IsSpace(r) {
				break
			}
			i += size
			runeI++
		}
		if text[startByte:i] == token {
			return startRune, runeI
		}
	}
	panic("missing word " + token)
}

func firstInterWordSpace(text string) (int, int) {
	runeI := 0
	seenWord := false
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if unicode.IsSpace(r) && seenWord {
			return runeI, runeI + 1
		}
		if !unicode.IsSpace(r) {
			seenWord = true
		}
		i += size
		runeI++
	}
	panic("no inter-word space")
}
