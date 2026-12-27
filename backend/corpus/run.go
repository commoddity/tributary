package corpus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/commoddity/tributary/backend/contract"
)

// ExtractFunc extracts one item. It is a function so a test can inject a fake
// without a build tag, and so the real pipeline is what `make verify` exercises.
type ExtractFunc func(ctx context.Context, item Item, opts Options) (Body, error)

// TokenSource returns a fresh bearer token for the ingest API. It lets a
// long-running import refresh an expiring client-credentials token per batch.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// RunOptions is one import run.
type RunOptions struct {
	ManifestPath string
	ExportURL    string
	ServerURL    string
	Token        string
	TokenSource  TokenSource
	ExportToken  string
	StatePath    string
	CacheDir     string
	Extract      ExtractFunc
	Fetch        *Fetcher
	BatchSize    int
	Concurrency  int
	HTTPClient   *http.Client
	Now          func() time.Time
	// MaxItems bounds a run, for tests and for a cautious first import.
	MaxItems int
	// ResumeCursor is the export position this run continues from. Persisted
	// between runs so a corpus can be imported in reviewable batches.
	ResumeCursor string
	// ExportPageSize overrides the export page size (default 100).
	ExportPageSize int
	// Since, when set, asks the export only for items changed at or after it.
	// A sync run fills this from the persisted watermark.
	Since time.Time
	// Until bounds the walk at the top, exclusive: only items changed before
	// it. It exists for a bounded backfill, never for the normal sync path.
	Until time.Time
	// ExternalID asks the export for exactly one item and stops after one
	// page. An already-imported item is reported unchanged, not as an error.
	ExternalID string
	// Kind is the one kind this run imports. It is required, and every input
	// item must match it: an ingest run is single-kind so that a mixed input
	// cannot leave the operator guessing which items landed.
	Kind contract.Kind
	// Retry bounds in-run retries for transient failures. Zero means defaults.
	Retry RetryPolicy
	// Log receives structured item and batch lines. Nil discards them.
	Log *slog.Logger
}

// Result is what one run did.
type Result struct {
	Created   int
	Updated   int
	Unchanged int
	Rejected  int
	Failed    int
	Deleted   int
	CacheDir  string
	StatePath string
	// Failures explains each failed item. The count alone tells an operator
	// that something broke but not what, which turns a clear per-item error
	// into a mystery. Capped so a wholly broken corpus cannot flood memory.
	Failures []ItemFailure
	// NextCursor is where the next batch resumes an export walk. Empty when the
	// walk reached the end.
	NextCursor string
	// Truncated reports that the run stopped at MaxItems rather than at the end
	// of the export.
	Truncated bool
	// Elapsed is the wall time of the run, and PerItem is that time divided by
	// the items attempted, so a batch can be sized from measurement.
	Elapsed   time.Duration
	Attempted int
}

// ItemFailure is one item that did not land, in a form safe to print.
//
// It carries the position and the idempotency key, never a title or a URL:
// those are corpus data and must not reach a log.
type ItemFailure struct {
	Position   int
	ExternalID string
	Stage      string
	Message    string
}

const maxReportedFailures = 50

// noteFailure records a failure, up to the cap.
func (r *Result) noteFailure(log *slog.Logger, item Item, stage string, err error) {
	r.Failed++
	if log != nil {
		log.Error("import item",
			"component", "corpus-import",
			"position", item.Line,
			"external_id", item.ExternalID,
			"stage", stage,
			"outcome", "failed",
			"operation", stage,
			"error_class", stage,
			slog.String("detail", err.Error()),
		)
	}
	if len(r.Failures) >= maxReportedFailures {
		return
	}
	r.Failures = append(r.Failures, ItemFailure{
		Position:   item.Line,
		ExternalID: item.ExternalID,
		Stage:      stage,
		Message:    err.Error(),
	})
}

