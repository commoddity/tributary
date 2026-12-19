package corpus

import (
	"context"
	"fmt"
	"strings"

	"github.com/commoddity/tributary/backend/contract"
)

// BackfillSection is one stored section offered to the paragraph backfill.
type BackfillSection struct {
	DocumentID      int64
	Provider        string
	ExternalID      string
	Kind            string
	ContentKind     string
	CanonicalURL    string
	MediaURL        string
	Ordinal         int
	Text            string
	ParagraphStarts []int
	HeadingStarts   []int
}

// BackfillDoc groups sections by document.
type BackfillDoc struct {
	DocumentID   int64
	Provider     string
	ExternalID   string
	Kind         string
	ContentKind  string
	CanonicalURL string
	MediaURL     string
	Sections     []BackfillSection
}

// GroupBackfillDocs groups session-ordered rows into documents.
func GroupBackfillDocs(rows []BackfillSection) []BackfillDoc {
	var out []BackfillDoc
	byID := map[int64]int{}
	for _, r := range rows {
		idx, ok := byID[r.DocumentID]
		if !ok {
			idx = len(out)
			byID[r.DocumentID] = idx
			out = append(out, BackfillDoc{
				DocumentID: r.DocumentID, Provider: r.Provider, ExternalID: r.ExternalID,
				Kind: r.Kind, ContentKind: r.ContentKind,
				CanonicalURL: r.CanonicalURL, MediaURL: r.MediaURL,
			})
		}
		out[idx].Sections = append(out[idx].Sections, r)
	}
	return out
}

// BackfillSectionText returns the stored section text as-is; backfill never
// rewrites section text.
func BackfillSectionText(s BackfillSection) string { return s.Text }

// DocsNeedingParagraphs returns only documents that still have a section with
// NULL paragraph_starts or heading_starts and at least one extractable locator.
func DocsNeedingParagraphs(docs []BackfillDoc) []BackfillDoc {
	var out []BackfillDoc
	for _, d := range docs {
		need := false
		for _, s := range d.Sections {
			if s.ParagraphStarts == nil || s.HeadingStarts == nil {
				need = true
				break
			}
		}
		if need {
			out = append(out, d)
		}
	}
	return out
}

// EligibleDocs returns documents whose kind is article or book and whose
// content_kind is sections.
func EligibleDocs(docs []BackfillDoc) []BackfillDoc {
	var out []BackfillDoc
	for _, d := range docs {
		if d.ContentKind != "sections" {
			continue
		}
		if d.Kind != string(contract.KindArticle) && d.Kind != string(contract.KindBook) {
			continue
		}
		out = append(out, d)
	}
	return out
}

// ParagraphPlan is one section's proposed paragraph and heading offsets, or nil
// when no paragraph structure could be recovered.
type ParagraphPlan struct {
	Ordinal       int
	Starts        []int
	HeadingStarts []int
}

// PlanForDoc computes paragraph offsets for every section of a document from
// its freshly extracted body. It returns an error when extracted section
// structure does not align with the stored sections, or when any stored text
// differs from the extracted normalized text. The comparison is exact over
// normalized text only; stored text is never changed.
func PlanForDoc(doc BackfillDoc, body Body) ([]ParagraphPlan, error) {
	if len(body.Sections) != len(doc.Sections) {
		return nil, fmt.Errorf("section count differs: stored %d, extracted %d", len(doc.Sections), len(body.Sections))
	}
	plans := make([]ParagraphPlan, 0, len(doc.Sections))
	for i, got := range body.Sections {
		want := doc.Sections[i]
		normalized := contract.NormalizedText(got.Text)
		if normalized != want.Text {
			return nil, fmt.Errorf("section %d text differs from stored", want.Ordinal)
		}
		starts, headings, ok := contract.ParagraphStartsWithHeadings(want.Text, got.Paragraphs, got.ParagraphHeadings)
		if !ok {
			starts = contract.ParagraphStartsFromParagraphs(want.Text, got.Paragraphs)
			headings = nil
		}
		if len(starts) > 0 {
			starts = contract.ValidateParagraphStarts(want.Text, starts)
		}
		if len(starts) > 0 {
			headings = contract.FilterHeadingStarts(starts, headings)
			plans = append(plans, ParagraphPlan{Ordinal: want.Ordinal, Starts: starts, HeadingStarts: headings})
		}
	}
	return plans, nil
}

func exportItemKey(provider, externalID string) string {
	return strings.TrimSpace(provider) + "\x00" + strings.TrimSpace(externalID)
}

// BackfillLocators walks an export feed once and maps provider+external_id to
// the item's fetch locator. It reuses walkExport so auth, pagination, and
// retries match every other import path.
func BackfillLocators(ctx context.Context, opts RunOptions) (map[string]Item, error) {
	if strings.TrimSpace(opts.ExportURL) == "" {
		return nil, fmt.Errorf("backfill: no export url given")
	}
	walked, err := walkExport(ctx, opts)
	if err != nil {
		return nil, err
	}
	out := make(map[string]Item, len(walked.Items))
	for _, it := range walked.Items {
		if it.Deleted {
			continue
		}
		out[exportItemKey(it.Provider, it.ExternalID)] = it
	}
	return out, nil
}
