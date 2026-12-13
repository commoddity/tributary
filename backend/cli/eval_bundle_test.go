package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/commoddity/tributary/backend/research"
)

func TestWriteBundleLandsAtTheQuestionID(t *testing.T) {
	outDir := t.TempDir()
	d := evalRetrievalDeps{outDir: outDir}

	d.writeBundle("colonial-extraction-mechanisms", research.Bundle{
		Meta: research.BundleMeta{Version: "1", Conversation: "abc"},
	})

	raw, err := os.ReadFile(filepath.Join(outDir, "bundles", "colonial-extraction-mechanisms.json"))
	if err != nil {
		t.Fatalf("bundle not written: %v", err)
	}
	var got research.Bundle
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("bundle is not json: %v", err)
	}
	if got.Meta.Conversation != "abc" {
		t.Fatalf("bundle carried %+v", got.Meta)
	}
}