// FailedItems is every item that did not land successfully.
func (r Result) FailedItems() int { return r.Rejected + r.Failed }

// Summary renders the counts and paths, never a body, a title or a URL.
func (r Result) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "created %d\nupdated %d\nunchanged %d\nrejected %d\nfailed %d\ndeleted %d\n",
		r.Created, r.Updated, r.Unchanged, r.Rejected, r.Failed, r.Deleted)
	if r.Attempted > 0 {
		per := r.Elapsed / time.Duration(r.Attempted)
		fmt.Fprintf(&b, "attempted %d\ntotal %s\nper_item %s\n",
			r.Attempted, r.Elapsed.Round(time.Millisecond), per.Round(time.Millisecond))
	}
	if r.Truncated {
		fmt.Fprintf(&b, "more %s\n", "remaining")
	}
	fmt.Fprintf(&b, "cache %s\nstate %s\n", r.CacheDir, r.StatePath)
	return b.String()
}

// FailureSummary lists why items failed, for stderr. It reports the position,
// the idempotency key, the stage and the reason, and nothing corpus-derived.
func (r Result) FailureSummary() string {
	if len(r.Failures) == 0 {
		return ""
	}
	var b strings.Builder
	for _, f := range r.Failures {
		ref := fmt.Sprintf("item %d", f.Position)
		if f.ExternalID != "" {
			ref += " (" + f.ExternalID + ")"
		}
		fmt.Fprintf(&b, "%s at %s: %s\n", ref, f.Stage, f.Message)
	}
	if r.Failed > len(r.Failures) {
		fmt.Fprintf(&b, "and %d more\n", r.Failed-len(r.Failures))
	}
	return b.String()
}

// minPlausibleYear ignores placeholder artifact dates such as Calibre's 0101-01-01.
const minPlausibleYear = 1000

func preferArtifactDate(log *slog.Logger, item Item, fileDate string) string {
	if fileDate == "" {
		return item.PublishedAt
	}
	artifactDate, _ := parseStatedDate(fileDate)
	if artifactDate == nil || artifactDate.Year() < minPlausibleYear {
		return item.PublishedAt
	}
	if log != nil {
		manifestDate, _ := parseStatedDate(item.PublishedAt)
		if manifestDate != nil &&
			(manifestDate.Sub(*artifactDate) > 365*24*time.Hour || artifactDate.Sub(*manifestDate) > 365*24*time.Hour) {
			log.Warn("import date disagreement",
				"component", "corpus-import",
				"external_id", item.ExternalID,
				"manifest", item.PublishedAt,
				"file", fileDate,
			)
		}
	}
	return fileDate
}

// parseStatedDate parses the manifest or artifact date string using the same
// precision rules as DocumentFromItem.
func parseStatedDate(s string) (*time.Time, error) {
	t, _ := parsePublished(s, "")
	if t == nil {
		return nil, nil
	}
	return t, nil
}

// checkFutureDate refuses a publication date that postdates the run that read
// it, so neither a manifest nor a file's dc:date can store a future date.
func checkFutureDate(doc contract.Document, runStart time.Time) error {
	if doc.PublishedAt != nil && doc.PublishedAt.After(runStart) {
		return fmt.Errorf("published_at %s is after the run clock %s", doc.PublishedAt.UTC().Format(time.RFC3339), runStart.Format(time.RFC3339))
	}
	return nil
}

const defaultBatchSize = 20

type pendingEntry struct{ key, fp string }

type pendingBatch struct {
	raws    []json.RawMessage
	pending []pendingEntry
	result  chan batchResult
}

type batchResult struct {
	counts batchCounts
	err    error
}

type batchPipeline struct {
	ctx     context.Context
	opts    RunOptions
	state   map[string]string
	res     *Result
	mu      sync.Mutex
	cur     pendingBatch
	bodies  []pendingBatch
	wg      sync.WaitGroup
	cancel  context.CancelFunc
	sendCtx context.Context
}

