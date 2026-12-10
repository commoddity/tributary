// Control sets on disk.
//
// A control is a stored report with one defect in it, and judging the same controls
// before and after a rubric change is the only way to tell whether the change made
// the instrument better or merely different. That requires the controls to be a
// file: byte-stable, re-readable, and never regenerated underneath a measurement.
package evals

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/model"
	"go.yaml.in/yaml/v4"
)

// ControlSet is the file contents of controls.json.
type ControlSet struct {
	SourceReports []string       `json:"source_reports"`
	CreatedAt     string         `json:"created_at"`
	Questions     []Question     `json:"questions"`
	Originals     []Answer       `json:"originals"`
	Items         []Control      `json:"items"`
	Generator     *GeneratorInfo `json:"generator,omitempty"`
}

// GeneratorInfo records what wrote the model-generated controls, so a later reader
// knows whether two control files came from the same rewriter.
type GeneratorInfo struct {
	Provider      string      `json:"provider"`
	Model         string      `json:"model"`
	PromptVersion string      `json:"prompt_version"`
	Usage         model.Usage `json:"usage"`
	CostUSD       float64     `json:"cost_usd"`
}

// ControlSetFile is the file name inside a controls directory.
const ControlSetFile = "controls.json"

// SpotCheckFile is the file name of the sheet a person reviews.
const SpotCheckFile = "spot-check.md"

// ConfirmationsFile is the file name of the yes/no responses.
const ConfirmationsFile = "confirmations.yaml"

// WithinPrivateOut reports whether a path may be written by a controls command.
//
// Generated and broken reports carry corpus text, so they are private material
// wherever the original set came from. Refusing an outside path is the same rule
// OutputDir applies to a run.
func WithinPrivateOut(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	return withinDir(path, PrivateOutDir)
}

// LoadOriginals reads a stored run and returns the answers a control can be built
// from, each paired with its question.
//
// An answer needs a report because the transforms edit report structure, and it
// needs passages because a generated rewrite and the citation layers both read them.
// The question comes from the run's own QuestionSet rather than a file on disk: a
// report is evidence of the rubric it was judged against, and the set may have
// changed since.
func LoadOriginals(path string) ([]Question, []Answer, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("evals: read report: %w", err)
	}
	var rep Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		return nil, nil, fmt.Errorf("evals: parse report %s: %w", path, err)
	}
	byID := make(map[string]Question, len(rep.QuestionSet))
	for _, q := range rep.QuestionSet {
		byID[q.ID] = q
	}
	var questions []Question
	var answers []Answer
	seen := make(map[string]bool, len(rep.QuestionSet))
	for _, a := range rep.allAnswers() {
		if a.Report == nil || a.Err != "" || len(a.Passages) == 0 {
			continue
		}
		q, ok := byID[a.QuestionID]
		if !ok {
			// Without the question the transforms have no rubric and the generated
			// rewrites no subject. Skipping is honest; inventing a question is not.
			continue
		}
		if seen[a.QuestionID] {
			continue
		}
		seen[a.QuestionID] = true
		questions = append(questions, q)
		answers = append(answers, a)
	}
	if len(answers) == 0 {
		return nil, nil, fmt.Errorf(
			"evals: %s holds no answer with both a report and passages to build controls from", path)
	}
	return questions, answers, nil
}

// RenderControlSheet writes spot-check.md and confirmations.yaml from the stored
// controls.json, leaving controls.json itself untouched.
//
// Answers already in confirmations.yaml are carried across, so re-rendering the sheet
// in a new order never costs a person the work they had done.
func RenderControlSheet(dir string) error {
	set, err := ReadControlSet(dir)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, SpotCheckFile), []byte(RenderSpotCheck(set)), 0o644); err != nil {
		return fmt.Errorf("evals: write %s: %w", SpotCheckFile, err)
	}
	// A re-render changes only the order, so every answer still describes the text it
	// was written about and the set on disk is both before and after.
	return writeConfirmations(dir, set, set)
}

