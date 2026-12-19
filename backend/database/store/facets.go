package store

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// TopicFacet is one topic and how many documents carry it.
type TopicFacet struct {
	Slug, Name, Category string
	Count                int64
}

// SourceFacet is one source external id and its document count.
type SourceFacet struct {
	ID, Name string
	Count    int64
}

// KindFacet is one document kind and its document count.
type KindFacet struct {
	Kind  string
	Count int64
}

// MonthFacet is one UTC publication month and its document count.
type MonthFacet struct {
	Month string
	Count int64
}

// AuthorFacet is one person behind the corpus and how many works carry their name.
type AuthorFacet struct {
	Name  string
	Count int64
}

// FoundationalFacet is one of the library's oldest works.
type FoundationalFacet struct {
	Title   string
	Authors []string
	Year    int
}

// WorkFacet is one work a comparison may name, of any kind rather than books alone.
type WorkFacet struct {
	ID       int64
	Title    string
	Authors  []string
	Topics   []string
	Summary  string
	Sections []string
	Year     int
	Kind     string
}

// CountDocuments returns the number of stored documents.
func (s *Store) CountDocuments(ctx context.Context) (int64, error) {
	n, err := db.New(s.pool).CountDocuments(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: count documents: %w", err)
	}
	return n, nil
}

// CountDocumentsByProvider counts the documents stored under one provider.
func (s *Store) CountDocumentsByProvider(ctx context.Context, provider string) (int64, error) {
	n, err := db.New(s.pool).CountDocumentsByProvider(ctx, provider)
	if err != nil {
		return 0, fmt.Errorf("store: count documents by provider: %w", err)
	}
	return n, nil
}

// CountJournalismDocuments counts the documents marked as journalism.
func (s *Store) CountJournalismDocuments(ctx context.Context) (int64, error) {
	n, err := db.New(s.pool).CountJournalismDocuments(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: count journalism documents: %w", err)
	}
	return n, nil
}

