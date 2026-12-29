package evals_test

import (
	"path/filepath"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestAPrivateSetMayWriteUnderThePrivateDirectory(t *testing.T) {
	set := ".private/evals/questions/private-questions.yaml"
	tests := []struct {
		name string
		out  string
		ok   bool
	}{
		{name: "absolute subdirectory", out: filepath.Join(mustAbs(t), "backend/evals/out/run"), ok: true},
		{name: "absolute private dir", out: filepath.Join(mustAbs(t), "backend/evals/out"), ok: true},
		{name: "relative subdirectory", out: "backend/evals/out/run", ok: true},
		{name: "empty defaults to the private dir", out: "", ok: true},
		{name: "outside the private dir", out: filepath.Join(mustAbs(t), "tmp/report"), ok: false},
		{name: "climbs out with dot dot", out: filepath.Join(mustAbs(t), "backend/evals/out/../elsewhere"), ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := evals.OutputDir(set, tt.out)
			if tt.ok && err != nil {
				t.Fatalf("OutputDir(%q) = %v, want allowed", tt.out, err)
			}
			if !tt.ok && err == nil {
				t.Fatalf("OutputDir(%q) allowed a report outside the private directory", tt.out)
			}
		})
	}
}

func mustAbs(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
