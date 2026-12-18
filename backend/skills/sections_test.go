package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadOne(t *testing.T, body string) Method {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "m.md")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cat, err := Load([]string{dir})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got, err := cat.Get(methodName(body))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestABodyWithThreeHeadingsYieldsThreeSections(t *testing.T) {
	m := loadOne(t, `---
name: split
description: d
when_to_use: w
---
## Plan
Name the works first.

## Harvest
Look for the disagreement.

## Write
Keep the voices apart.
`)
	if m.Sections.Plan != "Name the works first." {
		t.Fatalf("Plan = %q", m.Sections.Plan)
	}
	if m.Sections.Harvest != "Look for the disagreement." {
		t.Fatalf("Harvest = %q", m.Sections.Harvest)
	}
	if m.Sections.Write != "Keep the voices apart." {
		t.Fatalf("Write = %q", m.Sections.Write)
	}
}

func TestABodyWithNoHeadingIsUsedByEveryStage(t *testing.T) {
	body := "Read the section, then cite it."
	m := loadOne(t, `---
name: plain
description: d
when_to_use: w
---
`+body+"\n")
	for _, got := range []string{m.Sections.Plan, m.Sections.Harvest, m.Sections.Write} {
		if got != body {
			t.Fatalf("a body-only method gave %q, want the whole body %q", got, body)
		}
	}
}

func TestAMissingSectionFallsBackToTheWholeBody(t *testing.T) {
	m := loadOne(t, `---
name: partial
description: d
when_to_use: w
---
## Harvest
Only the harvest was written.
`)
	if m.Sections.Harvest != "Only the harvest was written." {
		t.Fatalf("Harvest = %q", m.Sections.Harvest)
	}
	for _, got := range []string{m.Sections.Plan, m.Sections.Write} {
		if got == "" {
			t.Fatal("a stage was left with no instruction at all")
		}
	}
}

func TestABodyOnlyShippedMethodStillSplits(t *testing.T) {
	cat, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"build-a-timeline", "compare-sources", "literature-review", "simple-retrieval"} {
		m, err := cat.Get(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(m.Sections.Plan) == "" || strings.TrimSpace(m.Sections.Write) == "" {
			t.Fatalf("%s has no plan or write section", name)
		}
	}
}