func newBatchPipeline(ctx context.Context, opts RunOptions, state map[string]string, res *Result) *batchPipeline {
	b := &batchPipeline{
		ctx: ctx, opts: opts, state: state, res: res,
		sendCtx: ctx,
	}
	if opts.Concurrency > 1 {
		b.sendCtx, b.cancel = context.WithCancel(ctx)
	}
	return b
}

func (b *batchPipeline) add(key, fp string, raw json.RawMessage) {
	b.cur.raws = append(b.cur.raws, raw)
	b.cur.pending = append(b.cur.pending, pendingEntry{key: key, fp: fp})
}

func (b *batchPipeline) flushIfFull() error {
	if len(b.cur.raws) < b.opts.BatchSize {
		return nil
	}
	return b.submit()
}

func (b *batchPipeline) submit() error {
	if len(b.cur.raws) == 0 {
		return nil
	}
	if len(b.bodies) >= b.opts.Concurrency {
		if err := b.waitOne(); err != nil {
			return err
		}
	}
	pb := b.cur
	pb.result = make(chan batchResult, 1)
	b.bodies = append(b.bodies, pb)
	b.wg.Add(1)
	go func(pb pendingBatch) {
		defer b.wg.Done()
		counts, err := sendBatch(b.sendCtx, b.opts, pb.raws)
		pb.result <- batchResult{counts: counts, err: err}
	}(pb)
	b.cur = pendingBatch{}
	return nil
}

func (b *batchPipeline) waitOne() error {
	if len(b.bodies) == 0 {
		return nil
	}
	pb := b.bodies[0]
	b.bodies = b.bodies[1:]
	return b.apply(pb, <-pb.result)
}

func (b *batchPipeline) apply(pb pendingBatch, r batchResult) error {
	if r.err != nil {
		if b.cancel != nil {
			b.cancel()
		}
		return r.err
	}
	if b.opts.Log != nil {
		b.opts.Log.Info("import batch",
			"component", "corpus-import",
			"outcome", "acknowledged",
			"created", r.counts.Created,
			"updated", r.counts.Updated,
			"unchanged", r.counts.Unchanged,
			"rejected", r.counts.Rejected,
		)
	}
	b.mu.Lock()
	b.res.Created += r.counts.Created
	b.res.Updated += r.counts.Updated
	b.res.Unchanged += r.counts.Unchanged
	b.res.Rejected += r.counts.Rejected
	for i, p := range pb.pending {
		if i < len(r.counts.AcceptedAt) && r.counts.AcceptedAt[i] {
			b.state[p.key] = p.fp
			continue
		}
		delete(b.state, p.key)
	}
	err := saveState(b.opts.StatePath, b.state)
	b.mu.Unlock()
	return err
}

func (b *batchPipeline) drain() error {
	for len(b.bodies) > 0 {
		if err := b.waitOne(); err != nil {
			return err
		}
	}
	return nil
}

func (b *batchPipeline) finish() error {
	if err := b.submit(); err != nil {
		return err
	}
	if err := b.drain(); err != nil {
		return err
	}
	b.wg.Wait()
	if b.cancel != nil {
		b.cancel()
	}
	return nil
}

