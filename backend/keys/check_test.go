package keys

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckKeyAcceptsAValidKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/credits" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer good-key-value" {
			t.Errorf("authorization = %q", got)
		}
		_, _ = w.Write([]byte(`{"object":"credits","data":{"remaining_usd":4.18}}`))
	}))
	t.Cleanup(srv.Close)

	verified, err := CheckKey(t.Context(), CheckRequest{
		ProviderKind: "openai_compatible", BaseURL: srv.URL, Key: "good-key-value",
	})
	if err != nil {
		t.Fatalf("CheckKey: %v", err)
	}
	if !verified {
		t.Fatal("a 200 response must count as verified")
	}
}

func TestCheckKeyRejectsA401(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := CheckKey(t.Context(), CheckRequest{
		ProviderKind: "openai_compatible", BaseURL: srv.URL, Key: "bogus",
	})
	if !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("err = %v, want ErrInvalidKey", err)
	}
}

func TestCheckKeyTreatsAServerErrorAsUnverified(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	verified, err := CheckKey(t.Context(), CheckRequest{
		ProviderKind: "openai_compatible", BaseURL: srv.URL, Key: "some-key",
	})
	if err == nil {
		t.Fatal("a 500 must be reported so the caller can record the key unverified")
	}
	if verified {
		t.Fatal("a 500 must not count as verified")
	}
	if errors.Is(err, ErrInvalidKey) {
		t.Fatal("a server error is not an invalid key")
	}
}

func TestCheckKeySkipsAProviderWithNoBalanceEndpoint(t *testing.T) {
	verified, err := CheckKey(t.Context(), CheckRequest{
		ProviderKind: "who_knows", BaseURL: "https://example.test", Key: "some-key",
	})
	if err != nil {
		t.Fatalf("CheckKey: %v", err)
	}
	if verified {
		t.Fatal("a provider with no balance endpoint cannot verify a key")
	}
}
