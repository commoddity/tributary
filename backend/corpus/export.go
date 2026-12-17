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
	exportMaxPages  = 10_000
	exportPageBytes = 8 << 20
)

// walkExportResult is what a walk produced, including where it stopped.
type walkExportResult struct {
	Items  []Item
	Errors ItemErrors
	// NextCursor is where the next batch resumes. Empty means the walk reached
	// the end of the export.
	NextCursor string
	// Truncated reports that the walk stopped because of MaxItems rather than
	// the end of the export.
	Truncated bool
}

func walkExport(ctx context.Context, opts RunOptions) (walkExportResult, error) {
	var out walkExportResult
	if opts.ExportURL == "" {
		return out, fmt.Errorf("export: no url given")
	}
	if opts.ExportToken == "" {
		return out, fmt.Errorf("export: no token configured")
	}

	cursor := opts.ResumeCursor
	if opts.ExternalID != "" {
		cursor = ""
	}
	lineNum := 0
	for page := 0; page < exportMaxPages; page++ {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		size := exportPageSize
		if opts.ExportPageSize > 0 {
			size = opts.ExportPageSize
		}
		if opts.MaxItems > 0 {
			if remaining := opts.MaxItems - len(out.Items); remaining < size {
				size = remaining
			}
		}
		if size <= 0 {
			out.NextCursor = cursor
			out.Truncated = true
			return out, nil
		}

		pageItems, next, err := fetchExportPage(ctx, opts, cursor, size)
		if err != nil {
			return out, err
		}
		for _, raw := range pageItems {
			lineNum++
			item, ierr := parseItem(lineNum, string(raw), "")
			if ierr != nil {
				out.Errors = append(out.Errors, *ierr)
				continue
			}
			out.Items = append(out.Items, *item)
		}
		if next == "" {
			return out, nil
		}
		if next == cursor {
			return out, fmt.Errorf("export: cursor did not advance")
		}
		cursor = next
		out.NextCursor = cursor

		if opts.MaxItems > 0 && len(out.Items) >= opts.MaxItems {
			out.Truncated = true
			return out, nil
		}
		if opts.ExternalID != "" {
			return out, nil
		}
	}
	return out, fmt.Errorf("export: more than %d pages", exportMaxPages)
}

// exportURLFor builds one request URL from the filters. It is separate from the
// request so a retry rebuilds the identical URL rather than reusing a body.
func exportURLFor(opts RunOptions, cursor string, limit int) (string, error) {
	u, err := url.Parse(opts.ExportURL)
	if err != nil {
		return "", fmt.Errorf("export: parse url: %w", err)
	}
	q := u.Query()
	q.Set("limit", fmt.Sprint(limit))
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if !opts.Since.IsZero() {
		q.Set("since", opts.Since.UTC().Format(time.RFC3339))
	}
	if !opts.Until.IsZero() {
		q.Set("until", opts.Until.UTC().Format(time.RFC3339))
	}
	if strings.TrimSpace(opts.ExternalID) != "" {
		q.Set("external_id", strings.TrimSpace(opts.ExternalID))
	}
	if opts.Kind != "" {
		q.Set("kind", string(opts.Kind))
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// fetchExportPage requests one page, retrying transient failures.
func fetchExportPage(ctx context.Context, opts RunOptions, cursor string, limit int) ([]json.RawMessage, string, error) {
	target, err := exportURLFor(opts, cursor, limit)
	if err != nil {
		return nil, "", err
	}

	build := func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return nil, fmt.Errorf("export: build request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+opts.ExportToken)
		req.Header.Set("Accept", "application/json")
		return req, nil
	}

	resp, err := retryingDo(ctx, opts.HTTPClient, opts.Retry, build, func(status int) bool {
		return status == http.StatusOK
	})
	if err != nil {
		return nil, "", fmt.Errorf("export: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, "", fmt.Errorf("export: server refused the token (status %d)", resp.StatusCode)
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
