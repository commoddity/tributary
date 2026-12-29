package websession_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/websession"
)

type fakeRepository struct {
	mu   sync.Mutex
	rows map[string]websession.StoredSession
	gets int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{rows: make(map[string]websession.StoredSession)}
}

func (r *fakeRepository) GetSession(_ context.Context, id string) (websession.StoredSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gets++
	row, ok := r.rows[id]
	if !ok {
		return websession.StoredSession{}, websession.ErrNoStoredSession
	}
	return row, nil
}

func (r *fakeRepository) SaveSession(_ context.Context, s websession.StoredSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[s.ID] = s
	return nil
}

func (r *fakeRepository) DeleteSession(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rows, id)
	return nil
}

func (r *fakeRepository) DeleteSessionsCreatedAtOrBefore(_ context.Context, cutoff time.Time) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var n int64
	for id, row := range r.rows {
		if !row.CreatedAt.After(cutoff) {
			delete(r.rows, id)
			n++
		}
	}
	return n, nil
}

func (r *fakeRepository) reads() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gets
}

func TestPostgresStoreCachesAReadUntilItExpires(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	clock := &fakeClock{at: now}
	repo := newFakeRepository()
	store := websession.NewPostgres(websession.PostgresSettings{
		Repository: repo,
		Now:        clock.Now,
		CacheTTL:   30 * time.Second,
	})
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken: "token", ExpiresAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := store.Get(id); err != nil {
		t.Fatalf("Get: %v", err)
	}
	before := repo.reads()
	if _, err := store.Get(id); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := repo.reads(); got != before {
		t.Fatalf("a cached read reached the repository: %d reads, want %d", got, before)
	}
	clock.at = now.Add(31 * time.Second)
	if _, err := store.Get(id); err != nil {
		t.Fatalf("Get after expiry: %v", err)
	}
	if got := repo.reads(); got == before {
		t.Fatal("an expired cache entry did not read through")
	}
}

func TestPostgresStoreDropsTheCacheOnSignOut(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	clock := &fakeClock{at: now}
	repo := newFakeRepository()
	store := websession.NewPostgres(websession.PostgresSettings{
		Repository: repo,
		Now:        clock.Now,
		CacheTTL:   time.Hour,
	})
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken: "token", ExpiresAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := store.Get(id); err != nil {
		t.Fatalf("Get: %v", err)
	}
	store.Delete(id)
	if _, err := store.Get(id); err == nil {
		t.Fatal("a signed-out session still works from the cache")
	}
}

func TestPostgresStoreReplacesTheCachedTokenAfterARefresh(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	clock := &fakeClock{at: now}
	repo := newFakeRepository()
	ref := &fakeRefresher{}
	store := websession.NewPostgres(websession.PostgresSettings{
		Repository: repo,
		Refresher:  ref,
		Now:        clock.Now,
		CacheTTL:   time.Hour,
		Skew:       30 * time.Second,
	})
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken: "old", RefreshToken: "refresh-1", ExpiresAt: now.Add(time.Second),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	token, err := store.AccessToken(t.Context(), id)
	if err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	if token == "old" {
		t.Fatal("a token inside the skew window was served without a refresh")
	}
	got, err := store.AccessToken(t.Context(), id)
	if err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	if got != token {
		t.Fatalf("cached token = %q, want the refreshed %q", got, token)
	}
}

func TestPostgresStoreKeepsTheIDTokenSoTheEmailSurvives(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 29, 10, 17, 0, 0, time.UTC)
	repo := newFakeRepository()
	store := websession.NewPostgres(websession.PostgresSettings{
		Repository: repo,
		Now:        func() time.Time { return now },
	})
	idToken := "header.payload.signature"
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken: "token",
		IDToken:     idToken,
		ExpiresAt:   now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := store.Get(id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Tokens.IDToken != idToken {
		t.Fatalf("id token = %q, want it kept: the account panel would show no email", got.Tokens.IDToken)
	}
}

func TestPostgresRefreshKeepsTheIDTokenWhenTheRefreshOmitsIt(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 29, 10, 17, 0, 0, time.UTC)
	clock := &fakeClock{at: now}
	repo := newFakeRepository()
	store := websession.NewPostgres(websession.PostgresSettings{
		Repository: repo,
		Refresher:  &fakeRefresher{},
		Now:        clock.Now,
		Skew:       30 * time.Second,
	})
	idToken := "header.payload.signature"
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken:  "old",
		RefreshToken: "refresh-1",
		IDToken:      idToken,
		ExpiresAt:    now.Add(time.Second),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := store.AccessToken(t.Context(), id); err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	got, err := store.Get(id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Tokens.IDToken != idToken {
		t.Fatal("the refresh erased the ID token, so the email would disappear from the panel")
	}
}

func TestPostgresStoreDeletesASessionWhoseRefreshFails(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	clock := &fakeClock{at: now}
	repo := newFakeRepository()
	store := websession.NewPostgres(websession.PostgresSettings{
		Repository: repo,
		Refresher:  &failingRefresher{},
		Now:        clock.Now,
		CacheTTL:   time.Hour,
		Skew:       30 * time.Second,
	})
	id, err := store.Create("user-1", websession.Tokens{
		AccessToken: "old", RefreshToken: "refresh-1", ExpiresAt: now.Add(time.Second),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := store.AccessToken(t.Context(), id); err == nil {
		t.Fatal("a failed refresh returned a token")
	}
	if _, err := repo.GetSession(context.Background(), id); err == nil {
		t.Fatal("the session survived a failed refresh")
	}
}

type failingRefresher struct{}

func (failingRefresher) Refresh(context.Context, string) (websession.Tokens, error) {
	return websession.Tokens{}, context.Canceled
}
