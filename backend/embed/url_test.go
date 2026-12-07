package embed

import "testing"

func TestParseBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "empty is unset", raw: "", want: ""},
		{name: "ollama prefix", raw: "http://127.0.0.1:11434/v1", want: "http://127.0.0.1:11434/v1"},
		{name: "deepinfra prefix", raw: "https://api.deepinfra.com/v1/openai", want: "https://api.deepinfra.com/v1/openai"},
		{name: "trailing slash trimmed", raw: "http://127.0.0.1:11434/v1/", want: "http://127.0.0.1:11434/v1"},
		{name: "userinfo", raw: "https://user:pass@example.com/v1", wantErr: true},
		{name: "query", raw: "https://example.com/v1?key=x", wantErr: true},
		{name: "fragment", raw: "https://example.com/v1#frag", wantErr: true},
		{name: "ftp scheme", raw: "ftp://example.com/v1", wantErr: true},
		{name: "no host", raw: "http:///v1", wantErr: true},
		{name: "relative", raw: "/v1", wantErr: true},
		{name: "path is embeddings", raw: "http://example.com/embeddings", wantErr: true},
		{name: "path ends in embeddings", raw: "http://example.com/v1/embeddings", wantErr: true},
		{name: "path ends in embeddings with slash", raw: "http://example.com/v1/embeddings/", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseBaseURL(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseBaseURL(%q) = %q, want error", tt.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseBaseURL(%q) err = %v", tt.raw, err)
			}
			if got != tt.want {
				t.Fatalf("ParseBaseURL(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
