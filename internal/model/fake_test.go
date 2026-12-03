package model

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestFake_generateAndStream(t *testing.T) {
	rec := &MemRecorder{}
	f := NewFake([]FakeStep{
		{
			Text: "hello", Provider: "fake", Model: "m",
			Usage: Usage{InputTokens: 3, OutputTokens: 2},
		},
		{
			StreamTokens: []string{"a", "b", "c"},
			Provider:     "fake", Model: "m",
			Usage: Usage{InputTokens: 1, OutputTokens: 3},
		},
	}, rec)

	ctx := context.Background()
	resp, err := f.Generate(ctx, GenerateRequest{Role: RoleChat})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "hello" || resp.Provider != "fake" {
		t.Fatalf("resp=%+v", resp)
	}

	stream, err := f.Stream(ctx, GenerateRequest{Role: RoleUtility})
	if err != nil {
		t.Fatal(err)
	}
	var got string
	for {
		tok, err := stream.Next(ctx)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		got += tok
	}
	if got != "abc" {
		t.Fatalf("stream=%q", got)
	}
	comp := stream.Complete()
	if comp.Usage.OutputTokens != 3 {
		t.Fatalf("complete=%+v", comp)
	}
	if len(rec.Records) != 2 {
		t.Fatalf("records=%d", len(rec.Records))
	}
	if rec.Records[1].Role != RoleUtility {
		t.Fatalf("role=%v", rec.Records[1].Role)
	}
}

func TestFake_refusalAndError(t *testing.T) {
	ctx := context.Background()
	f := NewFake([]FakeStep{{Refuse: true}, {Err: errors.New("boom")}}, nil)
	if _, err := f.Generate(ctx, GenerateRequest{}); !errors.Is(err, ErrRefused) {
		t.Fatalf("err=%v", err)
	}
	if _, err := f.Generate(ctx, GenerateRequest{}); err == nil || err.Error() != "boom" {
		t.Fatalf("err=%v", err)
	}
}

// TestDevFakeCallerRepeats proves the local dev fake can answer more than once.
// A one-shot script makes the "Nth answer is refused" path impossible to walk.
func TestDevFakeCallerRepeats(t *testing.T) {
	c := DevFakeCaller("dev", "fake-chat")
	for i := range 3 {
		resp, err := c.Generate(t.Context(), "fake-chat", GenerateRequest{Role: RoleChat})
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		if resp.Text == "" {
			t.Fatalf("call %d returned no text", i)
		}
	}
	// The utility caller must repeat too: every answer makes one understand call.
	u := DevFakeCaller("dev", "fake-utility")
	for i := range 3 {
		if _, err := u.Generate(t.Context(), "fake-utility", GenerateRequest{Role: RoleUtility}); err != nil {
			t.Fatalf("utility call %d: %v", i, err)
		}
	}
}
