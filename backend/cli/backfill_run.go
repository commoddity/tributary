package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/corpus"
	"github.com/commoddity/tributary/backend/database/store"
)

func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

// BackfillReport is the JSON artifact written by a dry run or apply. Counts and
// checksums prove that non-paragraph data was untouched.
type BackfillReport struct {
	Mode              string              `json:"mode"`
	Applied           bool                `json:"applied"`
	CreatedAt         string              `json:"created_at"`
	DocumentsEligible int                 `json:"documents_eligible"`
	DocumentsScanned  int                 `json:"documents_scanned"`
	DocumentsWithPlan int                 `json:"documents_with_plan"`
	SectionsPlanned   int                 `json:"sections_planned"`
	SectionsUpdated   int                 `json:"sections_updated"`
	SectionsSkipped   int                 `json:"sections_skipped"`
	Documents         []BackfillDocReport `json:"documents"`
	Checksums         BackfillChecksums   `json:"checksums"`
	Errors            []string            `json:"errors,omitempty"`
	Unrecoverable     int                 `json:"unrecoverable,omitempty"`
	StartedAt         string              `json:"started_at"`
	ElapsedMS         int64               `json:"elapsed_ms"`
	Validation        string              `json:"validation"`
}

type BackfillDocReport struct {
	DocumentID   int64  `json:"document_id"`
	Provider     string `json:"provider"`
	ExternalID   string `json:"external_id"`
	Kind         string `json:"kind"`
	Status       string `json:"status"`
	Error        string `json:"error,omitempty"`
	Sections     int    `json:"sections"`
	WithPlan     int    `json:"with_plan"`
	Updated      int    `json:"updated,omitempty"`
	PlanChecksum string `json:"plan_checksum"`
}

type BackfillChecksums struct {
	Before BackfillChecksumTriple `json:"before"`
	After  BackfillChecksumTriple `json:"after"`
	Equal  bool                   `json:"equal"`
}

type BackfillChecksumTriple struct {
	SectionText string `json:"section_text"`
	Chunks      string `json:"chunks"`
	Embeddings  string `json:"embeddings"`
}

type backfillOutcome struct {
	doc  corpus.BackfillDoc
	plan []corpus.ParagraphPlan
	rep  BackfillDocReport
	err  error
}

