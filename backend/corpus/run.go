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
	"time"

	"github.com/commoddity/tributary/backend/contract"
)

// ExtractFunc extracts one item. It is a function so a test can inject a fake
// without a build tag, and so the real pipeline is what `make verify` exercises.
type ExtractFunc func(ctx context.Context, item Item, opts Options) (Body, error)

// RunOptions is one import run.
type RunOptions struct {
	ManifestPath string
	ExportURL    string
	ServerURL    string
	Token        string
	StatePath    string
	CacheDir     string
	Extract      ExtractFunc
	Fetch        *Fetcher
	BatchSize    int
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
	// Timing is part of the summary because batch sizing is a measurement, not
	// a guess: an operator needs seconds per article to choose the next size.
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

const defaultBatchSize = 20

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
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.HTTPClient == nil {
		// PUT waits for the server to chunk and embed the whole batch. Fake
		// embeddings finish in seconds; a real local model on a long article
		// or a short book can take several minutes, so the bound is generous.
		opts.HTTPClient = &http.Client{Timeout: 15 * time.Minute}
	}
	res := Result{CacheDir: opts.CacheDir, StatePath: opts.StatePath}

	// The lock is taken before the state is read, so two processes cannot both
	// load a stale state and both decide to redo the corpus.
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

	// Validate the whole input against the requested kind before extracting,
	// caching or sending anything. A mismatch rejects the batch; a partial
	// import of a mixed input would leave the operator unable to tell which
	// items landed.
	if err := ValidateKind(items, opts.Kind); err != nil {
		return res, err
	}

	state := loadState(opts.StatePath)

	// The watermark moves only after a clean run, so a failed run retries the
	// same window rather than skipping it.
	runStart := opts.Now().UTC()
	startedAt := opts.Now()
	res.Attempted = len(items)
	// Elapsed is set on every return path. A defer would run after the caller
	// has already read the summary, which is how the first batch reported 0s.
	finish := func() { res.Elapsed = opts.Now().Sub(startedAt) }

	var batch []json.RawMessage
	// pending holds the (state key, fingerprint) for each queued document, so a
	// fingerprint is recorded only after the server acknowledges that document.
	// Recording it at queue time marked an item done even when the server
	// rejected it, and the next run then skipped it forever.
	type pendingEntry struct{ key, fp string }
	var pending []pendingEntry

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		counts, err := sendBatch(ctx, opts, batch)
		if err != nil {
			return err
		}
		if opts.Log != nil {
			opts.Log.Info("import batch",
				"component", "corpus-import",
				"outcome", "acknowledged",
				"created", counts.Created,
				"updated", counts.Updated,
				"unchanged", counts.Unchanged,
				"rejected", counts.Rejected,
			)
		}
		res.Created += counts.Created
		res.Updated += counts.Updated
		res.Unchanged += counts.Unchanged
		res.Rejected += counts.Rejected
		// Record only what the server took. A rejected document must not be
		// recorded, or the next run treats it as unchanged and never retries it.
		for i, p := range pending {
			if i < len(counts.AcceptedAt) && counts.AcceptedAt[i] {
				state[p.key] = p.fp
				continue
			}
			delete(state, p.key)
		}
		batch = batch[:0]
		pending = pending[:0]
		// Checkpoint after every acknowledged batch. A crash then loses at most
		// the batch in flight, instead of re-extracting everything from an
		// unchanged prefix. The watermark still moves only at the end, so a
		// partial run never narrows the next window.
		return saveState(opts.StatePath, state)
	}

	for i, item := range items {
		if opts.MaxItems > 0 && i >= opts.MaxItems {
			break
		}
		if err := ctx.Err(); err != nil {
			return res, err
		}

		key := item.Provider + "\x00" + item.ExternalID

		if item.Deleted {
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

		// A book's locator must serve the file, not a catalogue page. Checked
		// before extraction so the failure is about the URL, not a parse error
		// much later. Skipped when there is no fetcher, which is a file-only run.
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
		// The corpus is English-only, and an export's own language claim can be
		// wrong. The check reads the extracted body, so it is the one place a
		// non-English item can be stopped before it is chunked and embedded.
		if langErr := checkEnglish(body.Text()); langErr != nil {
			res.noteFailure(opts.Log, item, "language", langErr)
			continue
		}
		doc, docErr := DocumentFromItem(item, body)
		if docErr != nil {
			res.noteFailure(opts.Log, item, "document", docErr)
			continue
		}
		raw, marshalErr := EncodeDocument(doc)
		if marshalErr != nil {
			res.noteFailure(opts.Log, item, "encode", marshalErr)
			continue
		}
		batch = append(batch, raw)
		pending = append(pending, pendingEntry{key: key, fp: fp})

		if len(batch) >= opts.BatchSize {
			if err := flush(); err != nil {
				return res, err
			}
		}
	}
	if err := flush(); err != nil {
		return res, err
	}

	// Persist again after the last batch, so a run whose final batch was the
	// only one still leaves state behind.
	if err := saveState(opts.StatePath, state); err != nil {
		finish()
		return res, err
	}
	// Persist the resume position so the next batch continues where this one
	// stopped. It is saved even when items failed: the cursor describes what was
	// read, not what succeeded, and re-reading a page would not fix a failure.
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
	Accepted int
	// AcceptedAt marks each position the server accepted, so a rejection in the
	// middle of a batch does not stop later documents from being recorded.
	AcceptedAt []bool
}

// sendBatch PUTs one batch and counts the server's per-document statuses, so a
// run reports what actually landed rather than what was sent.
func sendBatch(ctx context.Context, opts RunOptions, batch []json.RawMessage) (batchCounts, error) {
	var counts batchCounts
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
		req.Header.Set("Authorization", "Bearer "+opts.Token)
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
	// A document the server did not mention is a failure to account for, not a
	// success by default.
	if missing := len(batch) - len(body.Documents); missing > 0 {
		counts.Failed += missing
	}
	return counts, nil
}

// deleteDocument removes one tombstoned document through the ingest delete
// route. Idempotent: deleting something already gone is not an error.
func deleteDocument(ctx context.Context, opts RunOptions, item Item) error {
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
		req.Header.Set("Authorization", "Bearer "+opts.Token)
		req.Header.Set("Content-Type", "application/json")
		return req, nil
	}

	// A 404 is the outcome a tombstone wanted, so it is accepted, not retried.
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
		// Already gone is the outcome a tombstone wanted.
		return nil
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("delete document: status %d", resp.StatusCode)
	}
	return nil
}
