package buildinfo

import "testing"

func TestVersion(t *testing.T) {
	tests := []struct {
		name  string
		stamp string
		want  string
	}{
		{name: "unstamped says dev", stamp: "dev", want: "dev"},
		{name: "a release stamp is reported", stamp: "v1.2.3", want: "v1.2.3"},
		{name: "an empty stamp says dev", stamp: "", want: "dev"},
	}
	previous := version
	t.Cleanup(func() { version = previous })
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version = tt.stamp
			if got := Version(); got != tt.want {
				t.Errorf("Version() = %q, want %q", got, tt.want)
			}
		})
	}
}
