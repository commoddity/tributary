// Package skills loads method documents: Markdown files with YAML front matter
// that tell a research job how to investigate a question.
package skills

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

const maxFileBytes = 64 * 1024

// Summary is what a planner lists. It does not include the procedure.
type Summary struct {
	Name        string
	Description string
	WhenToUse   string
}

// Method is one loaded document. WorksMode is WorksFilter, WorksAdd or empty.
type Method struct {
	Summary
	Body      string
	Glossary  map[string]string
	Requires  Requirements
	WorksMode string
	Sections  Sections
}

// Sections is what one method tells each stage. A method whose body has no
// headings gives the same text to all three, so an operator's existing file keeps
// working and no stage is ever left without an instruction.
type Sections struct {
	Plan     string
	Harvest  string
	Write    string
	Glossary map[string]string
}

// Stage headings a method body may carry.
const (
	HeadingPlan    = "## Plan"
	HeadingHarvest = "## Harvest"
	HeadingWrite   = "## Write"
)

// Works control modes a method may declare: WorksFilter confines the search to
// the chosen works, WorksAdd reads them in addition to the corpus.
const (
	WorksFilter = "filter"
	WorksAdd    = "add"
)

// Requirements is what a method declares a plan must satisfy. Message and
// PeriodMessage are what a reader sees when each is unmet; a method can declare
// both, refused at different moments. Summary replaces the composed list.
type Requirements struct {
	MinWorks      int
	MinPeriods    int
	StatedRange   bool
	Message       string
	PeriodMessage string
	Summary       string
}

// Empty reports whether the method declares nothing.
func (r Requirements) Empty() bool {
	return r.MinWorks <= 0 && r.MinPeriods <= 0 && !r.StatedRange
}

func (r Requirements) needsMessage() bool { return r.MinWorks > 0 || r.StatedRange }

// Catalog is the shipped examples plus any operator files, sorted by name.
type Catalog struct {
	methods  []Method
	embedded int
	operator int
}

//go:embed examples/*.md
var exampleFS embed.FS

type frontMatter struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	WhenToUse   string            `yaml:"when_to_use"`
	Glossary    map[string]string `yaml:"glossary"`
	Works       string            `yaml:"works"`
	Requires    yaml.Node         `yaml:"requires"`
}

type loaded struct {
	method   Method
	path     string
	operator bool
}

// Load reads the embedded examples and then each operator directory.
func Load(dirs []string) (Catalog, error) {
	var items []loaded
	byName := map[string]int{}
	add := func(item loaded) error {
		if i, ok := byName[item.method.Name]; ok {
			prev := items[i]
			if item.operator && !prev.operator {
				items[i] = item
				return nil
			}
			return fmt.Errorf("skills: %s: duplicate name %q also in %s", item.path, item.method.Name, prev.path)
		}
		byName[item.method.Name] = len(items)
		items = append(items, item)
		return nil
	}

	shipped, err := fs.ReadDir(exampleFS, "examples")
	if err != nil {
		return Catalog{}, err
	}
	slices.SortFunc(shipped, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	for _, entry := range shipped {
		path := "examples/" + entry.Name()
		raw, err := exampleFS.ReadFile(path)
		if err != nil {
			return Catalog{}, err
		}
		method, err := parseMethod(path, raw)
		if err != nil {
			return Catalog{}, err
		}
		if err := add(loaded{method: method, path: path, operator: false}); err != nil {
			return Catalog{}, err
		}
	}

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return Catalog{}, fmt.Errorf("skills: %w", err)
		}
		slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			raw, err := os.ReadFile(path)
			if err != nil {
				return Catalog{}, fmt.Errorf("skills: %w", err)
			}
			method, err := parseMethod(path, raw)
			if err != nil {
				return Catalog{}, err
			}
			if err := add(loaded{method: method, path: path, operator: true}); err != nil {
				return Catalog{}, err
			}
		}
	}

	slices.SortFunc(items, func(a, b loaded) int { return strings.Compare(a.method.Name, b.method.Name) })
	cat := Catalog{methods: make([]Method, len(items))}
	for i, item := range items {
		cat.methods[i] = item.method
		if item.operator {
			cat.operator++
		} else {
			cat.embedded++
		}
	}
	return cat, nil
}

// List returns planner summaries in name order.
func (c Catalog) List() []Summary {
	out := make([]Summary, len(c.methods))
	for i, m := range c.methods {
		out[i] = m.Summary
	}
	return out
}

