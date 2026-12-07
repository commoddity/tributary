package logx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestWithComponent(t *testing.T) {
	var buf bytes.Buffer
	log := WithComponent(NewHandler(&buf, slog.LevelInfo), "test")

	log.Debug("hidden")
	if buf.Len() != 0 {
		t.Fatalf("debug line written at info level: %q", buf.String())
	}

	log.Info("shown")
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("line is not JSON: %v: %q", err, buf.String())
	}
	if line["component"] != "test" {
		t.Fatalf("component = %v, want test", line["component"])
	}
	if line["msg"] != "shown" {
		t.Fatalf("msg = %v, want shown", line["msg"])
	}
}
