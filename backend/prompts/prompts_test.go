package prompts

import (
	"strings"
	"testing"
)

func TestVersion_chatPrompts(t *testing.T) {
	want := map[string]string{
		"clarify_answer.prompt":        "v20",
		"refusal-classifier.prompt":    "v1",
		"eval_judge.prompt":            "v12",
		"eval_reading.prompt":          "v4",
		"eval_judge_ungrounded.prompt": "v1",
		"eval_claim.prompt":            "v2",
		"eval_control.prompt":          "v4",
		"research_write.prompt":        "v27",
		"research_harvest.prompt":      "v4",
	}
	var l Loader
	for name, version := range want {
		v, err := l.Version(name)
		if err != nil || v != version {
			t.Fatalf("%s: version=%q err=%v", name, v, err)
		}
	}
}

func TestEveryPromptCarriesAVersion(t *testing.T) {
	entries, err := FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var l Loader
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".prompt") {
			continue
		}
		if _, err := l.Version(entry.Name()); err != nil {
			t.Errorf("%s: %v", entry.Name(), err)
		}
		if text, err := l.Text(entry.Name()); err != nil || strings.HasPrefix(text, "---") {
			t.Errorf("%s: the front matter reached the prompt body", entry.Name())
		}
	}
}
