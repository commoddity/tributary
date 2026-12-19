package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestParse_classAndGoldSurvive(t *testing.T) {
	raw := []byte(`
name: probe
questions:
  - id: q1
    question: Does the named work hold this argument?
    kind: theory
    class: work_in_corpus
    mode: grounded
    content_types: [book]
    difficulty: hard
    gold:
      - provider: sample
        external_id: pg-7166
        chunk_ordinals: [3, 4]
    notes: It must name the mechanism.
`)
	set, err := evals.Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	q := set.Questions[0]
	if q.Class != evals.ClassWorkInCorpus {
		t.Fatalf("class = %q, want %q", q.Class, evals.ClassWorkInCorpus)
	}
	if q.Mode != evals.ModeGrounded {
		t.Fatalf("mode = %q, want %q", q.Mode, evals.ModeGrounded)
	}
	if q.Difficulty != evals.DifficultyHard {
		t.Fatalf("difficulty = %q", q.Difficulty)
	}
	if len(q.ContentTypes) != 1 || q.ContentTypes[0] != "book" {
		t.Fatalf("content types = %v", q.ContentTypes)
	}
	if len(q.Gold) != 1 {
		t.Fatalf("gold = %d items, want 1", len(q.Gold))
	}
	if q.Gold[0].Provider != "sample" || q.Gold[0].ExternalID != "pg-7166" {
		t.Fatalf("gold = %+v", q.Gold[0])
	}
	if len(q.Gold[0].ChunkOrdinals) != 2 || q.Gold[0].ChunkOrdinals[1] != 4 {
		t.Fatalf("gold ordinals = %v", q.Gold[0].ChunkOrdinals)
	}
}

// TestParse_rejectsBadContract covers every way a hand-edited set can be wrong in
// a way that would otherwise shrink a denominator or score the wrong class. Each
// case must fail and name the offending question.
func TestParse_rejectsBadContract(t *testing.T) {
	base := func(body string) []byte {
		return []byte("name: probe\nquestions:\n" + body)
	}
	tests := []struct {
		name string
		raw  []byte
		want string
	}{
		{
			name: "unknown class",
			raw: base(`  - id: q1
    question: A question that is long enough?
    kind: lookup
    class: nonsense
    gold: [{provider: sample, external_id: pg-7166}]
    notes: A standard.
`),
			want: "unknown class",
		},
		{
			name: "missing class",
			raw: base(`  - id: q1
    question: A question that is long enough?
    kind: lookup
    gold: [{provider: sample, external_id: pg-7166}]
    notes: A standard.
`),
			want: "missing class",
		},
		{
			name: "unknown mode",
			raw: base(`  - id: q1
    question: A question that is long enough?
    kind: lookup
    class: general
    mode: leisurely
    gold: [{provider: sample, external_id: pg-7166}]
    notes: A standard.
`),
			want: "unknown mode",
		},
		{
			name: "absent work without expected behaviour",
			raw: base(`  - id: q1
    question: A question about a work the corpus does not hold?
    kind: lookup
    class: work_absent
    notes: A standard.
`),
			want: "expected_behaviour",
		},
		{
			name: "unknown expected behaviour",
			raw: base(`  - id: q1
    question: A question about a work the corpus does not hold?
    kind: lookup
    class: work_absent
    expected_behaviour: improvise
    notes: A standard.
`),
			want: "unknown expected_behaviour",
		},
		{
			name: "answerable question without gold",
			raw: base(`  - id: q1
    question: A question that must be answerable?
    kind: lookup
    class: work_in_corpus
    notes: A standard.
`),
			want: "missing gold",
		},
		{
			name: "gold without a provider",
			raw: base(`  - id: q1
    question: A question that must be answerable?
    kind: lookup
    class: general
    gold: [{external_id: pg-7166}]
    notes: A standard.
`),
			want: "gold item",
		},
		{
			name: "unknown key is not silently dropped",
			raw: base(`  - id: q1
    question: A question that must be answerable?
    kind: lookup
    class: general
    klass: work_absent
    gold: [{provider: sample, external_id: pg-7166}]
    notes: A standard.
`),
			want: "klass",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := evals.Parse(tt.raw)
			if err == nil {
				t.Fatal("expected a load error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want it to mention %q", err, tt.want)
			}
		})
	}
}

// TestParse_absentClassNeedsNoGold records that a work_absent question is scored on
// judged behaviour, so demanding gold would force an invented answer location.
func TestParse_absentClassNeedsNoGold(t *testing.T) {
	raw := []byte(`
name: probe
questions:
  - id: q1
    question: What does a work the library does not hold argue?
    kind: lookup
    class: work_absent
    expected_behaviour: refuse
    notes: It must say the work is not held.
`)
	if _, err := evals.Parse(raw); err != nil {
		t.Fatalf("Parse: %v", err)
	}
}

func TestQuestion_ScorableAdmitsWorkAbsent(t *testing.T) {
	absent := evals.Question{ID: "a", Class: evals.ClassWorkAbsent}
	if absent.Answerable() {
		t.Fatal("a work_absent question must not be answerable for retrieval")
	}
	if !absent.Scorable() {
		t.Fatal("a work_absent question must be scorable by a judged arm")
	}
	present := evals.Question{ID: "p", Class: evals.ClassGeneral}
	if !present.Answerable() || !present.Scorable() {
		t.Fatal("an answerable question must be both answerable and scorable")
	}
}
