package erd

import (
	"fmt"
	"os"
	"strings"
)

// Mermaid renders the model as a Mermaid erDiagram.
func (m Model) Mermaid() string {
	var b strings.Builder
	b.WriteString("erDiagram\n")
	for _, table := range m.Tables {
		fmt.Fprintf(&b, "    %s {\n", table.Name)
		for _, column := range table.Columns {
			b.WriteString("        ")
			b.WriteString(mermaidType(column.Type))
			b.WriteString(" ")
			b.WriteString(column.Name)
			switch {
			case column.PK && column.References != "":
				b.WriteString(" PK, FK")
			case column.PK:
				b.WriteString(" PK")
			case column.References != "":
				b.WriteString(" FK")
			}
			b.WriteString("\n")
		}
		b.WriteString("    }\n")
	}
	for _, relation := range m.Relations {
		fmt.Fprintf(&b, "    %s }o--|| %s : \"\"\n", relation.From, relation.To)
	}
	return b.String()
}

// mermaidType narrows a SQL type to something Mermaid accepts.
func mermaidType(sqlType string) string {
	lower := strings.ToLower(strings.TrimSpace(sqlType))
	if i := strings.IndexByte(lower, '('); i >= 0 {
		lower = lower[:i]
	}
	switch lower {
	case "bigint", "int8", "smallint", "int2", "integer", "int", "int4", "serial", "bigserial":
		return "int"
	case "numeric", "decimal", "real", "float4", "float8", "double precision", "money":
		return "float"
	case "text", "varchar", "character varying", "citext", "uuid", "json", "jsonb",
		"timestamptz", "timestamp", "timestamp with time zone", "date", "time":
		return "string"
	case "boolean", "bool":
		return "boolean"
	default:
		return "string"
	}
}

// WriteBlock replaces the region between the markers in path.
//
// It reports false when the file has no markers, rather than appending them: a file
// that never opted in should be a visible error, not quietly grow a diagram.
func WriteBlock(path, body string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	next, ok := replaceBlock(string(raw), body)
	if !ok {
		return false, nil
	}
	if next == string(raw) {
		return true, nil
	}
	return true, os.WriteFile(path, []byte(next), 0o644)
}

// BlockMatches reports whether path already holds body between its markers.
func BlockMatches(path, body string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	current, ok := extractBlock(string(raw))
	if !ok {
		return false, fmt.Errorf("no %s/%s markers", MarkerBegin, MarkerEnd)
	}
	return current == strings.TrimRight(body, "\n"), nil
}

// replaceBlock returns src with the marked region replaced by body.
func replaceBlock(src, body string) (string, bool) {
	start := strings.Index(src, MarkerBegin)
	end := strings.Index(src, MarkerEnd)
	if start < 0 || end < 0 || end < start {
		return src, false
	}
	indented := indentFor(src[start:])
	var b strings.Builder
	b.WriteString(src[:start])
	b.WriteString(MarkerBegin)
	b.WriteString("\n\n")
	if indented != "" {
		for _, line := range strings.Split(strings.TrimRight(body, "\n"), "\n") {
			b.WriteString(indented)
			b.WriteString(line)
			b.WriteString("\n")
		}
	} else {
		b.WriteString(strings.TrimRight(body, "\n"))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(src[end:])
	return b.String(), true
}

// extractBlock returns the text between the markers, without surrounding blank lines.
func extractBlock(src string) (string, bool) {
	start := strings.Index(src, MarkerBegin)
	end := strings.Index(src, MarkerEnd)
	if start < 0 || end < 0 || end < start {
		return "", false
	}
	inner := src[start+len(MarkerBegin) : end]
	return strings.TrimSpace(inner), true
}

// indentFor returns the indentation of the line the markers sit on.
func indentFor(tail string) string {
	lineStart := strings.LastIndexByte(tail, '\n')
	if lineStart < 0 {
		return ""
	}
	var b strings.Builder
	for _, r := range tail[lineStart+1:] {
		if r != ' ' && r != '\t' {
			break
		}
		b.WriteRune(r)
	}
	return b.String()
}
