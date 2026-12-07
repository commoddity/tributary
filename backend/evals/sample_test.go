package evals

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// publicSetPath is the committed set the documentation publishes results from.
const publicSetPath = "sample/questions.yaml"

// TestPublicSet loads the committed set and checks the composition the intent
// requires. These are the rules that keep a set from measuring one slice of the
// product while reporting a healthy average.
func TestPublicSet(t *testing.T) {
	set, err := Load(publicSetPath)
	if err != nil {
		t.Fatalf("Load(%s): %v", publicSetPath, err)
	}
	if set.JudgingOnly {
		t.Fatal("the public set scores retrieval, so it cannot be judging_only")
	}

	// Every kind must appear, or the report's per-kind table silently omits one.
	seen := make(map[Kind]bool, len(validKinds))
	for _, q := range set.Questions {
		seen[q.Kind] = true
	}
	for kind := range validKinds {
		if !seen[kind] {
			t.Errorf("kind %q is not represented in the public set", kind)
		}
	}

	// Class shares, per the intent: about 30% work_in_corpus, 10% work_absent,
	// 60% general. The tolerance is loose because a small set cannot hit an exact
	// share, but a set that drifts far from it is measuring the wrong path.
	counts := make(map[Class]int, len(validClasses))
	for _, q := range set.Questions {
		counts[q.Class]++
	}
	total := len(set.Questions)
	within := func(class Class, want float64) {
		got := float64(counts[class]) / float64(total)
		if got < want-0.15 || got > want+0.15 {
			t.Errorf("class %q is %.0f%% of the set, want about %.0f%% (%d of %d)",
				class, 100*got, 100*want, counts[class], total)
		}
	}
	within(ClassWorkInCorpus, 0.30)
	within(ClassWorkAbsent, 0.10)
	within(ClassGeneral, 0.60)

	// A work_absent question is scored on behaviour, so each must declare which.
	for _, q := range set.Questions {
		if q.Class == ClassWorkAbsent && q.ExpectedBehaviour == "" {
			t.Errorf("%s: a work_absent question needs expected_behaviour", q.ID)
		}
	}

	// At least one question must read one held work against other material about
	// it, with gold spanning both. Without it the set never exercises
	// contradiction integrity or secondary attribution on the single-work path.
	if !hasReceptionQuestion(set) {
		t.Error("no work_in_corpus question has gold spanning more than one work, so the set never reads a work against its reception")
	}

	// At least one question must name a work whose terms also fill other short
	// documents, which is the case that separates a useful diversity policy from
	// one that hides the answer. Counted by documents sharing an author: a query
	// naming the author is otherwise satisfied entirely by the short pieces.
	if !hasDiversityTrap(set) {
		t.Error("no question targets a work whose author appears in several documents, so the diversity trap is not measured")
	}
}

// hasReceptionQuestion reports whether some work_in_corpus question names more
// than one gold work.
func hasReceptionQuestion(set Set) bool {
	for _, q := range set.Questions {
		if q.Class == ClassWorkInCorpus && len(q.Gold) > 1 {
			return true
		}
	}
	return false
}

// diversityTrapAuthors are authors the sample corpus holds in several documents,
// so a question naming one can be answered entirely from the short pieces.
var diversityTrapAuthors = map[string]bool{
	"tagore": true,
	"rizal":  true,
}

// hasDiversityTrap reports whether a work_in_corpus question names such an author.
func hasDiversityTrap(set Set) bool {
	for _, q := range set.Questions {
		if q.Class != ClassWorkInCorpus {
			continue
		}
		for _, name := range q.MustCite {
			if diversityTrapAuthors[normalizeName(name)] {
				return true
			}
		}
	}
	return false
}

// normalizeName lowercases a name for comparison, so `Tagore` and `tagore` are
// the same author.
func normalizeName(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		out = append(out, r)
	}
	return string(out)
}

// TestPublicSet_hasNoCommittedSkeletonLabels guards against a generated labels file
// being committed. A skeleton in the tree reads as calibration and would be quoted
// as judge reliability, when its verdicts are placeholders.
func TestPublicSet_hasNoCommittedSkeletonLabels(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("sample", "labels.yaml"))
	if err != nil {
		// Absent is the normal state: labels are a person's work, produced when
		// someone does it.
		return
	}
	if strings.Contains(string(raw), "TODO") {
		t.Fatal("sample/labels.yaml still holds skeleton placeholders; generate it with " +
			"`eval labels` and fill in real verdicts before committing it")
	}
}

// TestPublicSetGoldNamesHeldDocuments checks every gold item against the sample
// corpus on disk. A gold item naming a document that does not exist scores zero
// for the wrong reason: the set would blame retrieval for a typo.
func TestPublicSetGoldNamesHeldDocuments(t *testing.T) {
	set, err := Load(publicSetPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	held := sampleExternalIDs(t)
	if len(held) == 0 {
		t.Skip("sample corpus not found")
	}
	for _, q := range set.Questions {
		for _, g := range q.Gold {
			if g.Provider != "sample" {
				t.Errorf("%s: gold provider %q, want %q", q.ID, g.Provider, "sample")
				continue
			}
			if !held[g.ExternalID] {
				t.Errorf("%s: gold names %q, which the sample corpus does not hold", q.ID, g.ExternalID)
			}
		}
	}
}

// sampleExternalIDs reads the external ids the sample corpus provides, from the
// document JSON rather than from a second hand-maintained list.
func sampleExternalIDs(t *testing.T) map[string]bool {
	t.Helper()
	root := filepath.Join("..", "..", "samples")
	out := make(map[string]bool)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".json" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if id := externalIDOf(raw); id != "" {
			out[id] = true
		}
		return nil
	})
	if err != nil {
		t.Logf("sample corpus not readable: %v", err)
		return nil
	}
	return out
}

// externalIDOf pulls the external_id field out of a document without importing
// the contract package, which would make this test depend on the ingest schema.
func externalIDOf(raw []byte) string {
	const key = `"external_id"`
	s := string(raw)
	i := 0
	for {
		j := indexFrom(s, key, i)
		if j < 0 {
			return ""
		}
		k := j + len(key)
		for k < len(s) && (s[k] == ' ' || s[k] == ':') {
			k++
		}
		if k < len(s) && s[k] == '"' {
			end := k + 1
			for end < len(s) && s[end] != '"' {
				end++
			}
			return s[k+1 : end]
		}
		i = k
	}
}

func indexFrom(s, sub string, from int) int {
	if from >= len(s) {
		return -1
	}
	for i := from; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