// Get returns the full method. An unknown name is ErrNotFound.
func (c Catalog) Get(name string) (Method, error) {
	i, ok := slices.BinarySearchFunc(c.methods, name, func(m Method, name string) int {
		return strings.Compare(m.Name, name)
	})
	if !ok {
		return Method{}, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	return c.methods[i], nil
}

// EmbeddedCount is how many catalog methods came from the shipped examples.
func (c Catalog) EmbeddedCount() int { return c.embedded }

// OperatorCount is how many catalog methods came from operator directories.
func (c Catalog) OperatorCount() int { return c.operator }

// LogLoaded writes the startup count. It does not write names, paths, or bodies.
func LogLoaded(log *slog.Logger, c Catalog) {
	log.Info("methods_loaded", "outcome", "loaded", "embedded", c.embedded, "operator", c.operator)
}

func parseMethod(path string, raw []byte) (Method, error) {
	if len(raw) > maxFileBytes {
		return Method{}, fmt.Errorf("skills: %s: file exceeds 64KiB", path)
	}
	meta, body, err := splitFront(raw)
	if err != nil {
		return Method{}, fmt.Errorf("skills: %s: front matter: %w", path, err)
	}
	if strings.TrimSpace(string(body)) == "" {
		return Method{}, fmt.Errorf("skills: %s: body is empty", path)
	}
	fm, err := decodeFront(path, meta)
	if err != nil {
		return Method{}, err
	}
	requires, err := decodeRequires(path, fm.Requires)
	if err != nil {
		return Method{}, err
	}
	works, err := decodeWorks(path, fm.Works)
	if err != nil {
		return Method{}, err
	}
	method := Method{
		Summary: Summary{
			Name:        strings.TrimSpace(fm.Name),
			Description: strings.TrimSpace(fm.Description),
			WhenToUse:   strings.TrimSpace(fm.WhenToUse),
		},
		Body:      strings.TrimSpace(string(body)),
		Glossary:  fm.Glossary,
		Requires:  requires,
		WorksMode: works,
		Sections:  sectionsOf(string(body)),
	}
	if err := checkField(path, "name", method.Name, 200); err != nil {
		return Method{}, err
	}
	if err := checkField(path, "description", method.Description, 500); err != nil {
		return Method{}, err
	}
	if err := checkField(path, "when_to_use", method.WhenToUse, 500); err != nil {
		return Method{}, err
	}
	return method, nil
}

func decodeFront(path string, meta []byte) (frontMatter, error) {
	var root yaml.Node
	if err := yaml.Load(meta, &root, yaml.WithUniqueKeys()); err != nil {
		return frontMatter{}, fmt.Errorf("skills: %s: front matter: %w", path, err)
	}
	node := &root
	if node.Kind == yaml.DocumentNode && len(node.Content) == 1 {
		node = node.Content[0]
	}
	if node.Kind != yaml.MappingNode {
		return frontMatter{}, fmt.Errorf("skills: %s: front matter: must be a mapping", path)
	}
	allowed := map[string]bool{"name": true, "description": true, "when_to_use": true, "glossary": true, "works": true, "requires": true}
	for i := 0; i+1 < len(node.Content); i += 2 {
		key := node.Content[i].Value
		if !allowed[key] {
			return frontMatter{}, fmt.Errorf("skills: %s: front matter: unknown key %q", path, key)
		}
		if key == "glossary" && node.Content[i+1].Kind != yaml.MappingNode {
			return frontMatter{}, fmt.Errorf("skills: %s: glossary must be a mapping", path)
		}
	}
	var fm frontMatter
	if err := node.Decode(&fm); err != nil {
		return frontMatter{}, fmt.Errorf("skills: %s: front matter: %w", path, err)
	}
	for term, sense := range fm.Glossary {
		if strings.TrimSpace(term) == "" || strings.TrimSpace(sense) == "" {
			return frontMatter{}, fmt.Errorf("skills: %s: glossary has an empty term or sense", path)
		}
	}
	return fm, nil
}

func decodeWorks(path, mode string) (string, error) {
	switch trimmed := strings.TrimSpace(mode); trimmed {
	case "", WorksFilter, WorksAdd:
		return trimmed, nil
	default:
		return "", fmt.Errorf("skills: %s: front matter: unknown works mode %q", path, trimmed)
	}
}

func decodeRequires(path string, node yaml.Node) (Requirements, error) {
	if node.Kind == 0 {
		return Requirements{}, nil
	}
	if node.Kind != yaml.MappingNode {
		return Requirements{}, fmt.Errorf("skills: %s: requires must be a mapping", path)
	}
	var out Requirements
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i].Value, node.Content[i+1]
		switch key {
		case "min_works":
			var n int
			if err := value.Decode(&n); err != nil || n < 1 {
				return Requirements{}, fmt.Errorf("skills: %s: requires.min_works must be a positive integer", path)
			}
			out.MinWorks = n
		case "min_periods":
			var n int
			if err := value.Decode(&n); err != nil || n < 2 {
				return Requirements{}, fmt.Errorf("skills: %s: requires.min_periods must be an integer of at least 2", path)
			}
			out.MinPeriods = n
		case "periods_message":
			var s string
			if err := value.Decode(&s); err != nil {
				return Requirements{}, fmt.Errorf("skills: %s: requires.periods_message must be a string", path)
			}
			out.PeriodMessage = strings.TrimSpace(s)
		case "stated_range":
			var b bool
			if err := value.Decode(&b); err != nil {
				return Requirements{}, fmt.Errorf("skills: %s: requires.stated_range must be a boolean", path)
			}
			out.StatedRange = b
		case "message":
			var s string
			if err := value.Decode(&s); err != nil {
				return Requirements{}, fmt.Errorf("skills: %s: requires.message must be a string", path)
			}
			out.Message = strings.TrimSpace(s)
		case "summary":
			var s string
			if err := value.Decode(&s); err != nil {
				return Requirements{}, fmt.Errorf("skills: %s: requires.summary must be a string", path)
			}
			out.Summary = strings.TrimSpace(s)
		default:
			return Requirements{}, fmt.Errorf("skills: %s: requires: unknown key %q", path, key)
		}
	}
	if out.needsMessage() && out.Message == "" {
		return Requirements{}, fmt.Errorf("skills: %s: requires declares a requirement with no message", path)
	}
	if out.MinPeriods > 0 && out.PeriodMessage == "" {
		return Requirements{}, fmt.Errorf("skills: %s: requires.min_periods has no periods_message", path)
	}
	if strings.Contains(out.Message, ":") || strings.Contains(out.PeriodMessage, ":") {
		return Requirements{}, fmt.Errorf("skills: %s: a requirement message must not contain a colon", path)
	}
	return out, nil
}

