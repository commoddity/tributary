package prompts

import (
	"testing"
)

func TestVersion_chatPrompts(t *testing.T) {
	var l Loader
	for _, name := range []string{"chat_understand.prompt", "chat_answer.prompt", "refusal-classifier.prompt"} {
		v, err := l.Version(name)
		if err != nil || v != "v1" {
			t.Fatalf("%s: version=%q err=%v", name, v, err)
		}
	}
}
