package clarify

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

// Context is what one clarification may read: the report's cited passages first, then
// passages a search finds in the same documents.
//
// The cited passages lead because the question is about the report, and the reader is
// most likely asking about something the report already quoted. The search extends it
// inside the same works, which is what makes a clarification able to read further
// without becoming a research turn.
type Context struct {
	Passages []Passage
	Warnings []string
}

// InitialRetrieve searches the question, expands, and assembles passages.
//
// Expansion is budgeted. Hits are handled in rank order and each one's whole
// parent section is taken when it fits the remaining allowance, so the number of
// passages follows from their length rather than from a fixed count. The
// per-passage cap applies only to a section too large for the entire budget.
func InitialRetrieve(ctx context.Context, r search.Retriever, question string, filters search.SearchRequest, keep int, budget reading.Budget, log *slog.Logger) ([]Passage, error) {
	var order []search.Hit
	if q := strings.TrimSpace(question); q != "" {
		req := filters
		req.Query = q
		if keep > 0 {
			req.Limit = keep
		}
		resp, err := r.Search(ctx, req)
		if err != nil {
			return nil, err
		}
		order = resp.Hits
	}
	// One hit per primary chunk, best score first, so a fused list that named the same
	// passage twice is read once.
	best := map[int64]search.Hit{}
	for _, h := range order {
		id := primaryChunk(h)
		if id == 0 {
			continue
		}
		if cur, ok := best[id]; !ok || h.Score > cur.Score {
			best[id] = h
		}
	}
	unique := make([]search.Hit, 0, len(best))
	for _, h := range best {
		unique = append(unique, h)
	}
	sort.Slice(unique, func(i, j int) bool {
		if unique[i].Score != unique[j].Score {
			return unique[i].Score > unique[j].Score
		}
		return primaryChunk(unique[i]) < primaryChunk(unique[j])
	})
	if keep > 0 && len(unique) > keep {
		unique = unique[:keep]
	}
	return AssembleBudgeted(ctx, r, unique, budget, log), nil
}

// Gather builds the reading set for one clarification.
//
// documents must be the report's cited document ids, and nothing else: searching the
// wider corpus is research further's job. The confinement is applied even when there is
// exactly one document, which is the opposite of the harvest's scope rule and is the
// point of a clarification: a report about one book may be clarified against that book.
//
// cited are the report's own sources. They carry the provenance a citation needs, which a
// search hit for the same chunk would otherwise be the only source of.
func Gather(ctx context.Context, r search.Retriever, question string, cited []report.Source, documents []int64, keep int, budget reading.Budget, log *slog.Logger) (Context, error) {
	var out Context
	if r == nil {
		return out, fmt.Errorf("clarify: retriever not configured")
	}
	if len(documents) == 0 {
		return out, nil
	}
	var hits []search.Hit
	if q := strings.TrimSpace(question); q != "" {
		req := search.SearchRequest{
			Query: q, Limit: keep, ProseOnly: true, DocumentIDs: documents,
			// The report's works are the reader's chosen set, so the per-document cap
			// that protects a broad query from one article's near-duplicates does not
			// apply here.
			MaxPerDocument: search.MaxPerDocumentUnlimited,
		}
		resp, err := r.Search(ctx, req)
		if err != nil {
			return out, err
		}
		hits = resp.Hits
		out.Warnings = append(out.Warnings, resp.Warnings...)
	}
	// Cited passages lead, in the report's own order, so a search result never
	// displaces the evidence the reader asked about.
	order := make([]search.Hit, 0, len(cited)+len(hits))
	for _, src := range cited {
		if src.ChunkID == 0 {
			continue
		}
		order = append(order, hitOf(src))
	}
	order = append(order, hits...)
	out.Passages = AssembleBudgeted(ctx, r, order, budget, log)
	return out, nil
}

// hitOf turns a report source into the hit shape assembly reads provenance from.
func hitOf(src report.Source) search.Hit {
	h := search.Hit{
		ChunkIDs: []int64{src.ChunkID}, DocumentID: src.DocumentID, Title: src.Title,
		Kind: contract.Kind(src.Kind), SourceName: src.SourceName, Authors: src.Authors,
		DeepLink: src.DeepLink, SourceLink: src.SourceLink, Locator: src.Locator,
	}
	if src.PublishedAt != nil {
		h.PublishedAt = *src.PublishedAt
	}
	return h
}

// AssembleBudgeted expands hits in order, keeps one passage per section, and honours a
// reading budget.
//
// Duplicates are dropped first, so a section supplied once is paid for once: two hits
// inside one section would otherwise expand to identical text, be cited as two sources,
// and be read twice.
func AssembleBudgeted(ctx context.Context, r search.Retriever, order []search.Hit, budget reading.Budget, log *slog.Logger) []Passage {
	// Without a budget every hit is expanded through the capped path, which is the old
	// behaviour and what a test without a budget expects.
	var used reading.Used
	used.Budget = budget
	seenSection := make(map[string]struct{}, len(order))
	seenChunk := make(map[int64]struct{}, len(order))
	expanded := make([]ExpandedHit, 0, len(order))
	for _, hit := range order {
		id := primaryChunk(hit)
		if id == 0 {
			continue
		}
		if _, dup := seenChunk[id]; dup {
			continue
		}
		seenChunk[id] = struct{}{}
		if budget.Tokens <= 0 {
			u, err := r.Expand(ctx, id)
			if err != nil {
				return nil
			}
			expanded = append(expanded, ExpandedHit{Hit: hit, Unit: u})
			continue
		}
		u, tokens, err := r.ExpandWhole(ctx, id)
		if err != nil {
			continue
		}
		// A section larger than the entire allowance can never be included whole,
		// whatever else is dropped. Only then is a window used, and it is marked
		// truncated so the reader knows the section was clipped.
		windowed := false
		if allowance := budget.Allowance(); allowance > 0 && tokens > allowance {
			capped, cerr := r.Expand(ctx, id)
			if cerr != nil {
				continue
			}
			capped.Truncated = true
			if tokens, cerr = reading.CountTokens(capped.Text); cerr != nil {
				continue
			}
			u = capped
			windowed = true
		}
		// A window is specific to its chunk, so only a whole section is deduplicated:
		// two windows of one section show different text.
		if !windowed {
			if key, ok := sectionKey(u); ok {
				if _, dup := seenSection[key]; dup {
					continue
				}
				seenSection[key] = struct{}{}
			}
		}
		if !used.Take(tokens) {
			continue
		}
		expanded = append(expanded, ExpandedHit{Hit: hit, Unit: u})
	}
	if log != nil {
		log.Info("context_budget",
			slog.Int("budget_tokens", budget.Tokens),
			slog.Int("used_tokens", used.Tokens),
			slog.Int("passages", used.Count),
			slog.Int("omitted", used.Omitted()),
			slog.Int("candidates", len(order)))
	}
	return Assemble(expanded)
}

// sectionKey identifies the section a unit covers, so two hits in one section
// become one passage. Ok is false when the unit carries no section path, because
// then there is no way to tell whether two hits belong to one section and
// collapsing them would drop a distinct source.
func sectionKey(u reading.Unit) (string, bool) {
	if len(u.Locator.SectionPath) == 0 {
		return "", false
	}
	return fmt.Sprintf("%d:%s", u.Locator.DocumentID,
		strings.Join(u.Locator.SectionPath, "\x00")), true
}