func sectionsOf(body string) Sections {
	trimmed := strings.TrimSpace(body)
	type marker struct {
		heading string
		at      int
	}
	var found []marker
	for _, heading := range []string{HeadingPlan, HeadingHarvest, HeadingWrite} {
		if at := headingIndex(trimmed, heading); at >= 0 {
			found = append(found, marker{heading: heading, at: at})
		}
	}
	if len(found) == 0 {
		return Sections{Plan: trimmed, Harvest: trimmed, Write: trimmed}
	}
	slices.SortFunc(found, func(a, b marker) int { return a.at - b.at })
	out := Sections{}
	for i, m := range found {
		from := m.at + len(m.heading)
		to := len(trimmed)
		if i+1 < len(found) {
			to = found[i+1].at
		}
		text := strings.TrimSpace(trimmed[from:to])
		switch m.heading {
		case HeadingPlan:
			out.Plan = text
		case HeadingHarvest:
			out.Harvest = text
		case HeadingWrite:
			out.Write = text
		}
	}
	if out.Plan == "" {
		out.Plan = trimmed
	}
	if out.Harvest == "" {
		out.Harvest = trimmed
	}
	if out.Write == "" {
		out.Write = trimmed
	}
	return out
}

func headingIndex(body, heading string) int {
	if at := strings.Index(body, "\n"+heading); at >= 0 {
		return at + 1
	}
	if strings.HasPrefix(body, heading) {
		return 0
	}
	return -1
}

func checkField(path, field, value string, maxRunes int) error {
	if value == "" || strings.ContainsAny(value, "\r\n") || utf8.RuneCountInString(value) > maxRunes {
		return fmt.Errorf("skills: %s: invalid %s", path, field)
	}
	return nil
}

func splitFront(raw []byte) (meta, body []byte, err error) {
	text := string(raw)
	var rest string
	switch {
	case strings.HasPrefix(text, "---\n"):
		rest = text[len("---\n"):]
	case strings.HasPrefix(text, "---\r\n"):
		rest = text[len("---\r\n"):]
	default:
		return nil, nil, errors.New("must start at the first line")
	}
	lines := strings.Split(rest, "\n")
	for i, line := range lines {
		if strings.TrimRight(line, "\r") == "---" {
			return []byte(strings.Join(lines[:i], "\n")), []byte(strings.Join(lines[i+1:], "\n")), nil
		}
	}
	return nil, nil, errors.New("has no closing marker")
}
