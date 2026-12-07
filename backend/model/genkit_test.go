package model

import (
	"context"
	"testing"
)

func TestGenkitBackend_generateAndStream(t *testing.T) {
	srv := NewOAIServer([]OAIReply{
		{Content: "hello world ok here"},
		{StreamChunks: []string{"tok", "en", "stream ok"}},
	})
	defer srv.Close()

	ctx := context.Background()
	b := NewGenkitBackend(ctx, "lab", srv.URL(), "test-key")
	req := GenerateRequest{Messages: []Message{{Role: "user", Content: "hi"}}, MaxTokens: 32}

	resp, err := b.Generate(ctx, "m", req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text == "" || resp.Usage.InputTokens == 0 {
		t.Fatalf("resp=%+v", resp)
	}

	stream, err := b.Stream(ctx, "m", req)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	for {
		tok, err := stream.Next(ctx)
		if err != nil {
			break
		}
		got += tok
	}
	if got == "" {
		t.Fatal("empty stream")
	}
}

func TestGenkitBackend_midStreamError(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{StreamChunks: []string{"partial", "more"}, MidStreamErr: true}})
	defer srv.Close()
	ctx := context.Background()
	b := NewGenkitBackend(ctx, "lab", srv.URL(), "key")
	_, err := b.Stream(ctx, "m", GenerateRequest{Messages: []Message{{Role: "user", Content: "hi"}}})
	if err == nil {
		t.Fatal("expected mid-stream failure")
	}
}