// Run executes one import: load, extract, cache, emit, send.
//
// A per-item failure never aborts the run; only a transport or auth failure
// does, because continuing would report every remaining item as failed.
func Run(ctx context.Context, opts RunOptions) (Result, error) {
	if opts.Extract == nil {
		opts.Extract = Extract
	}
	if opts.BatchSize <= 0 {
		opts.BatchSize = defaultBatchSize
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = 1
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 15 * time.Minute}
	}
	res := Result{CacheDir: opts.CacheDir, StatePath: opts.StatePath}

	stateDir := filepath.Dir(opts.StatePath)
	lock, err := acquireLock(stateDir)
	if err != nil {
		return res, err
	}
	defer lock.Release()

	var (
		items []Item
		errs  ItemErrors
	)
	switch {
	case opts.ManifestPath != "":
		var err error
		items, errs, err = LoadManifestFile(opts.ManifestPath)
		if err != nil {
			return res, err
		}
	case opts.ExportURL != "":
		walked, werr := walkExport(ctx, opts)
		if werr != nil {
			return res, werr
		}
		items, errs = walked.Items, walked.Errors
		res.NextCursor = walked.NextCursor
		res.Truncated = walked.Truncated
	default:
		return res, errors.New("run: no manifest or export given")
	}
	res.Failed += len(errs)
	res.Attempted += len(errs)
	for _, ie := range errs {
		if len(res.Failures) >= maxReportedFailures {
			break
		}
		res.Failures = append(res.Failures, ItemFailure{
			Position: ie.Line,
			Stage:    "load",
			Message:  ie.Message,
		})
	}

	if err := ValidateKind(items, opts.Kind); err != nil {
		return res, err
	}

	state := loadState(opts.StatePath)

	runStart := opts.Now().UTC()
	startedAt := opts.Now()
	res.Attempted += len(items)
	finish := func() { res.Elapsed = opts.Now().Sub(startedAt) }

	b := newBatchPipeline(ctx, opts, state, &res)

	for i, item := range items {
		if opts.MaxItems > 0 && i >= opts.MaxItems {
			break
		}
		if err := ctx.Err(); err != nil {
			return res, err
		}

		key := item.Provider + "\x00" + item.ExternalID

		if item.Deleted {
			if err := b.drain(); err != nil {
				return res, err
			}
			b.wg.Wait()
			if err := deleteDocument(ctx, opts, item); err != nil {
				res.noteFailure(opts.Log, item, "delete", err)
				continue
			}
			delete(state, key)
			res.Deleted++
			continue
		}

		fp := fingerprintOf(item)
		if state[key] == fp {
			res.Unchanged++
			if opts.Log != nil {
				opts.Log.Debug("import item",
					"component", "corpus-import",
					"position", item.Line,
					"external_id", item.ExternalID,
					"stage", "fingerprint",
					"outcome", "unchanged",
				)
			}
			continue
		}

		if item.Kind == contract.KindBook && item.Locator == LocatorURL && opts.Fetch != nil {
			ref := item.Canonical
			if ref == "" {
				ref = item.URL
			}
			if checkErr := opts.Fetch.BookDownloadURL(ctx, ref); checkErr != nil {
				res.noteFailure(opts.Log, item, "book-file", checkErr)
				continue
			}
		}

		body, exErr := opts.Extract(ctx, item, Options{Fetch: opts.Fetch})
		if exErr != nil {
			res.noteFailure(opts.Log, item, "extract", exErr)
			continue
		}
		if langErr := checkEnglish(body.Text()); langErr != nil {
			res.noteFailure(opts.Log, item, "language", langErr)
			continue
		}
		item.PublishedAt = preferArtifactDate(opts.Log, item, body.Meta.PublishedAt)
		if opts.Log != nil {
			for _, w := range body.Warnings {
				opts.Log.Warn("import extraction warning",
					"component", "corpus-import",
					"external_id", item.ExternalID,
					"warning", w,
				)
			}
		}
		doc, docErr := DocumentFromItem(item, body)
		if docErr != nil {
			res.noteFailure(opts.Log, item, "document", docErr)
			continue
		}
		if dateErr := checkFutureDate(doc, runStart); dateErr != nil {
			res.noteFailure(opts.Log, item, "date", dateErr)
			continue
		}
		raw, marshalErr := EncodeDocument(doc)
		if marshalErr != nil {
			res.noteFailure(opts.Log, item, "encode", marshalErr)
			continue
		}
		b.add(key, fp, raw)
		if err := b.flushIfFull(); err != nil {
			return res, err
		}
	}
	if err := b.finish(); err != nil {
		return res, err
	}

	if err := saveState(opts.StatePath, state); err != nil {
		finish()
		return res, err
	}
	if opts.ExportURL != "" {
		if err := saveCursor(filepath.Dir(opts.StatePath), res.NextCursor); err != nil {
			finish()
			return res, err
		}
	}
	if res.FailedItems() == 0 {
		if err := saveWatermark(filepath.Dir(opts.StatePath), runStart); err != nil {
			finish()
			return res, err
		}
	}
	finish()
	return res, nil
}

