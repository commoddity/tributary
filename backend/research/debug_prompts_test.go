package research

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
)

const clarifyPrompt = "clarify_answer.prompt"

func TestTheBundleCarriesTheClarifyPrompt(t *testing.T) {
	id := uuid.New()
	svc := newBundleService(&checkpointStore{bundleStore{
		detail: store.ConversationDetail{ConversationSummary: store.ConversationSummary{ID: id}},
	}})
	bundle, err := svc.DebugBundle(context.Background(), "dev", id)
	if err != nil {
		t.Fatalf("DebugBundle: %v", err)
	}
	carried := bundlePrompt(bundle, clarifyPrompt)
	if carried == nil || carried.Text == "" || carried.Version == "" {
		t.Fatalf("prompts = %+v, want the clarify prompt beside the research prompts: a clarify turn records a version for it", bundle.Prompts)
	}
}

func bundlePrompt(b Bundle, file string) *BundlePrompt {
	for i, p := range b.Prompts {
		if p.File == file {
			return &b.Prompts[i]
		}
	}
	return nil
}
