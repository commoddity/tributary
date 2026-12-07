package model

import (
	"context"
	"strings"
)

// DefaultRefusalMarkers are substrings that trigger failover when present in output.
var DefaultRefusalMarkers = []string{
	"as an ai", "i can't help", "i cannot help", "content policy",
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