// batchCounts is what the server said about one batch.
type batchCounts struct {
	Created, Updated, Unchanged, Rejected, Failed int
	// Accepted is how many documents the server took, in batch order, up to the
	// first one it refused. The importer records fingerprints by position, and a
	// rejected document must not be recorded as done.
	Accepted   int
	AcceptedAt []bool
}

func pushToken(ctx context.Context, opts RunOptions) (string, error) {
	if opts.Token != "" {
		return opts.Token, nil
	}
	if opts.TokenSource == nil {
		return "", errors.New("no push token configured")
	}
	token, err := opts.TokenSource.Token(ctx)
	if err != nil {
		return "", fmt.Errorf("push token: %w", err)
	}
	return token, nil
}

func sendBatch(ctx context.Context, opts RunOptions, batch []json.RawMessage) (batchCounts, error) {
	var counts batchCounts
	token, err := pushToken(ctx, opts)
	if err != nil {
		return counts, err
	}
	payload, err := json.Marshal(struct {
		Documents []json.RawMessage `json:"documents"`
	}{batch})
	if err != nil {
		return counts, err
	}
	target := strings.TrimSuffix(opts.ServerURL, "/") + "/v1/documents"
	build := func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		return req, nil
	}

	resp, err := retryingDo(ctx, opts.HTTPClient, opts.Retry, build, func(status int) bool {
		return status == http.StatusOK
	})
	if err != nil {
		return counts, fmt.Errorf("send batch: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return counts, fmt.Errorf("send batch: server refused the token (status %d)", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return counts, fmt.Errorf("send batch: status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return counts, fmt.Errorf("send batch: read response: %w", err)
	}
	var body struct {
		Documents []struct {
			Status string `json:"status"`
		} `json:"documents"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return counts, fmt.Errorf("send batch: decode response: %w", err)
	}
	for _, d := range body.Documents {
		switch d.Status {
		case "created":
			counts.Created++
		case "updated":
			counts.Updated++
		case "unchanged":
			counts.Unchanged++
		case "rejected":
			counts.Rejected++
		default:
			counts.Failed++
		}
		counts.AcceptedAt = append(counts.AcceptedAt, d.Status != "rejected")
	}
	if missing := len(batch) - len(body.Documents); missing > 0 {
		counts.Failed += missing
	}
	return counts, nil
}

func deleteDocument(ctx context.Context, opts RunOptions, item Item) error {
	token, err := pushToken(ctx, opts)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(struct {
		Documents []struct {
			Provider   string `json:"provider"`
			ExternalID string `json:"external_id"`
		} `json:"documents"`
	}{Documents: []struct {
		Provider   string `json:"provider"`
		ExternalID string `json:"external_id"`
	}{{Provider: item.Provider, ExternalID: item.ExternalID}}})
	if err != nil {
		return err
	}
	target := strings.TrimSuffix(opts.ServerURL, "/") + "/v1/documents"
	build := func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodDelete, target, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		return req, nil
	}

	resp, err := retryingDo(ctx, opts.HTTPClient, opts.Retry, build, func(status int) bool {
		return status == http.StatusOK || status == http.StatusNotFound
	})
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)

	switch {
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return fmt.Errorf("delete document: server refused the token (status %d)", resp.StatusCode)
	case resp.StatusCode == http.StatusNotFound:
		return nil
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("delete document: status %d", resp.StatusCode)
	}
	return nil
}
