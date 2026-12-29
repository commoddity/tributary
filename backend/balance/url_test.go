package balance_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/balance"
)

func TestEndpoint(t *testing.T) {
	tests := []struct {
		name   string
		kind   string
		base   string
		want   string
		wantOK bool
	}{
		{
			name: "deepseek uses its declared default",
			kind: "deepseek", base: "https://api.deepseek.com",
			want: "https://api.deepseek.com/user/balance", wantOK: true,
		},
		{
			name: "deepseek with no base URL falls back to the declared default",
			kind: "deepseek",
			want: "https://api.deepseek.com/user/balance", wantOK: true,
		},
		{
			name: "a configured deepseek base URL wins so a test server is reachable",
			kind: "deepseek", base: "http://127.0.0.1:9",
			want: "http://127.0.0.1:9/user/balance", wantOK: true,
		},
		{
			name: "openuncensored reads credits under its base URL",
			kind: "openuncensored", base: "https://api.openuncensored.com/v1",
			want: "https://api.openuncensored.com/v1/credits", wantOK: true,
		},
		{
			name: "a trailing slash is trimmed",
			kind: "openuncensored", base: "https://api.openuncensored.com/v1/",
			want: "https://api.openuncensored.com/v1/credits", wantOK: true,
		},
		{
			name: "a generic compatible provider is read the same way",
			kind: "openai_compatible", base: "https://router.example.test/v1",
			want: "https://router.example.test/v1/credits", wantOK: true,
		},
		{
			name: "a compatible provider with no base URL is unsupported",
			kind: "openai_compatible",
		},
		{name: "a provider with no balance endpoint is unsupported", kind: "kimi"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := balance.Endpoint(tt.kind, tt.base)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