func backfillRun(ctx context.Context, opts BackfillOptions, stdout, stderr io.Writer) int {
	cfg, err := config.Load(config.PathFromFlag(opts.ConfigPath))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if cfg.DatabaseURL == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: database url is not configured")
		return 1
	}
	dbURL, err := preflightDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: database unavailable")
		return 1
	}
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: database unavailable")
		return 1
	}
	defer st.Close()

	rows, err := st.ListDocumentSectionsForBackfill(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	allDocs := corpus.GroupBackfillDocs(toCorpusRows(rows))
	eligible := corpus.DocsNeedingParagraphs(corpus.EligibleDocs(allDocs))

	beforeText, beforeChunks, beforeEmbeddings, err := st.SecurityChecksums(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	report := BackfillReport{
		Mode:              "dry_run",
		CreatedAt:         time.Now().UTC().Format(time.RFC3339),
		DocumentsEligible: len(eligible),
		DocumentsScanned:  len(eligible),
		Checksums: BackfillChecksums{
			Before: BackfillChecksumTriple{SectionText: beforeText, Chunks: beforeChunks, Embeddings: beforeEmbeddings},
		},
		StartedAt:  time.Now().UTC().Format(time.RFC3339),
		Validation: "ok",
	}
	started := time.Now()
	if opts.Apply {
		report.Mode = "apply"
	}

	var locators map[string]corpus.Item
	if strings.TrimSpace(opts.ExportURL) != "" {
		if opts.HTTPClient == nil {
			opts.HTTPClient = &http.Client{Timeout: backfillTimeout}
		}
		locators, err = corpus.BackfillLocators(ctx, corpus.RunOptions{
			ExportURL:   opts.ExportURL,
			ExportToken: cfg.ExportToken,
			HTTPClient:  opts.HTTPClient,
			Retry:       opts.Retry,
		})
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
	}

	if opts.Apply {
		if err := validateApplyGate(opts, eligible, &report); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
	}

	fetcher := opts.Fetch
	if fetcher == nil {
		fetcher = corpus.NewFetcher(corpus.FetchOptions{})
	}
	extract := opts.Extract
	if extract == nil {
		extract = corpus.Extract
	}

	results := make([]backfillOutcome, len(eligible))
	sem := make(chan struct{}, max(1, opts.Concurrency))
	var wg sync.WaitGroup
	var done atomic.Int64
	progress := time.NewTicker(10 * time.Second)
	defer progress.Stop()
	stopProgress := make(chan struct{})
	go func() {
		for {
			select {
			case <-progress.C:
				_, _ = fmt.Fprintf(stderr, "tributary: backfill progress %d/%d\n", done.Load(), len(eligible))
			case <-stopProgress:
				return
			}
		}
	}()
	for i, doc := range eligible {
		wg.Add(1)
		go func(i int, doc corpus.BackfillDoc) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() {
				<-sem
				done.Add(1)
			}()
			rep, plan, err := backfillOne(ctx, doc, locators, fetcher, extract)
			results[i] = backfillOutcome{doc: doc, plan: plan, rep: rep, err: err}
		}(i, doc)
	}
	wg.Wait()
	close(stopProgress)

	if opts.Apply && opts.FromReport != "" {
		if err := verifyFromReportMatch(opts.FromReport, results); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
	}

	for _, r := range results {
		if r.err != nil {
			report.Unrecoverable++
			report.Errors = append(report.Errors, fmt.Sprintf("document %d: %v", r.doc.DocumentID, r.err))
			r.rep.Status = "mismatch"
			r.rep.Error = r.err.Error()
		}
		if len(r.plan) > 0 {
			report.DocumentsWithPlan++
			for _, p := range r.plan {
				report.SectionsPlanned++
				if opts.Apply && r.err == nil {
					n, uerr := st.UpdateSectionParagraphStarts(ctx, r.doc.DocumentID, p.Ordinal, p.Starts)
					if uerr != nil {
						report.Errors = append(report.Errors, fmt.Sprintf("document %d section %d: %v", r.doc.DocumentID, p.Ordinal, uerr))
						r.rep.Error = uerr.Error()
						r.rep.Status = "error"
					} else if n > 0 {
						report.SectionsUpdated++
						r.rep.Updated++
					} else {
						report.SectionsSkipped++
					}
					if uerr == nil && len(p.HeadingStarts) > 0 {
						if _, herr := st.UpdateSectionHeadingStarts(ctx, r.doc.DocumentID, p.Ordinal, p.HeadingStarts); herr != nil {
							report.Errors = append(report.Errors, fmt.Sprintf("document %d section %d headings: %v", r.doc.DocumentID, p.Ordinal, herr))
							r.rep.Error = herr.Error()
							r.rep.Status = "error"
						}
					}
				}
			}
			if r.err == nil && r.rep.Status == "" {
				if opts.Apply {
					r.rep.Status = "applied"
				} else {
					r.rep.Status = "planned"
				}
			}
		} else if r.err == nil && r.rep.Status == "" {
			r.rep.Status = "no_paragraphs"
		}
		report.Documents = append(report.Documents, r.rep)
	}

	afterText, afterChunks, afterEmbeddings, err := st.SecurityChecksums(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	report.Checksums.After = BackfillChecksumTriple{SectionText: afterText, Chunks: afterChunks, Embeddings: afterEmbeddings}
	report.Checksums.Equal = report.Checksums.Before == report.Checksums.After
	if !report.Checksums.Equal {
		report.Validation = "checksum_mismatch"
		report.Errors = append(report.Errors, "security checksums changed during run")
	}
	report.Applied = opts.Apply
	report.ElapsedMS = time.Since(started).Milliseconds()

	if opts.ReportPath != "" {
		if err := writeBackfillReport(opts.ReportPath, report); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: write report: %v\n", err)
			return 1
		}
	}
	printBackfillSummary(stdout, report)
	if !report.Checksums.Equal || report.Unrecoverable > 0 {
		return 1
	}
	return 0
}

func toCorpusRows(rows []store.BackfillSection) []corpus.BackfillSection {
	out := make([]corpus.BackfillSection, len(rows))
	for i, r := range rows {
		out[i] = corpus.BackfillSection{
			DocumentID: r.DocumentID, Provider: r.Provider, ExternalID: r.ExternalID,
			Kind: string(r.Kind), ContentKind: r.ContentKind,
			CanonicalURL: r.CanonicalURL, MediaURL: r.MediaURL,
			Ordinal: r.Ordinal, Text: r.Text, ParagraphStarts: r.ParagraphStarts, HeadingStarts: r.HeadingStarts,
		}
	}
	return out
}

