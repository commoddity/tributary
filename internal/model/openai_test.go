package model

import (
	"context"
	"testing"
)

func TestRawBackend_againstFakeServer(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "raw path ok here now"}})
	defer srv.Close()
	ctx := context.Background()
	b := NewRawBackend("lab", srv.URL(), "key")
	req := GenerateRequest{Messages: []Message{{Role: "user", Content: "hi"}}}
	resp, err := b.Generate(ctx, "m", req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text == "" || resp.Usage.OutputTokens == 0 {
		t.Fatalf("resp=%+v", resp)
	}
}
