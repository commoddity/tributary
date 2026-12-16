package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEvalIngest_smoke(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Execute([]string{"eval", "ingest"}, &out, &errb); code != 2 {
		t.Fatalf("missing manifest code = %d, want 2", code)
	}
	if !strings.Contains(errb.String(), "--manifest") {
		t.Fatalf("stderr = %q", errb.String())
	}
}

func TestEvalIngest_surveyManifest(t *testing.T) {
	dir := t.TempDir()
	manifest := filepath.Join(dir, "manifest.jsonl")
	raw, err := os.ReadFile(mustFixtureEPUB(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "book.epub"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	line := `{"file":"book.epub","kind":"book","title":"Orchard Book","external_id":"fx-1","canonical_url":"https://example.invalid/orchard.epub","source":{"name":"Neutral Press"}}` + "\n"
	if err := os.WriteFile(manifest, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "out")
	var out, errb bytes.Buffer
	code := Execute([]string{"eval", "ingest", "--manifest", manifest, "--out", outDir, "--json"}, &out, &errb)
	if code != 0 {
		t.Fatalf("code = %d, want 0 (nav titles name both sections), stderr = %s", code, errb.String())
	}
	var card struct {
		Works []struct {
			Title string `json:"title"`
			Score struct {
				Sections  int `json:"sections"`
				BarePaths int `json:"bare_paths"`
			} `json:"score"`
		} `json:"works"`
	}
	if err := json.Unmarshal(out.Bytes(), &card); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if len(card.Works) != 1 || card.Works[0].Score.Sections != 2 || card.Works[0].Score.BarePaths != 0 {
		t.Fatalf("card = %+v", card)
	}
	if _, err := os.Stat(filepath.Join(outDir, "scorecard.json")); err != nil {
		t.Fatalf("scorecard not written: %v", err)
	}
}

func mustFixtureEPUB(t *testing.T) string {
	t.Helper()
	matched, err := filepath.Glob(filepath.Join("..", "corpus", "testdata", "epubs", "nav-titles.epub"))
	if err != nil || len(matched) == 0 {
		t.Fatalf("fixture epub not found: %v", err)
	}
	abs, err := filepath.Abs(matched[0])
	if err != nil {
		t.Fatal(err)
	}
	return abs
}
