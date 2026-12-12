package prompts

import (
	"testing"
)

func TestVersion_chatPrompts(t *testing.T) {
	want := map[string]string{
		"clarify_answer.prompt":        "v18",
		"refusal-classifier.prompt":    "v1",
		"eval_judge.prompt":            "v10",
		"eval_reading.prompt":          "v3",
		"eval_judge_ungrounded.prompt": "v1",
		"eval_claim.prompt":            "v2",
		"eval_control.prompt":          "v4",
		"research_write.prompt":        "v7",
	}
	var l Loader
	for name, version := range want {
		v, err := l.Version(name)
		if err != nil || v != version {
			t.Fatalf("%s: version=%q err=%v", name, v, err)
		}
	}
}
