//go:build integration

package store

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func scopeOwner(t *testing.T) string {
	t.Helper()
	owner := "scope-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = testStore.ExecForTest(context.Background(), "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = testStore.ExecForTest(context.Background(), "DELETE FROM usage_events WHERE subject = $1", owner)
		_, _ = testStore.ExecForTest(context.Background(), "DELETE FROM research_jobs WHERE owner_subject = $1", owner)
	})
	return owner
}

func TestResearchJobStoresItsScope(t *testing.T) {
	ctx := t.Context()
	owner := scopeOwner(t)
	after := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2020, 12, 31, 0, 0, 0, 0, time.UTC)

	job, err := testStore.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	scope := JobScope{
		IncludeJournalism: false, Kinds: []string{"book", "article"},
		PublishedAfter: &after, PublishedBefore: &before, RangeStated: true,
	}
	if err := testStore.SetResearchScope(ctx, job.ID, scope); err != nil {
		t.Fatal(err)
	}

	got, err := testStore.GetResearchJob(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Scope.IncludeJournalism {
		t.Fatal("include_journalism did not survive the round trip")
	}
	if len(got.Scope.Kinds) != 2 || got.Scope.Kinds[0] != "book" || got.Scope.Kinds[1] != "article" {
		t.Fatalf("kinds = %v, want [book article]", got.Scope.Kinds)
	}
	if got.Scope.PublishedAfter == nil || !got.Scope.PublishedAfter.Equal(after) {
		t.Fatalf("published_after = %v, want %v", got.Scope.PublishedAfter, after)
	}
	if got.Scope.PublishedBefore == nil || !got.Scope.PublishedBefore.Equal(before) {
		t.Fatalf("published_before = %v, want %v", got.Scope.PublishedBefore, before)
	}
	if !got.Scope.RangeStated {
		t.Fatal("range_stated did not survive the round trip")
	}
	if claimed, ok, err := testStore.ClaimResearchJobByID(ctx, job.ID, "scope-test", time.Minute); err != nil {
		t.Fatal(err)
	} else if !ok {
		t.Fatal("the job was not claimable")
	} else if claimed.Scope.IncludeJournalism || len(claimed.Scope.Kinds) != 2 {
		t.Fatalf("the claim path lost the scope: %+v", claimed.Scope)
	}
}

func TestNewResearchJobDefaultsToTheWholeLibrary(t *testing.T) {
	ctx := t.Context()
	owner := scopeOwner(t)
	job, err := testStore.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got, err := testStore.GetResearchJob(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Scope.IncludeJournalism {
		t.Fatal("a job created before any scope was set must include news outlets")
	}
	if !got.Scope.RangeStated {
		t.Fatal("a job must start with its range stated, so it is never refused for a range it could not set")
	}
	if got.Scope.PublishedAfter != nil || got.Scope.PublishedBefore != nil {
		t.Fatalf("a new job carried a date bound: %v %v", got.Scope.PublishedAfter, got.Scope.PublishedBefore)
	}
}

func TestAFocusWorkSurvivesTheStoreAndTheClaim(t *testing.T) {
	ctx := t.Context()
	owner := scopeOwner(t)
	works := []string{"Stalin: History and Critique of a Black Legend", "Gleichschaltung in Nazi Germany"}
	job, err := testStore.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, works, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := testStore.SetResearchFocusOnly(ctx, job.ID, true); err != nil {
		t.Fatal(err)
	}

	stored, err := testStore.GetResearchJob(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.FocusWorks) != 2 || stored.FocusWorks[0] != works[0] || stored.FocusWorks[1] != works[1] {
		t.Fatalf("stored focus works = %v, want %v", stored.FocusWorks, works)
	}
	if !stored.FocusOnly {
		t.Fatal("focus_only did not survive the round trip")
	}

	claimed, ok, err := testStore.ClaimResearchJobByID(ctx, job.ID, "focus-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("the job was not claimable")
	}
	if len(claimed.FocusWorks) != 2 || claimed.FocusWorks[1] != works[1] {
		t.Fatalf("the claim path lost the focus works: %v", claimed.FocusWorks)
	}
	if !claimed.FocusOnly {
		t.Fatal("the claim path lost focus_only, so the harvest would read the whole corpus")
	}
}

func TestAFollowUpKeepsItsParentsScope(t *testing.T) {
	ctx := t.Context()
	owner := scopeOwner(t)
	parent, err := testStore.CreateResearchJob(ctx, owner, "first", "compare-sources", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	scope := JobScope{IncludeJournalism: false, Kinds: []string{"book"}, RangeStated: true}
	if err := testStore.SetResearchScope(ctx, parent.ID, scope); err != nil {
		t.Fatal(err)
	}
	stored, err := testStore.GetResearchJob(ctx, parent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Scope.IncludeJournalism || len(stored.Scope.Kinds) != 1 || stored.Scope.Kinds[0] != "book" {
		t.Fatalf("the parent scope did not persist: %+v", stored.Scope)
	}
}
