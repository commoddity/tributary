package model

import (
	"errors"
	"testing"
)

func TestAMissingKeyNamesTheProviderItWasNeededFor(t *testing.T) {
	err := MissingSubjectKey("openuncensored")
	if !errors.Is(err, ErrSubjectKeyMissing) {
		t.Fatalf("err = %v, want ErrSubjectKeyMissing", err)
	}
	if got := MissingProvider(err); got != "openuncensored" {
		t.Fatalf("provider = %q, want openuncensored", got)
	}
}

func TestAMissingKeyWithNoProviderReportsEmpty(t *testing.T) {
	if got := MissingProvider(ErrSubjectKeyMissing); got != "" {
		t.Fatalf("provider = %q, want empty for a bare error", got)
	}
	if got := MissingProvider(errors.New("other")); got != "" {
		t.Fatalf("provider = %q, want empty for an unrelated error", got)
	}
}
