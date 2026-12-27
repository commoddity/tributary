//go:build integration

package store

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestListConversationsTitleIsTheFullFirstQuestion(t *testing.T) {
	st := testStore
	ctx := context.Background()
	owner := "list-title-" + uuid.NewString()
	question := "What did the Critique of the Gotha Programme propose about distribution under socialism, and how does that differ from the later party programme?"
	id, err := st.StartResearchThread(ctx, owner, question)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = st.DeleteConversation(context.Background(), owner, id)
	})
	if len(question) <= 80 {
		t.Fatalf("fixture question is %d chars; it must exceed the old 80-char cut", len(question))
	}
	rows, err := st.ListConversations(ctx, owner, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("conversations=%d", len(rows))
	}
	if rows[0].Title != question {
		t.Fatalf("title=%q, want the full first question", rows[0].Title)
	}
}
