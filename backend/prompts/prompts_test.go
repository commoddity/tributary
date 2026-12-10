package prompts

import (
	"testing"
)

func TestVersion_chatPrompts(t *testing.T) {
	want := map[string]string{
		"chat_understand.prompt":    "v2",
		"chat_answer.prompt":        "v17",
		"refusal-classifier.prompt": "v1",
		// The judge rubric's version is pinned because a score is only comparable
		// to another score produced by the same rubric. Bumping this is a
		// deliberate act that invalidates earlier reports.
		// v8 answers the three reading dimensions one named check at a time.
		// v9 adds the question's own senses, tensions and mechanisms to that list.
		// v10 removes the reading dimensions entirely: each is judged in its own call.
		"eval_judge.prompt": "v10",
		// The dedicated reading call: one dimension, one named check at a time, with
		// every quote verified by code.
		// v2 is the same template over a changed catalogue: AD-F1 became a report-level
		// fault and AD-F3 was dropped as a duplicate of attribution_correctness.
		// v3 drops SA-F3 for the same reason: "displaced formulation" is what
		// attribution_correctness scores, and duplicating it made sense accuracy fail on
		// controls aimed at citations — off-target 0.25 against a 0.20 ceiling.
		"eval_reading.prompt": "v3",
		// The ungrounded rubric is a separate prompt because it judges an answer
		// that had no sources at all. Pinned for the same reason.
		"eval_judge_ungrounded.prompt": "v1",
		"eval_claim.prompt":            "v2",
		// The control rewriter turns a stored report into a known-bad copy. Its
		// version is pinned because a later rewrite has to be the same rewrite to be
		// comparable with the controls an earlier run judged.
		// v3 stops asking the rewrite to pad a shortened block back to its original
		// length, which made the label_only control keep the reasoning it was meant
		// to remove. v4 changes colloquial_sense from a gloss to a real sense shift:
		// the Go instruction was tightened and the prompt version carries that, so a
		// stored gloss is not kept beside a fresh shift in one label.
		"eval_control.prompt": "v4",
		// The writer prompt is the product's own output contract, and a report's row
		// records which version wrote it. Pinned so a change to it is a decision
		// rather than an edit: two reports are only comparable when the same version
		// wrote them.
		"research_write.prompt": "v7",
	}
	var l Loader
	for name, version := range want {
		v, err := l.Version(name)
		if err != nil || v != version {
			t.Fatalf("%s: version=%q err=%v", name, v, err)
		}
	}
}
