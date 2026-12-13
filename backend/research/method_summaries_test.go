package research

import (
	"testing"

	"github.com/commoddity/tributary/backend/skills"
)

func TestMethodSummariesCarryTheDeclaration(t *testing.T) {
	catalog, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Methods:     &catalog,
		MethodNames: []string{"compare-sources", "build-a-timeline", "literature-review"},
	}
	byName := map[string]map[string]any{}
	for _, entry := range svc.MethodSummaries() {
		name, _ := entry["name"].(string)
		byName[name] = entry
	}
	if byName["compare-sources"]["works_mode"] != skills.WorksFilter {
		t.Fatalf("compare-sources works_mode = %v, want filter", byName["compare-sources"]["works_mode"])
	}
	if byName["compare-sources"]["requirement"] == "" {
		t.Fatal("compare-sources carries no requirement line")
	}
	if byName["build-a-timeline"]["requirement"] == "" {
		t.Fatal("build-a-timeline carries no requirement line")
	}
	if byName["literature-review"]["requirement"] != nil {
		t.Fatalf("literature-review acquired a requirement: %v", byName["literature-review"]["requirement"])
	}
	if byName["literature-review"]["works_mode"] != skills.WorksAdd {
		t.Fatalf("literature-review works_mode = %v, want add", byName["literature-review"]["works_mode"])
	}
}

func TestOnlyTheTimelineAsksForADateControl(t *testing.T) {
	catalog, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Methods:     &catalog,
		MethodNames: []string{"compare-sources", "build-a-timeline", "literature-review"},
	}
	byName := map[string]map[string]any{}
	for _, entry := range svc.MethodSummaries() {
		name, _ := entry["name"].(string)
		byName[name] = entry
	}
	if byName["build-a-timeline"]["needs_range"] != true {
		t.Fatalf("build-a-timeline needs_range = %v, want true", byName["build-a-timeline"]["needs_range"])
	}
	for _, name := range []string{"compare-sources", "literature-review"} {
		if _, ok := byName[name]["needs_range"]; ok {
			t.Fatalf("%s claims a date control it does not read", name)
		}
	}
}

func TestMethodRequirementsMatchTheShippedDeclarations(t *testing.T) {
	catalog, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{Methods: &catalog, MethodNames: []string{"compare-sources", "literature-review"}}
	got := svc.MethodRequirements()
	if got["compare-sources"].MinWorks != 2 {
		t.Fatalf("compare-sources MinWorks = %d, want 2", got["compare-sources"].MinWorks)
	}
	if _, ok := got["literature-review"]; ok {
		t.Fatal("literature-review appeared in the requirement map despite declaring nothing")
	}
}
