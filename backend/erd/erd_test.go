package erd

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDirReadsMigrations(t *testing.T) {
	model, err := ParseDir(filepath.Join("..", "database", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Tables) == 0 {
		t.Fatal("expected at least one table")
	}
	if len(model.Relations) == 0 {
		t.Fatal("expected foreign-key relations; From must be the table name, not the column")
	}
	byName := map[string]Table{}
	for _, table := range model.Tables {
		byName[table.Name] = table
	}
	if _, ok := byName["documents"]; !ok {
		t.Fatal("documents table missing")
	}
	for _, relation := range model.Relations {
		if _, ok := byName[relation.From]; !ok {
			t.Fatalf("relation From %q is not a table", relation.From)
		}
		if _, ok := byName[relation.To]; !ok {
			t.Fatalf("relation To %q is not a table", relation.To)
		}
	}
	mermaid := model.Mermaid()
	if !strings.HasPrefix(mermaid, "erDiagram\n") {
		t.Fatalf("mermaid should start with erDiagram, got %q", mermaid[:min(40, len(mermaid))])
	}
	if !strings.Contains(mermaid, "documents {") {
		t.Fatal("mermaid missing documents entity")
	}
	if strings.Contains(mermaid, " PK FK") {
		t.Fatal("Mermaid rejects adjacent key markers; emit PK, FK with a comma")
	}
	if !strings.Contains(mermaid, " PK, FK") {
		t.Fatal("expected at least one composite PK, FK column")
	}
}

func TestMermaidKeyMarkers(t *testing.T) {
	model := Model{Tables: []Table{{
		Name: "t",
		Columns: []Column{
			{Name: "id", Type: "uuid", PK: true},
			{Name: "parent_id", Type: "uuid", References: "t"},
			{Name: "both", Type: "uuid", PK: true, References: "t"},
		},
	}}}
	got := model.Mermaid()
	for _, want := range []string{
		"string id PK\n",
		"string parent_id FK\n",
		"string both PK, FK\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestReplaceBlockRoundTrip(t *testing.T) {
	src := "before\n" + MarkerBegin + "\nold\n" + MarkerEnd + "\nafter\n"
	next, ok := replaceBlock(src, "```mermaid\nerDiagram\n```\n")
	if !ok {
		t.Fatal("expected markers")
	}
	got, ok := extractBlock(next)
	if !ok {
		t.Fatal("extract failed")
	}
	if got != "```mermaid\nerDiagram\n```" {
		t.Fatalf("got %q", got)
	}
	if !strings.HasPrefix(next, "before\n") || !strings.HasSuffix(next, "after\n") {
		t.Fatalf("surrounding prose changed: %q", next)
	}
}

// TestApplyReadsEveryAlterClause is the regression for a silent schema gap.
//
// The parser used to read only the first `ADD COLUMN` of an `ALTER TABLE`, and
// `erd --check` could not catch it: the host document was regenerated from the same wrong
// model, so the two always agreed. Measured on migration `00003`, thirteen clauses in two
// statements produced two columns, and eighteen columns were missing from the published
// diagram.
func TestApplyReadsEveryAlterClause(t *testing.T) {
	var m Model
	src := `
CREATE TABLE t (id uuid PRIMARY KEY);
ALTER TABLE t
  ADD COLUMN a text,
  ADD COLUMN b text[] NOT NULL DEFAULT '{}',
  ADD COLUMN c timestamptz REFERENCES u (id);
`
	if err := m.apply(src); err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, column := range m.Tables[0].Columns {
		names[column.Name] = true
	}
	for _, want := range []string{"id", "a", "b", "c"} {
		if !names[want] {
			t.Fatalf("column %q was dropped; got %v", want, names)
		}
	}
	// A clause with parentheses in it must not be split on its inner comma.
	var m2 Model
	if err := m2.apply(`
CREATE TABLE t (id bigint PRIMARY KEY);
CREATE TABLE u (id bigint PRIMARY KEY);
ALTER TABLE t
  ADD COLUMN u_id bigint,
  ADD CONSTRAINT t_u_fkey FOREIGN KEY (u_id) REFERENCES u (id);
`); err != nil {
		t.Fatal(err)
	}
	if len(m2.Relations) != 1 || m2.Relations[0].To != "u" {
		t.Fatalf("relations = %#v", m2.Relations)
	}
}

func TestParseCreateTableRelationUsesTableName(t *testing.T) {
	table, relations := parseCreateTable("chunks", `
		id uuid PRIMARY KEY,
		document_id uuid NOT NULL REFERENCES documents(id),
		body text NOT NULL
	`)
	if table.Name != "chunks" {
		t.Fatalf("table name %q", table.Name)
	}
	if len(relations) != 1 || relations[0].From != "chunks" || relations[0].To != "documents" {
		t.Fatalf("relations = %#v", relations)
	}
}
