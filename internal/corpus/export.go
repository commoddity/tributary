package corpus

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// exportPage is one page of the documented export response. Items reuse the
// manifest's own item shape, so there is no translation layer: the same loader
// reads both.
type exportPage struct {
	Items      []json.RawMessage `json:"items"`
	NextCursor *string           `json:"next_cursor"`
}

const (
	exportPageSize  = 100
	exportMaxPages  = 10000
	exportPageBytes = 8 << 20
)

// walkExport follows next_cursor to exhaustion and feeds every item through the
// manifest loader.
//
// A per-item rejection is collected, never fatal. A transport, auth or shape
// failure is fatal: continuing a walk that cannot authenticate would mark every
// remaining item as failed.
func walkExport(ctx context.Context, opts RunOptions) ([]Item, ItemErrors, error) {
	if opts.ExportURL == "" {
		return nil, nil, fmt.Errorf("export: no url given")
	}
	if opts.Token == "" {
		return nil, nil, fmt.Errorf("export: no token configured")
	}
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	pageSize := opts.ExportPageSize
	if pageSize <= 0 {
		pageSize = exportPageSize
	}

	var (
		items   []Item
		errs    ItemErrors
		cursor  string
		lineNum int
	)
	for page := 0; page < exportMaxPages; page++ {
		if err := ctx.Err(); err != nil {
			return items, errs, err
		}
		pageItems, next, err := fetchExportPage(ctx, client, opts, cursor, pageSize)
		if err != nil {
			return items, errs, err
		}
		for _, raw := range pageItems {
			lineNum++
			item, ierr := parseItem(lineNum, string(raw), "")
			if ierr != nil {
				errs = append(errs, *ierr)
				continue
			}
			items = append(items, *item)
		}
		if next == "" {
			return items, errs, nil
		}
		if next == cursor {
			return items, errs, fmt.Errorf("export: cursor did not advance")
		}
		cursor = next
	}
	return items, errs, fmt.Errorf("export: more than %d pages", exportMaxPages)
}

// fetchExportPage requests one page and returns its items and the next cursor.
func fetchExportPage(ctx context.Context, client *http.Client, opts RunOptions, cursor string, limit int) ([]json.RawMessage, string, error) {
	u, err := url.Parse(opts.ExportURL)
	if err != nil {
		return nil, "", fmt.Errorf("export: parse url: %w", err)
	}
	q := u.Query()
	q.Set("limit", fmt.Sprint(limit))
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if !opts.Since.IsZero() {
		q.Set("since", opts.Since.UTC().Format(time.RFC3339))
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("export: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+opts.Token)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("export: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, "", fmt.Errorf("export: server refused the token (status %d)", resp.StatusCode)
	case resp.StatusCode == http.StatusTooManyRequests, resp.StatusCode >= 500:
		return nil, "", fmt.Errorf("export: transient failure (status %d)", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return nil, "", fmt.Errorf("export: status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, exportPageBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("export: read page: %w", err)
	}
	if len(raw) > exportPageBytes {
		return nil, "", fmt.Errorf("export: page exceeds %d bytes", exportPageBytes)
	}

	var page exportPage
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&page); err != nil {
		return nil, "", fmt.Errorf("export: decode page: %w", err)
	}
	next := ""
	if page.NextCursor != nil {
		next = strings.TrimSpace(*page.NextCursor)
	}
	return page.Items, next, nil
}
