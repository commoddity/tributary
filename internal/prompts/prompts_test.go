package prompts

import (
	"testing"
)

func TestVersion_chatPrompts(t *testing.T) {
	want := map[string]string{
		"chat_understand.prompt":    "v1",
		"chat_answer.prompt":        "v15",
		"refusal-classifier.prompt": "v1",
	}
	var l Loader
	for name, version := range want {
		v, err := l.Version(name)
		if err != nil || v != version {
			t.Fatalf("%s: version=%q err=%v", name, v, err)
		}
	}
}
