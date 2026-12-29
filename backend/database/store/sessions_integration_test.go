//go:build integration

package store

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/websession"
)

func TestWebSessionRoundTripSealsTheRefreshToken(t *testing.T) {
	st := testStore
	ctx := context.Background()
	st.UseKeyring(testStoreKeyring(t))
	id := "session-" + t.Name()
	t.Cleanup(func() { _ = st.DeleteWebSession(ctx, id) })

	now := time.Now().UTC().Truncate(time.Microsecond)
	in := WebSessionRecord{
		ID:                   id,
		Subject:              "user-1",
		AccessToken:          "access-token-value",
		AccessTokenExpiresAt: now.Add(time.Hour),
		RefreshToken:         "refresh-token-value",
		CreatedAt:            now,
	}
	if err := st.SaveWebSession(ctx, in); err != nil {
		t.Fatalf("SaveWebSession: %v", err)
	}

	raw, err := st.RawRefreshCiphertext(ctx, id)
	if err != nil {
		t.Fatalf("RawRefreshCiphertext: %v", err)
	}
	if bytes.Contains(raw, []byte(in.RefreshToken)) {
		t.Fatal("the refresh token is stored in the clear")
	}

	got, err := st.GetWebSession(ctx, id)
	if err != nil {
		t.Fatalf("GetWebSession: %v", err)
	}
	if got.Subject != in.Subject || got.AccessToken != in.AccessToken {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
	if got.RefreshToken != in.RefreshToken {
		t.Fatalf("refresh token did not survive the round trip")
	}
	if !got.AccessTokenExpiresAt.Equal(in.AccessTokenExpiresAt) {
		t.Fatalf("expiry = %v, want %v", got.AccessTokenExpiresAt, in.AccessTokenExpiresAt)
	}
}

func TestWebSessionRefusesToSealWithoutAKeyring(t *testing.T) {
	st := testStore
	ctx := context.Background()
	previous := st.keyring
	st.UseKeyring(nil)
	t.Cleanup(func() { st.UseKeyring(previous) })

	err := st.SaveWebSession(ctx, WebSessionRecord{
		ID: "session-no-keyring", Subject: "user-1",
		AccessToken: "a", AccessTokenExpiresAt: time.Now().Add(time.Hour),
		RefreshToken: "r", CreatedAt: time.Now(),
	})
	if err == nil {
		t.Fatal("SaveWebSession stored a refresh token with no keyring")
	}
}

func TestWebSessionDeleteAndExpirySweep(t *testing.T) {
	st := testStore
	ctx := context.Background()
	st.UseKeyring(testStoreKeyring(t))
	old := "session-old-" + t.Name()
	fresh := "session-fresh-" + t.Name()
	t.Cleanup(func() {
		_ = st.DeleteWebSession(ctx, old)
		_ = st.DeleteWebSession(ctx, fresh)
	})

	base := time.Now().UTC()
	for _, rec := range []WebSessionRecord{
		{ID: old, Subject: "u", AccessToken: "a", AccessTokenExpiresAt: base.Add(time.Hour), RefreshToken: "r", CreatedAt: base.Add(-48 * time.Hour)},
		{ID: fresh, Subject: "u", AccessToken: "a", AccessTokenExpiresAt: base.Add(time.Hour), RefreshToken: "r", CreatedAt: base},
	} {
		if err := st.SaveWebSession(ctx, rec); err != nil {
			t.Fatalf("SaveWebSession(%s): %v", rec.ID, err)
		}
	}

	n, err := st.DeleteExpiredWebSessions(ctx, base.Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("DeleteExpiredWebSessions: %v", err)
	}
	if n < 1 {
		t.Fatalf("swept %d rows, want at least the old session", n)
	}
	if _, err := st.GetWebSession(ctx, old); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("old session err = %v, want ErrSessionNotFound", err)
	}
	if _, err := st.GetWebSession(ctx, fresh); err != nil {
		t.Fatalf("fresh session was swept: %v", err)
	}

	if err := st.DeleteWebSession(ctx, fresh); err != nil {
		t.Fatalf("DeleteWebSession: %v", err)
	}
	if _, err := st.GetWebSession(ctx, fresh); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("deleted session err = %v, want ErrSessionNotFound", err)
	}
}

func TestWebSessionRoundTripsTheIDTokenSoTheEmailSurvives(t *testing.T) {
	st := testStore
	ctx := context.Background()
	st.UseKeyring(testStoreKeyring(t))
	id := "session-idtoken-" + t.Name()
	t.Cleanup(func() { _ = st.DeleteWebSession(ctx, id) })

	now := time.Now().UTC().Truncate(time.Microsecond)
	in := WebSessionRecord{
		ID:                   id,
		Subject:              "user-idtoken",
		AccessToken:          "access-token-value",
		AccessTokenExpiresAt: now.Add(time.Hour),
		RefreshToken:         "refresh-token-value",
		CreatedAt:            now,
		IDToken:              "header.payload.signature",
	}
	if err := st.SaveWebSession(ctx, in); err != nil {
		t.Fatalf("SaveWebSession: %v", err)
	}
	got, err := st.GetWebSession(ctx, id)
	if err != nil {
		t.Fatalf("GetWebSession: %v", err)
	}
	if got.IDToken != in.IDToken {
		t.Fatalf("id token = %q, want it persisted: the account panel would show no email", got.IDToken)
	}

	in.AccessToken = "access-token-2"
	in.IDToken = ""
	if err := st.SaveWebSession(ctx, in); err != nil {
		t.Fatalf("SaveWebSession refresh: %v", err)
	}
	got, err = st.GetWebSession(ctx, id)
	if err != nil {
		t.Fatalf("GetWebSession after refresh: %v", err)
	}
	if got.IDToken != "header.payload.signature" {
		t.Fatalf("id token = %q after a refresh that omitted it, want the stored one", got.IDToken)
	}
}

func TestSessionRepositoryRoundTripsTheIDToken(t *testing.T) {
	st := testStore
	ctx := context.Background()
	st.UseKeyring(testStoreKeyring(t))
	repo := SessionRepository{Store: st}
	id := "session-repo-idtoken-" + t.Name()
	t.Cleanup(func() { _ = st.DeleteWebSession(ctx, id) })

	now := time.Now().UTC().Truncate(time.Microsecond)
	in := websession.StoredSession{
		ID:                   id,
		Subject:              "user-repo-idtoken",
		AccessToken:          "access-token-value",
		AccessTokenExpiresAt: now.Add(time.Hour),
		RefreshToken:         "refresh-token-value",
		CreatedAt:            now,
		IDToken:              "header.payload.signature",
	}
	if err := repo.SaveSession(ctx, in); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}
	got, err := repo.GetSession(ctx, id)
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.IDToken != in.IDToken {
		t.Fatalf("id token = %q, want it through the repository: the account panel would show no email", got.IDToken)
	}
}
