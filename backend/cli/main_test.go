package cli

import (
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	clearTributaryEnv()
	os.Exit(m.Run())
}

func clearTributaryEnv() {
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "TRIBUTARY_") {
			_ = os.Unsetenv(name)
		}
	}
}
