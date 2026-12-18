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
		name        string
		body        string
		wantWorks   int
		wantPeriods int
		wantRange   bool
		wantMode    string
		wantSummary string
		wantErr     string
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
			name: "a summary that replaces the composed line",
			body: "---\nname: ordered3\ndescription: d\nwhen_to_use: w\n" +
				"requires:\n  stated_range: true\n  message: choose a period or all time\n" +
				"  summary: Choose a period or all time.\n---\nBody.\n",
			wantRange: true, wantSummary: "Choose a period or all time.",
		},
		{
			name: "a period count with its own sentence",
			body: "---\nname: ordered\ndescription: d\nwhen_to_use: w\n" +
				"requires:\n  min_periods: 2\n  message: choose a period or all time\n" +
				"  periods_message: name at least two periods\n---\nBody.\n",
			wantPeriods: 2,
		},
		{
			name: "a period count alone needs no scope message",
			body: "---\nname: ordered2\ndescription: d\nwhen_to_use: w\n" +
				"requires:\n  min_periods: 2\n  periods_message: name at least two periods\n---\nBody.\n",
			wantPeriods: 2,
		},
		{
			name: "a period count with no sentence of its own",
			body: "---\nname: bad4\ndescription: d\nwhen_to_use: w\n" +
				"requires:\n  min_periods: 2\n  message: choose a period or all time\n---\nBody.\n",
			wantErr: "periods_message",
		},
		{
			name: "a period count of one",
			body: "---\nname: bad5\ndescription: d\nwhen_to_use: w\n" +
				"requires:\n  min_periods: 1\n  message: choose a period or all time\n" +
				"  periods_message: name at least two periods\n---\nBody.\n",
			wantErr: "min_periods",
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
			if got.Requires.MinPeriods != tt.wantPeriods {
				t.Fatalf("MinPeriods = %d, want %d", got.Requires.MinPeriods, tt.wantPeriods)
			}
			if got.Requires.StatedRange != tt.wantRange {
				t.Fatalf("StatedRange = %v, want %v", got.Requires.StatedRange, tt.wantRange)
			}
			if got.WorksMode != tt.wantMode {
				t.Fatalf("WorksMode = %q, want %q", got.WorksMode, tt.wantMode)
			}
			if got.Requires.Summary != tt.wantSummary {
				t.Fatalf("Summary = %q, want %q", got.Requires.Summary, tt.wantSummary)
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
	if timeline.Requires.MinPeriods < 2 {
		t.Fatalf("build-a-timeline requires %d periods, want at least 2", timeline.Requires.MinPeriods)
	}
	if timeline.Requires.PeriodMessage == "" || timeline.Requires.PeriodMessage == timeline.Requires.Message {
		t.Fatal("build-a-timeline's period requirement has no sentence of its own")
	}
	if timeline.Requires.Summary == "" {
		t.Fatal("build-a-timeline composes its requirement line instead of stating it")
	}
	survey, err := cat.Get("literature-review")
	if err != nil {
		t.Fatal(err)
	}
	if survey.Requires.MinWorks != 0 || survey.Requires.StatedRange || survey.Requires.MinPeriods != 0 {
		t.Fatalf("literature-review acquired a requirement: %+v", survey.Requires)
	}
	direct, err := cat.Get("simple-retrieval")
	if err != nil {
		t.Fatal(err)
	}
	if !direct.Requires.Empty() {
		t.Fatalf("simple-retrieval acquired a requirement: %+v", direct.Requires)
	}
	if direct.WorksMode != "" {
		t.Fatalf("simple-retrieval works mode = %q, want no works control", direct.WorksMode)
	}
	if direct.Description == "" || direct.WhenToUse == "" {
		t.Fatalf("simple-retrieval is missing its summary: %+v", direct.Summary)
	}
}
