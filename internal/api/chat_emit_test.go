package api

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/chat"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/prompts"
)

func TestEmitChatEvent_warning(t *testing.T) {
	rec := httptest.NewRecorder()
	sw, err := newSSEWriter(rec, 0)
	if err != nil {
		t.Fatal(err)
	}
	h := &chatHandler{deps: ChatDeps{Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Prompts: prompts.Loader{}}}
	state := &streamState{prompts: h.deps.Prompts}
	if err := h.emitChatEvent(sw, state, chat.Event{Type: chat.EventWarning, Message: "provider_fallback"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rec.Body.String(), `event: warning`) {
		t.Fatalf("body=%q", rec.Body.String())
	}
}
