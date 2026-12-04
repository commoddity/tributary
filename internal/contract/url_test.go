package contract

import "testing"

// ValidURL must agree with the document validator: the same string that
// passes checkURL passes here, and the same rejections apply. The corpus
// manifest calls this instead of keeping a second URL rule.
func TestValidURL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"plain https", "https://example.org/articles/river-systems", true},
		{"http with path", "http://example.org/a?b=c", true},
		{"port in range", "https://example.org:8443/x", true},
		{"no path", "https://example.org", true},
		{"empty", "", false},
		{"relative", "/articles/river-systems", false},
		{"ftp scheme", "ftp://example.org/x", false},
		{"no host", "https:///path", false},
		{"userinfo", "https://user:pw@example.org/x", false},
		{"port zero", "https://example.org:0/x", false},
		{"port too high", "https://example.org:70000/x", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidURL(tt.in); got != tt.want {
				t.Fatalf("ValidURL(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
