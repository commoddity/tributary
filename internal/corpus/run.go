package corpus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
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
}

// Result is what one run did.
type Result struct {
	Created   int
	Updated   int
	Unchanged int
	Rejected  int
	Failed    int
	CacheDir  string
	StatePath string
}

// FailedItems is every item that did not land successfully.
func (r Result) FailedItems() int { return r.Rejected + r.Failed }

// Summary renders the counts and paths, never a body, a title or a URL.
func (r Result) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "created %d\nupdated %d\nunchanged %d\nrejected %d\nfailed %d\n",
		r.Created, r.Updated, r.Unchanged, r.Rejected, r.Failed)
	fmt.Fprintf(&b, "cache %s\nstate %s\n", r.CacheDir, r.StatePath)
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
		opts.HTTPClient = &http.Client{Timeout: 60 * time.Second}
	}
	res := Result{CacheDir: opts.CacheDir, StatePath: opts.StatePath}

	var (
		items []Item
		errs  ItemErrors
		err   error
	)
	switch {
	case opts.ManifestPath != "":
		items, errs, err = LoadManifestFile(opts.ManifestPath)
	case opts.ExportURL != "":
		items, errs, err = walkExport(ctx, opts)
	default:
		return res, errors.New("run: no manifest or export given")
	}
	if err != nil {
		return res, err
	}
	res.Failed += len(errs)

	state := loadState(opts.StatePath)

	var batch []json.RawMessage
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		counts, err := sendBatch(ctx, opts, batch)
		if err != nil {
			return err
		}
		res.Created += counts.Created
		res.Updated += counts.Updated
		res.Unchanged += counts.Unchanged
		res.Rejected += counts.Rejected
		batch = batch[:0]
		return nil
	}

	for i, item := range items {
		if opts.MaxItems > 0 && i >= opts.MaxItems {
			break
		}
		if err := ctx.Err(); err != nil {
			return res, err
		}

		fp := fingerprintOf(item)
		if state[item.Provider+"\x00"+item.ExternalID] == fp {
			res.Unchanged++
			continue
		}

		body, exErr := opts.Extract(ctx, item, Options{Fetch: opts.Fetch})
		if exErr != nil {
			res.Failed++
			continue
		}
		doc, docErr := DocumentFromItem(item, body)
		if docErr != nil {
			res.Failed++
			continue
		}
		raw, marshalErr := EncodeDocument(doc)
		if marshalErr != nil {
			res.Failed++
			continue
		}
		batch = append(batch, raw)
		state[item.Provider+"\x00"+item.ExternalID] = fp

		if len(batch) >= opts.BatchSize {
			if err := flush(); err != nil {
				return res, err
			}
		}
	}
	if err := flush(); err != nil {
		return res, err
	}

	// Persist only after the last batch is acknowledged, so a crash before
	// this point re-walks rather than skipping.
	if err := saveState(opts.StatePath, state); err != nil {
		return res, err
	}
	return res, nil
}

// batchCounts is what the server said about one batch.
type batchCounts struct {
	Created, Updated, Unchanged, Rejected, Failed int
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
	req, err := http.NewRequestWithContext(ctx, http.MethodPut,
		strings.TrimSuffix(opts.ServerURL, "/")+"/v1/documents", bytes.NewReader(payload))
	if err != nil {
		return counts, err
	}
	req.Header.Set("Authorization", "Bearer "+opts.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := opts.HTTPClient.Do(req)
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
	}
	// A document the server did not mention is a failure to account for, not a
	// success by default.
	if missing := len(batch) - len(body.Documents); missing > 0 {
		counts.Failed += missing
	}
	return counts, nil
}

// walkExport is T41's export entry point; the paginated walk lands in S4.
func walkExport(_ context.Context, _ RunOptions) ([]Item, ItemErrors, error) {
	return nil, nil, errors.New("export: not implemented")
}