// FacetTopics returns topics ordered by slug.
func (s *Store) FacetTopics(ctx context.Context) ([]TopicFacet, error) {
	rows, err := db.New(s.pool).FacetTopics(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet topics: %w", err)
	}
	out := make([]TopicFacet, len(rows))
	for i, row := range rows {
		out[i] = TopicFacet{Slug: row.Slug, Name: row.Name, Category: row.Category, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetSources returns sources ordered by external id.
func (s *Store) FacetSources(ctx context.Context) ([]SourceFacet, error) {
	rows, err := db.New(s.pool).FacetSources(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet sources: %w", err)
	}
	out := make([]SourceFacet, len(rows))
	for i, row := range rows {
		out[i] = SourceFacet{ID: row.ExternalID, Name: row.Name, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetKinds returns kinds ordered by kind.
func (s *Store) FacetKinds(ctx context.Context) ([]KindFacet, error) {
	rows, err := db.New(s.pool).FacetKinds(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet kinds: %w", err)
	}
	out := make([]KindFacet, len(rows))
	for i, row := range rows {
		out[i] = KindFacet{Kind: row.Kind, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetMonths returns publication months ordered by month.
func (s *Store) FacetMonths(ctx context.Context) ([]MonthFacet, error) {
	rows, err := db.New(s.pool).FacetMonths(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet months: %w", err)
	}
	out := make([]MonthFacet, len(rows))
	for i, row := range rows {
		out[i] = MonthFacet{Month: row.Month, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetAuthors returns the people behind the corpus, most prolific first.
func (s *Store) FacetAuthors(ctx context.Context) ([]AuthorFacet, error) {
	rows, err := db.New(s.pool).FacetAuthors(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet authors: %w", err)
	}
	out := make([]AuthorFacet, len(rows))
	for i, row := range rows {
		out[i] = AuthorFacet{Name: row.Name, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetFoundational returns the library's oldest books, oldest first.
func (s *Store) FacetFoundational(ctx context.Context) ([]FoundationalFacet, error) {
	rows, err := db.New(s.pool).FacetFoundational(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet foundational: %w", err)
	}
	out := make([]FoundationalFacet, len(rows))
	for i, row := range rows {
		out[i] = FoundationalFacet{Title: row.Title, Authors: row.Authors, Year: int(row.Year)}
	}
	return out, nil
}

// FacetWorks returns up to max works, sampled evenly across every kind the corpus holds.
//
// Evenly across kinds, not proportionally: books are three per cent of this library, so a
// proportional sample picks none of them, and a book beside a book is the comparison a
// reader understands fastest. A flat alphabetical head is worse still — 87 titles begin
// with "A ", so the first hundred and twenty were that letter's articles.
func (s *Store) FacetWorks(ctx context.Context, max int) ([]WorkFacet, error) {
	rows, err := db.New(s.pool).FacetWorkCatalogue(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet work catalogue: %w", err)
	}
	all := make([]WorkFacet, len(rows))
	for i, row := range rows {
		all[i] = WorkFacet{
			ID: row.ID, Title: row.Title, Authors: row.Authors,
			Topics: splitList(row.Topics, ","), Summary: row.Summary,
			Sections: splitList(row.Sections, "|"),
			Year:     int(row.Year), Kind: row.Kind,
		}
	}
	return sampleAcrossKinds(all, max), nil
}

func splitList(raw, sep string) []string {
	parts := strings.Split(raw, sep)
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func sampleAcrossKinds(all []WorkFacet, max int) []WorkFacet {
	if max <= 0 || len(all) == 0 {
		return nil
	}
	byKind := make(map[string][]WorkFacet, 4)
	kinds := make([]string, 0, 4)
	for _, work := range all {
		if _, seen := byKind[work.Kind]; !seen {
			kinds = append(kinds, work.Kind)
		}
		byKind[work.Kind] = append(byKind[work.Kind], work)
	}
	slices.Sort(kinds)
	share := max / len(kinds)
	if share < 1 {
		share = 1
	}
	out := make([]WorkFacet, 0, max)
	for _, kind := range kinds {
		works := byKind[kind]
		if len(works) <= share {
			out = append(out, works...)
			continue
		}
		out = append(out, sampleKind(works, share)...)
	}
	out = fillFromAll(out, all, max)
	if len(out) > max {
		out = out[:max]
	}
	slices.SortFunc(out, func(a, b WorkFacet) int {
		if c := strings.Compare(a.Title, b.Title); c != 0 {
			return c
		}
		return int(a.ID - b.ID)
	})
	return out
}

func sampleKind(works []WorkFacet, share int) []WorkFacet {
	if share <= 0 || len(works) == 0 {
		return nil
	}
	if share >= len(works) {
		return slices.Clone(works)
	}
	freq := make(map[string]int, 16)
	for _, work := range works {
		for _, topic := range work.Topics {
			freq[topic]++
		}
	}
	if len(freq) == 0 {
		return spreadEvenly(works, share)
	}
	buckets := make(map[string][]WorkFacet, len(freq))
	for _, work := range works {
		primary := ""
		if len(work.Topics) > 0 {
			primary = work.Topics[0]
			for _, topic := range work.Topics[1:] {
				if freq[topic] < freq[primary] || (freq[topic] == freq[primary] && topic < primary) {
					primary = topic
				}
			}
		}
		buckets[primary] = append(buckets[primary], work)
	}
	for key := range buckets {
		bucket := buckets[key]
		slices.SortFunc(bucket, func(a, b WorkFacet) int {
			return strings.Compare(spreadKey(a), spreadKey(b))
		})
	}
	keys := make([]string, 0, len(buckets))
	for key := range buckets {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if fa, fb := len(buckets[a]), len(buckets[b]); fa != fb {
			return fa - fb
		}
		return strings.Compare(a, b)
	})
	alloc := allocateSlots(buckets, keys, share)
	picked := make([]WorkFacet, 0, share)
	for _, key := range keys {
		bucket := buckets[key]
		n := alloc[key]
		if n <= 0 || len(bucket) == 0 {
			continue
		}
		picked = append(picked, spreadEvenly(bucket, n)...)
	}
	if len(picked) < share {
		picked = fillFromAll(picked, works, share)
	}
	if len(picked) > share {
		picked = picked[:share]
	}
	return picked
}

func allocateSlots(buckets map[string][]WorkFacet, keys []string, total int) map[string]int {
	alloc := make(map[string]int, len(keys))
	if len(keys) == 0 || total <= 0 {
		return alloc
	}
	slots := total
	if slots > len(keys) {
		for _, key := range keys {
			alloc[key] = 1
			slots--
		}
	}
	for slots > 0 {
		best := ""
		bestWeight := -1.0
		for _, key := range keys {
			if alloc[key] >= len(buckets[key]) {
				continue
			}
			weight := math.Sqrt(float64(len(buckets[key]))) / float64(alloc[key]+1)
			if weight > bestWeight {
				best, bestWeight = key, weight
			}
		}
		if best == "" {
			break
		}
		alloc[best]++
		slots--
	}
	return alloc
}

func spreadEvenly(works []WorkFacet, n int) []WorkFacet {
	if n <= 0 || len(works) == 0 {
		return nil
	}
	if n >= len(works) {
		return slices.Clone(works)
	}
	out := make([]WorkFacet, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, works[i*len(works)/n])
	}
	return out
}

func spreadKey(work WorkFacet) string {
	sum := fnv.New64a()
	_, _ = sum.Write([]byte(work.Title))
	_, _ = sum.Write([]byte{0})
	_, _ = sum.Write([]byte(strconv.FormatInt(work.ID, 10)))
	return strconv.FormatUint(sum.Sum64(), 16)
}

func fillFromAll(chosen, all []WorkFacet, max int) []WorkFacet {
	if len(chosen) >= max {
		return chosen
	}
	taken := make(map[string]bool, len(chosen))
	for _, work := range chosen {
		taken[work.Kind+"\x00"+work.Title] = true
	}
	for _, work := range all {
		if len(chosen) >= max {
			break
		}
		key := work.Kind + "\x00" + work.Title
		if !taken[key] {
			taken[key] = true
			chosen = append(chosen, work)
		}
	}
	return chosen
}

// CountChunks returns every stored chunk.
func (s *Store) CountChunks(ctx context.Context) (int64, error) {
	n, err := db.New(s.pool).CountChunks(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: count chunks: %w", err)
	}
	return n, nil
}

// CountEmbeddedChunks returns chunks that have a vector in the active embedding set.
func (s *Store) CountEmbeddedChunks(ctx context.Context) (int64, error) {
	n, err := db.New(s.pool).CountEmbeddedChunks(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: count embedded chunks: %w", err)
	}
	return n, nil
}

// CountPendingEmbeddingDocuments returns documents still marked pending_embedding.
func (s *Store) CountPendingEmbeddingDocuments(ctx context.Context) (int64, error) {
	n, err := db.New(s.pool).CountPendingEmbeddingDocuments(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: count pending embedding documents: %w", err)
	}
	return n, nil
}

// DatabaseSizeBytes returns the current database's allocated size in bytes.
func (s *Store) DatabaseSizeBytes(ctx context.Context) (int64, error) {
	n, err := db.New(s.pool).DatabaseSizeBytes(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: database size: %w", err)
	}
	return n, nil
}
