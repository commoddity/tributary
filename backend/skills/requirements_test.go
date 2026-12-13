package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRaw(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMethodRequirementDeclaration(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantWorks int
		wantRange bool
		wantMode  string
		wantErr   string
	}{
		{
			name: "no declaration requires nothing",
			body: "---\nname: plain\ndescription: d\nwhen_to_use: w\n---\nBody.\n",
		},
		{
			name: "min works with a message",
			body: "---\nname: compared\ndescription: d\nwhen_to_use: w\nworks: filter\n" +
				"requires:\n  min_works: 2\n  message: name at least two works\n---\nBody.\n",
			wantWorks: 2, wantMode: "filter",
		},
		{
			name: "a stated range",
			body: "---\nname: ordered\ndescription: d\nwhen_to_use: w\n" +
				"requires:\n  stated_range: true\n  message: choose a period or all time\n---\nBody.\n",
			wantRange: true,
		},
		{
			name:     "works add",
			body:     "---\nname: survey\ndescription: d\nwhen_to_use: w\nworks: add\n---\nBody.\n",
			wantMode: "add",
		},
		{
			name: "an unknown requirement kind",
			body: "---\nname: bad\ndescription: d\nwhen_to_use: w\n" +
				"requires:\n  min_citations: 3\n---\nBody.\n",
			wantErr: "min_citations",
		},
		{
			name:    "an unknown works mode",
			body:    "---\nname: bad2\ndescription: d\nwhen_to_use: w\nworks: sometimes\n---\nBody.\n",
			wantErr: "sometimes",
		},
		{
			name: "a requirement with no message",
			body: "---\nname: bad3\ndescription: d\nwhen_to_use: w\n" +
				"requires:\n  min_works: 2\n---\nBody.\n",
			wantErr: "message",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeRaw(t, dir, "m.md", tt.body)
			cat, err := Load([]string{dir})
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("want an error naming %q, got %v", tt.wantErr, err)
				}
				if !strings.Contains(err.Error(), "m.md") {
					t.Fatalf("the error does not name the file: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			got, err := cat.Get(methodName(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			if got.Requires.MinWorks != tt.wantWorks {
				t.Fatalf("MinWorks = %d, want %d", got.Requires.MinWorks, tt.wantWorks)
			}
			if got.Requires.StatedRange != tt.wantRange {
				t.Fatalf("StatedRange = %v, want %v", got.Requires.StatedRange, tt.wantRange)
			}
			if got.WorksMode != tt.wantMode {
				t.Fatalf("WorksMode = %q, want %q", got.WorksMode, tt.wantMode)
			}
		})
	}
}

func methodName(body string) string {
	for _, line := range strings.Split(body, "\n") {
		if after, ok := strings.CutPrefix(line, "name: "); ok {
			return strings.TrimSpace(after)
		}
	}
	return ""
}

func TestShippedMethodsDeclareWhatTheyNeed(t *testing.T) {
	cat, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	compared, err := cat.Get("compare-sources")
	if err != nil {
		t.Fatal(err)
	}
	if compared.Requires.MinWorks < 2 {
		t.Fatalf("compare-sources requires %d works, want at least 2", compared.Requires.MinWorks)
	}
	if compared.Requires.Message == "" {
		t.Fatal("compare-sources declares a requirement with no message")
	}
	if compared.WorksMode != WorksFilter {
		t.Fatalf("compare-sources works mode = %q, want filter", compared.WorksMode)
	}
	timeline, err := cat.Get("build-a-timeline")
	if err != nil {
		t.Fatal(err)
	}
	if !timeline.Requires.StatedRange {
		t.Fatal("build-a-timeline does not require a stated range")
	}
	survey, err := cat.Get("literature-review")
	if err != nil {
		t.Fatal(err)
	}
	if survey.Requires.MinWorks != 0 || survey.Requires.StatedRange {
		t.Fatalf("literature-review acquired a requirement: %+v", survey.Requires)
	}
}
