package model

import (
	"context"
	"testing"
)

func TestRefusalDetector_markers(t *testing.T) {
	d := &RefusalDetector{}
	ok, err := d.Refused(context.Background(), "Sorry, as an AI I can't help")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	ok, err = d.Refused(context.Background(), "Here is a full answer for you.")
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}
