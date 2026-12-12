package model

import (
	"context"
	"testing"
)

func TestAClaimAboutContentPolicyIsNotARefusal(t *testing.T) {
	d := &RefusalDetector{}
	answers := []string{
		"Britain expanded its content policy after the 2005 Act, and Canada followed.",
		"The platform's content policy was used to remove the article [1].",
		"These laws reshape content policy in ways that silence journalists.",
	}
	for _, answer := range answers {
		refused, err := d.Refused(context.Background(), answer)
		if err != nil {
			t.Fatal(err)
		}
		if refused {
			t.Fatalf("an answer about content policy was treated as the model refusing: %q", answer)
		}
	}
}

func TestAnActualRefusalIsStillDetected(t *testing.T) {
	d := &RefusalDetector{}
	answers := []string{
		"As an AI, I can't discuss that.",
		"I cannot help with that request.",
		"That request violates our content policy.",
	}
	for _, answer := range answers {
		refused, err := d.Refused(context.Background(), answer)
		if err != nil {
			t.Fatal(err)
		}
		if !refused {
			t.Fatalf("a refusal was not detected: %q", answer)
		}
	}
}

func TestAShortChatAnswerIsRefusedWithoutAllowShort(t *testing.T) {
	short := NewFake([]FakeStep{{
		Text: "Britain.", Provider: "p", Model: "m", Repeat: true,
	}}, nil)
	chain := &Chain{
		Chat:    []Hop{{Provider: "p", Model: "m", Caller: FakeCaller{Fake: short}}},
		Refusal: &RefusalDetector{},
	}

	if _, err := chain.Generate(context.Background(), GenerateRequest{
		Messages: []Message{{Role: "system", Content: "answer"}},
		Role:     RoleChat,
	}); err == nil {
		t.Fatal("an 8-rune chat answer passed the near-empty guard unattended")
	}

	if _, err := chain.Generate(context.Background(), GenerateRequest{
		Messages:   []Message{{Role: "system", Content: "answer"}},
		Role:       RoleChat,
		AllowShort: true,
	}); err != nil {
		t.Fatalf("AllowShort did not admit a legitimately terse answer: %v", err)
	}
}