// WriteControlSet writes controls.json, spot-check.md and confirmations.yaml.
//
// Existing generated controls are kept exactly as they are: re-running `make` after
// a rubric change must judge the same generated text, or the comparison measures the
// rewriter as well as the judge.
//
// The caller decides whether dir may be written; commands check it with
// WithinPrivateOut. The library takes the directory so a test can use a temp tree.
func WriteControlSet(dir string, set ControlSet) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("evals: create controls dir: %w", err)
	}
	previous, err := ReadControlSet(dir)
	if err == nil {
		set.Items = keepGenerated(set.Items, previous.Items)
	}
	if set.CreatedAt == "" {
		set.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	raw, err := json.MarshalIndent(set, "", "  ")
	if err != nil {
		return fmt.Errorf("evals: encode controls: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ControlSetFile), append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("evals: write %s: %w", ControlSetFile, err)
	}
	if err := os.WriteFile(filepath.Join(dir, SpotCheckFile), []byte(RenderSpotCheck(set)), 0o644); err != nil {
		return fmt.Errorf("evals: write %s: %w", SpotCheckFile, err)
	}
	// Answers already written are carried across, but only for a control whose text this
	// rebuild did not change. A confirmation is a reading of specific prose: carrying it
	// onto regenerated text would attribute a judgement to a page nobody read.
	if err := writeConfirmations(dir, set, previous); err != nil {
		return err
	}
	return nil
}

// writeConfirmations renders the yes/no file, keeping any answer already on disk.
//
// An answer is kept only when the control it describes is unchanged. A confirmation is a
// person's judgement about specific text, so carrying "yes" onto a regenerated control
// would attribute a reading to a page they never saw — the same mistake as comparing two
// labels measured with different prompts. previous is the set as it was before this
// write; a control whose text or transform changed starts blank.
func writeConfirmations(dir string, set, previous ControlSet) error {
	doc := renderConfirmations(set)
	answers, err := ReadConfirmations(dir)
	if err != nil {
		return err
	}
	was := make(map[string]Control, len(previous.Items))
	for _, c := range previous.Items {
		was[c.ID] = c
	}
	now := make(map[string]Control, len(set.Items))
	for _, c := range set.Items {
		now[c.ID] = c
	}
	for id, answer := range answers {
		if answer == "" {
			continue
		}
		before, ok := was[id]
		if !ok {
			// The set had no such control when the answer was written.
			continue
		}
		after, ok := now[id]
		if !ok {
			continue
		}
		if !sameControlText(before, after) {
			continue
		}
		if !strings.Contains(doc, "\n  "+id+":") {
			continue
		}
		doc = strings.Replace(doc, "\n  "+id+": \"\"", "\n  "+id+": \""+answer+"\"", 1)
	}
	if err := os.WriteFile(filepath.Join(dir, ConfirmationsFile), []byte(doc), 0o644); err != nil {
		return fmt.Errorf("evals: write %s: %w", ConfirmationsFile, err)
	}
	return nil
}

// sameControlText reports whether a confirmation of the old control still describes the new
// one: same transform, same generator version, and the same broken argument.
func sameControlText(before, after Control) bool {
	if before.Transform != after.Transform || before.GeneratorVersion != after.GeneratorVersion {
		return false
	}
	if (before.Answer == nil) != (after.Answer == nil) {
		return false
	}
	if before.Answer == nil {
		return true
	}
	return before.Answer.Text == after.Answer.Text
}

// ControlSetDigest fingerprints the control text in a set.
//
// A floor records it so a change to a transform is visible as drift. The prompt versions
// can all match while a control's own text has been rewritten underneath — that happened
// when strip_causal moved from a connective rule to a structural one — and a comparison
// across that change measures the control as well as the judge.
func ControlSetDigest(set ControlSet) string {
	h := sha256.New()
	ids := make([]string, 0, len(set.Items))
	byID := make(map[string]Control, len(set.Items))
	for _, c := range set.Items {
		ids = append(ids, c.ID)
		byID[c.ID] = c
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := byID[id]
		// A hash.Hash never returns an error, so Write is the honest call here and
		// Fprintf would only add an unchecked return.
		_, _ = h.Write([]byte(c.ID))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(c.Transform))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(c.GeneratorVersion))
		_, _ = h.Write([]byte{0})
		if c.Answer != nil {
			_, _ = h.Write([]byte(c.Answer.Text))
		}
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// keepGenerated replaces a generated control's answer with the one already on disk,
// so a rebuild reproduces the deterministic controls without changing what was
// judged.
//
// Only a model-written control is kept, and only when the generator prompt version
// matches. A deterministic control carries no generator version, so comparing two empty
// versions kept the old text whenever the transform's code changed: a rewrite of
// `strip_causal` was silently discarded and its fourteen confirmations survived against
// prose the operator had never seen. A control with no version is code output, and a
// rebuild is the only way it can change.
//
// A transform absent from the new build is carried forward untouched rather than
// dropped. Regenerating one transform — which is what a brief change to one control
// requires — would otherwise delete every other generated control in the set, and the
// measurement built on them with it.
func keepGenerated(fresh, previous []Control) []Control {
	held := make(map[string]Control, len(previous))
	regenerated := make(map[string]bool, len(fresh))
	for _, c := range previous {
		if c.Kind == ControlNeedsConfirmation && c.Answer != nil {
			held[c.ID] = c
		}
	}
	for _, c := range fresh {
		if c.Kind == ControlNeedsConfirmation {
			regenerated[c.Transform] = true
		}
	}
	out := make([]Control, 0, len(fresh)+len(previous))
	for _, c := range fresh {
		if c.Kind == ControlNeedsConfirmation && c.GeneratorVersion != "" {
			if kept, ok := held[c.ID]; ok && kept.GeneratorVersion == c.GeneratorVersion {
				out = append(out, kept)
				continue
			}
		}
		out = append(out, c)
	}
	for _, c := range previous {
		if c.Kind != ControlNeedsConfirmation || c.Answer == nil {
			continue
		}
		if regenerated[c.Transform] {
			continue
		}
		out = append(out, c)
	}
	return out
}

// ReadControlSet reads controls.json from a directory.
func ReadControlSet(dir string) (ControlSet, error) {
	raw, err := os.ReadFile(filepath.Join(dir, ControlSetFile))
	if err != nil {
		return ControlSet{}, fmt.Errorf("evals: read %s: %w", ControlSetFile, err)
	}
	var set ControlSet
	if err := json.Unmarshal(raw, &set); err != nil {
		return ControlSet{}, fmt.Errorf("evals: parse %s: %w", ControlSetFile, err)
	}
	return set, nil
}

// renderConfirmations writes the yes/no file a person fills in.
//
// Ordered by mechanism rather than alphabetically, and grouped under a heading per
// transform, because the answers are judgements about a rewrite *type*: a person
// decides what "the explanation was removed" means once, then applies it fourteen
// times. An alphabetical list of fifty-six ids gives them no way to see that.
func renderConfirmations(set ControlSet) string {
	grouped := make(map[string][]Control)
	present := make(map[string]bool)
	for _, c := range set.Items {
		if c.Kind != ControlNeedsConfirmation || c.Answer == nil {
			continue
		}
		grouped[c.Transform] = append(grouped[c.Transform], c)
		present[c.Transform] = true
	}
	var b strings.Builder
	b.WriteString("# Confirm that each change really introduced the named defect.\n")
	b.WriteString("# Write yes or no beside each control. An unreviewed control is reported but not counted.\n")
	b.WriteString("# Read spot-check.md: the entries are in this same order, one section per mechanism.\n")
	b.WriteString("# A mechanism is answered as a batch: decide what the fault means once, then apply it.\n")
	b.WriteString("controls:\n")
	for _, t := range orderTransforms(present) {
		group := grouped[t]
		sort.Slice(group, func(i, j int) bool { return group[i].ID < group[j].ID })
		fmt.Fprintf(&b, "  # %s — %s (%d)\n", t, transformDescription(t), len(group))
		for _, c := range group {
			fmt.Fprintf(&b, "  %s: \"\"\n", c.ID)
		}
	}
	if len(present) == 0 {
		b.WriteString("  {}\n")
	}
	return b.String()
}

// ReadConfirmations reads the operator's yes/no answers, treating an empty value as
// unreviewed.
func ReadConfirmations(dir string) (map[string]string, error) {
	raw, err := os.ReadFile(filepath.Join(dir, ConfirmationsFile))
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("evals: read %s: %w", ConfirmationsFile, err)
	}
	var doc struct {
		Controls map[string]string `yaml:"controls"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("evals: parse %s: %w", ConfirmationsFile, err)
	}
	out := make(map[string]string, len(doc.Controls))
	for id, answer := range doc.Controls {
		out[id] = strings.ToLower(strings.TrimSpace(answer))
	}
	return out, nil
}