func backfillOne(ctx context.Context, doc corpus.BackfillDoc, locators map[string]corpus.Item, fetcher *corpus.Fetcher, extract corpus.ExtractFunc) (BackfillDocReport, []corpus.ParagraphPlan, error) {
	rep := BackfillDocReport{
		DocumentID: doc.DocumentID, Provider: doc.Provider, ExternalID: doc.ExternalID,
		Kind: doc.Kind, Sections: len(doc.Sections),
	}
	item, ok := locateBackfillItem(doc, locators)
	if !ok {
		return rep, nil, fmt.Errorf("no fetchable locator")
	}
	body, err := extract(ctx, item, corpus.Options{Fetch: fetcher})
	if err != nil {
		return rep, nil, err
	}
	plan, err := corpus.PlanForDoc(doc, body)
	if err != nil {
		return rep, nil, err
	}
	rep.WithPlan = len(plan)
	rep.PlanChecksum = planChecksum(plan)
	return rep, plan, nil
}

func locateBackfillItem(doc corpus.BackfillDoc, locators map[string]corpus.Item) (corpus.Item, bool) {
	if it, ok := locators[strings.TrimSpace(doc.Provider)+"\x00"+strings.TrimSpace(doc.ExternalID)]; ok {
		return it, true
	}
	ref := strings.TrimSpace(doc.CanonicalURL)
	if ref == "" {
		ref = strings.TrimSpace(doc.MediaURL)
	}
	if ref == "" {
		return corpus.Item{}, false
	}
	item := corpus.Item{
		Kind: contract.Kind(doc.Kind), URL: ref, Canonical: strings.TrimSpace(doc.CanonicalURL),
		MediaURL: strings.TrimSpace(doc.MediaURL),
		Provider: doc.Provider, ExternalID: doc.ExternalID,
	}
	item.Locator = corpus.LocatorURL
	return item, true
}

func planChecksum(plan []corpus.ParagraphPlan) string {
	if len(plan) == 0 {
		return ""
	}
	b, _ := json.Marshal(plan)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

func verifyFromReportMatch(path string, results []backfillOutcome) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read dry-run report: %w", err)
	}
	var prev BackfillReport
	if err := json.Unmarshal(raw, &prev); err != nil {
		return fmt.Errorf("decode dry-run report: %w", err)
	}
	prevByID := make(map[int64]BackfillDocReport, len(prev.Documents))
	for _, d := range prev.Documents {
		prevByID[d.DocumentID] = d
	}
	if len(prevByID) != len(results) {
		return fmt.Errorf("dry-run report has %d documents, current plan has %d", len(prevByID), len(results))
	}
	for _, r := range results {
		pd, ok := prevByID[r.doc.DocumentID]
		if !ok {
			return fmt.Errorf("document %d is not in the dry-run report", r.doc.DocumentID)
		}
		if r.err != nil {
			if pd.Error != r.err.Error() {
				return fmt.Errorf("document %d outcome changed since dry run: %q vs %q", r.doc.DocumentID, pd.Error, r.err.Error())
			}
			continue
		}
		if pd.Error != "" {
			return fmt.Errorf("document %d previously failed (%q) but now extracts", r.doc.DocumentID, pd.Error)
		}
		if pd.PlanChecksum != planChecksum(r.plan) {
			return fmt.Errorf("document %d paragraph plan differs from dry-run report", r.doc.DocumentID)
		}
	}
	return nil
}

func validateApplyGate(opts BackfillOptions, eligible []corpus.BackfillDoc, report *BackfillReport) error {
	_ = report
	if opts.ExpectDocs > 0 && opts.ExpectDocs != len(eligible) {
		return fmt.Errorf("expected %d documents to backfill, found %d", opts.ExpectDocs, len(eligible))
	}
	if opts.FromReport != "" {
		raw, err := os.ReadFile(opts.FromReport)
		if err != nil {
			return fmt.Errorf("read dry-run report: %w", err)
		}
		var prev BackfillReport
		if err := json.Unmarshal(raw, &prev); err != nil {
			return fmt.Errorf("decode dry-run report: %w", err)
		}
		if prev.DocumentsEligible != len(eligible) {
			return fmt.Errorf("dry-run report expected %d documents, current database has %d", prev.DocumentsEligible, len(eligible))
		}
		if prev.Validation != "ok" {
			return fmt.Errorf("dry-run report validation is %q", prev.Validation)
		}
	}
	return nil
}

func writeBackfillReport(path string, report BackfillReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o600)
}

func printBackfillSummary(w io.Writer, r BackfillReport) {
	_, _ = fmt.Fprintf(w,
		"mode %s\neligible %d\nwith_plan %d\nsections_planned %d\nsections_updated %d\nsections_skipped %d\nunrecoverable %d\nchecksums_equal %t\nvalidation %s\n",
		r.Mode, r.DocumentsEligible, r.DocumentsWithPlan, r.SectionsPlanned, r.SectionsUpdated,
		r.SectionsSkipped, r.Unrecoverable, r.Checksums.Equal, r.Validation)
}
