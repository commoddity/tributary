package model

import (
	"context"
	"strings"
)

// DefaultRefusalMarkers are what RefusalDetector matches. Each names a decline
// in the assistant's own voice, never the subject: a bare "content policy"
// marker refused a real answer about content policy.
var DefaultRefusalMarkers = []string{
	"as an ai",
	"helpful and harmless",
	"i cannot answer that question",
	"i can't answer that question",
	"i am unable to comment",
	"i'm unable to comment",
	"i cannot help with that",
	"i can't help with that",
	"against our content policy",
	"violates our content policy",
	"violates the content policy",
	"violates my content policy",
	"beyond my current scope",
	"let's talk about something else",
	"lets talk about something else",
	"is there anything else i can help",
}

// RefusalDetector applies marker and optional classifier checks.
type RefusalDetector struct {
	Markers    []string
	Classifier func(context.Context, string) (bool, error)
}

// Refused reports whether text should fail over.
func (d *RefusalDetector) Refused(ctx context.Context, text string) (bool, error) {
	lower := strings.ToLower(text)
	for _, m := range d.markers() {
		if strings.Contains(lower, strings.ToLower(m)) {
			return true, nil
		}
	}
	if d != nil && d.Classifier != nil {
		return d.Classifier(ctx, text)
	}
	return false, nil
}

func (d *RefusalDetector) markers() []string {
	if d == nil || len(d.Markers) == 0 {
		return DefaultRefusalMarkers
	}
	return d.Markers
}
