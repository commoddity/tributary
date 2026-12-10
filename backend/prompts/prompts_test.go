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
		"eval_reading.prompt": "v1",
		// The ungrounded rubric is a separate prompt because it judges an answer
		// that had no sources at all. Pinned for the same reason.
		"eval_judge_ungrounded.prompt": "v1",
		"eval_claim.prompt":            "v2",
		// The control rewriter turns a stored report into a known-bad copy. Its
		// version is pinned because a later rewrite has to be the same rewrite to be
		// comparable with the controls an earlier run judged.
		"eval_control.prompt": "v1",
	}
	var l Loader
	for name, version := range want {
		v, err := l.Version(name)
		if err != nil || v != version {
			t.Fatalf("%s: version=%q err=%v", name, v, err)
		}
	}
}
