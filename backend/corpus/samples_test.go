package corpus_test

import (
	"bufio"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"golang.org/x/text/language"
)

const maxDocBytes = 10_000_000
const maxSamplesBytes = 4_000_000

var wantFiles = map[string]struct {
	sections int
	segments int
}{
	"books/pg-7166.json":                           {12, 0},
	"books/pg-6737.json":                           {63, 0},
	"books/pg-549.json":                            {42, 0},
	"articles/pg-6885.json":                        {5, 0},
	"articles/pg-35899.json":                       {1, 0},
	"articles/pg-40766.json":                       {4, 0},
	"articles/pg-6842.json":                        {9, 0},
	"articles/pg-21040-attendants-confession.json": {1, 0},
	"articles/pg-21040-fortune-teller.json":        {1, 0},
	"articles/pg-21040-life.json":                  {1, 0},
	"articles/pg-21040-vengeance-of-felix.json":    {1, 0},
	"articles/pg-21040-pigeons.json":               {1, 0},
	"articles/pg-21040-aunt-zezes-tears.json":      {1, 0},
	"audio/pg-23901-raven.json":                    {segments: 3},
	"video/nasa-apollo11-one-small-step.json":      {segments: 2},
}

var forbiddenSuffix = []string{".mp3", ".flac", ".wav", ".ogg", ".mp4"}

func TestSampleCorpus(t *testing.T) {
	root := filepath.Join("..", "..", "samples")
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("samples dir: %v", err)
	}

	var found []string
	var totalBytes int64
	chunkCfg := chunk.Config{MaxTokens: 400, Window: 90 * time.Second}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		name := d.Name()
		for _, suf := range forbiddenSuffix {
			if strings.HasSuffix(strings.ToLower(name), suf) {
				t.Errorf("forbidden audio suffix %s", path)
			}
		}
		if !strings.HasSuffix(name, ".json") {
			info, err := d.Info()
			if err != nil {
				return err
			}
			totalBytes += info.Size()
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		found = append(found, rel)

		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		totalBytes += int64(len(raw))

		if strings.Contains(strings.ToLower(string(raw)), "project gutenberg") {
			t.Errorf("%s: JSON must not contain project gutenberg", rel)
		}

		want, ok := wantFiles[rel]
		if !ok {
			t.Errorf("unexpected sample JSON %s", rel)
			return nil
		}

		doc, verr := contract.Validate(raw, maxDocBytes)
		if verr != nil {
			t.Errorf("%s: Validate: %v", rel, verr)
			return nil
		}
		if doc.Provider != "sample" {
			t.Errorf("%s: provider = %q, want sample", rel, doc.Provider)
		}
		stem := strings.TrimSuffix(filepath.Base(rel), ".json")
		if doc.ExternalID != stem {
			t.Errorf("%s: external_id = %q, want %q", rel, doc.ExternalID, stem)
		}
		if doc.Language == nil {
			t.Fatalf("%s: missing language", rel)
		}
		tag, err := language.Parse(*doc.Language)
		if err != nil {
			t.Fatalf("%s: language parse: %v", rel, err)
		}
		if tag != language.English {
			t.Fatalf("%s: language = %q, want canonical en", rel, tag)
		}
		if want.segments > 0 {
			if doc.Sections != nil {
				t.Errorf("%s: sections must be absent", rel)
			}
			if len(doc.Segments) != want.segments {
				t.Errorf("%s: segments = %d, want %d", rel, len(doc.Segments), want.segments)
			}
			if bytes.Contains(raw, []byte(`"words"`)) {
				t.Errorf("%s: JSON must not contain words", rel)
			}
		} else {
			if doc.Segments != nil {
				t.Errorf("%s: must not use segments", rel)
			}
			if len(doc.Sections) != want.sections {
				t.Errorf("%s: sections = %d, want %d", rel, len(doc.Sections), want.sections)
			}
		}

		norm := contract.Normalize(doc)
		chunks, err := chunk.Split(norm, chunkCfg)
		if err != nil {
			t.Errorf("%s: chunk.Split: %v", rel, err)
			return nil
		}
		if len(chunks) < 1 {
			t.Errorf("%s: want at least one chunk", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	slices.Sort(found)
	wantPaths := make([]string, 0, len(wantFiles))
	for p := range wantFiles {
		wantPaths = append(wantPaths, p)
	}
	slices.Sort(wantPaths)
	if !slices.Equal(found, wantPaths) {
		t.Fatalf("sample JSON set:\n got  %v\n want %v", found, wantPaths)
	}
	if totalBytes > maxSamplesBytes {
		t.Fatalf("samples/ total bytes %d exceed cap %d", totalBytes, maxSamplesBytes)
	}

	provPath := filepath.Join(root, "PROVENANCE.md")
	provRows, err := provenanceFiles(provPath)
	if err != nil {
		t.Fatalf("PROVENANCE.md: %v", err)
	}
	slices.Sort(provRows)
	if !slices.Equal(provRows, wantPaths) {
		t.Fatalf("PROVENANCE File column:\n got  %v\n want %v", provRows, wantPaths)
	}
}

func provenanceFiles(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	var files []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "|") || strings.Contains(line, "---") {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 3 {
			continue
		}
		col := strings.TrimSpace(parts[1])
		if col == "File" || col == "" {
			continue
		}
		if strings.HasSuffix(col, ".json") {
			files = append(files, col)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

func TestProvenanceTablePresent(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "samples", "PROVENANCE.md"))
	if err != nil {
		t.Fatalf("read PROVENANCE: %v", err)
	}
	if !bytes.Contains(raw, []byte("| File |")) {
		t.Fatal("PROVENANCE.md missing File column header")
	}
	if n := strings.Count(string(raw), "gutenberg.org"); n < len(wantFiles) {
		t.Fatalf("PROVENANCE source URLs: got %d gutenberg.org refs, want at least %d", n, len(wantFiles))
	}
}
