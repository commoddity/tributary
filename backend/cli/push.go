package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/config"
)

func pushCmd(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("push", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	configFlag := fl.String("config", "", "config file")
	urlFlag := fl.String("url", "http://127.0.0.1:8080", "ingest API base URL")
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, pushUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: push flags: %v\n", err)
		return 2
	}
	if fl.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "tributary: push requires exactly one path")
		return 2
	}
	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	source, srcErr := pushTokenSource(cfg)
	if srcErr != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", srcErr)
		return 1
	}
	if cfg.PushToken == "" && source == nil {
		_, _ = fmt.Fprintln(stderr, "tributary: push token is not configured")
		return 1
	}
	base, err := parsePushURL(*urlFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: push: url must be absolute http or https")
		return 2
	}
	docs, err := loadPushDocuments(fl.Arg(0), cfg.MaxDocumentBytes)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: push: %v\n", err)
		return 1
	}
	markOversize(docs, cfg.MaxDocumentBytes)
	ctx := context.Background()
	client := &http.Client{}
	ok := true
	for _, d := range docs {
		if d.local {
			line, _ := json.Marshal(map[string]string{"status": d.status, "reason": d.reason})
			_, _ = fmt.Fprintln(stdout, string(line))
			ok = false
			continue
		}
	}
	for _, batch := range packBatches(docs, cfg.MaxDocuments, cfg.MaxRequestBytes) {
		token := cfg.PushToken
		if source != nil {
			minted, terr := source.Token(ctx)
			if terr != nil {
				_, _ = fmt.Fprintf(stderr, "tributary: push: %v\n", terr)
				return 1
			}
			token = minted
		}
		code, lines, batchOK, err := pushBatch(ctx, client, base, token, batch)
		for _, line := range lines {
			_, _ = fmt.Fprintln(stdout, line)
		}
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: push: request failed\n")
			ok = false
		}
		if code != http.StatusOK || !batchOK {
			ok = false
		}
	}
	if !ok {
		return 1
	}
	return 0
}

type pushDoc struct {
	raw    []byte
	local  bool
	status string
	reason string
}

func markOversize(docs []pushDoc, maxDoc int) {
	for i := range docs {
		if len(docs[i].raw) > maxDoc {
			docs[i].local = true
			docs[i].status = "rejected"
			docs[i].reason = "too_large"
		}
	}
}

func parsePushURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("invalid url")
	}
	return strings.TrimSuffix(u.String(), "/"), nil
}

func loadPushDocuments(path string, maxDoc int) ([]pushDoc, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		var paths []string
		err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && strings.HasPrefix(d.Name(), ".") && p != path {
				return filepath.SkipDir
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".json") {
				paths = append(paths, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		sort.Strings(paths)
		var out []pushDoc
		for _, p := range paths {
			raw, err := os.ReadFile(p)
			if err != nil {
				return nil, err
			}
			out = append(out, pushDoc{raw: raw})
		}
		return out, nil
	}
	if strings.HasSuffix(path, ".json") {
		raw, err := os.ReadFile(path)
		return []pushDoc{{raw: raw}}, err
	}
	if strings.HasSuffix(path, ".jsonl") {
		return loadJSONL(path, maxDoc)
	}
	return nil, fmt.Errorf("path must be a directory, .json, or .jsonl file")
}

func loadJSONL(path string, maxDoc int) ([]pushDoc, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	buf := make([]byte, 0, maxDoc+1)
	sc.Buffer(buf, maxDoc+1)
	var out []pushDoc
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		out = append(out, pushDoc{raw: append([]byte(nil), line...)})
	}
	return out, sc.Err()
}

func packBatches(docs []pushDoc, maxDocs, maxBytes int) [][]pushDoc {
	var batches [][]pushDoc
	var cur []pushDoc
	curBytes := len(`{"documents":[]}`)
	for _, d := range docs {
		if d.local {
			continue
		}
		need := len(d.raw) + 1
		if len(cur) >= maxDocs || (len(cur) > 0 && curBytes+need > maxBytes) {
			batches = append(batches, cur)
			cur = nil
			curBytes = len(`{"documents":[]}`)
		}
		cur = append(cur, d)
		curBytes += need
	}
	if len(cur) > 0 {
		batches = append(batches, cur)
	}
	return batches
}

func pushBatch(ctx context.Context, client *http.Client, base, token string, batch []pushDoc) (int, []string, bool, error) {
	var wrap struct {
		Documents []json.RawMessage `json:"documents"`
	}
	for _, d := range batch {
		wrap.Documents = append(wrap.Documents, d.raw)
	}
	body, err := json.Marshal(wrap)
	if err != nil {
		return 0, nil, false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, base+"/v1/documents", bytes.NewReader(body))
	if err != nil {
		return 0, nil, false, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, false, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var lines []string
	allOK := true
	if resp.StatusCode == http.StatusOK {
		var res struct {
			Documents []json.RawMessage `json:"documents"`
		}
		if json.Unmarshal(raw, &res) == nil {
			for _, doc := range res.Documents {
				lines = append(lines, string(doc))
				var d struct {
					Status  string `json:"status"`
					Reasons []struct {
						Code string `json:"code"`
					} `json:"reasons"`
				}
				if json.Unmarshal(doc, &d) == nil {
					if d.Status == "rejected" {
						allOK = false
					}
					for _, r := range d.Reasons {
						if r.Code == "embed_failed" {
							allOK = false
						}
					}
				}
			}
		}
	} else {
		allOK = false
	}
	return resp.StatusCode, lines, allOK, nil
}

const pushUsage = `Usage: tributary push [--config PATH] [--url URL] <dir|file.json|file.jsonl>

  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --url URL         ingest API base URL (default http://127.0.0.1:8080)
`
