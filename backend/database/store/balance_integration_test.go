//go:build integration

package store

import (
	"context"
	"testing"
	"time"
)

func cleanBalanceSamples(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	if _, err := testStore.pool.Exec(ctx, "DELETE FROM provider_balance_samples"); err != nil {
		t.Fatal(err)
	}
}

func TestBalanceSampleRoundTrip(t *testing.T) {
	cleanBalanceSamples(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if err := testStore.RecordBalanceSample(ctx, BalanceSample{
		Provider: "openuncensored", Subject: "auth0|a", RemainingUSD: 12.5,
		Source: "read", ReadAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	got, ok, err := testStore.LatestBalanceSample(ctx, "openuncensored", "auth0|a")
	if err != nil || !ok {
		t.Fatalf("ok = %v, err = %v", ok, err)
	}
	if got.RemainingUSD != 12.5 || got.Source != "read" {
		t.Fatalf("sample = %+v", got)
	}
}

func TestWeeklyBalanceDelta(t *testing.T) {
	cleanBalanceSamples(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	for _, in := range []BalanceSample{
		{Provider: "openuncensored", Subject: "auth0|a", RemainingUSD: 20, Source: "scheduled", ReadAt: now.Add(-8 * 24 * time.Hour)},
		{Provider: "openuncensored", Subject: "auth0|a", RemainingUSD: 14.5, Source: "read", ReadAt: now},
	} {
		if err := testStore.RecordBalanceSample(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	delta, err := testStore.WeeklyBalanceDelta(ctx, "openuncensored", "auth0|a", now)
	if err != nil {
		t.Fatal(err)
	}
	if !delta.Known {
		t.Fatal("Known = false with two samples eight days apart")
	}
	if delta.DropUSD != 5.5 {
		t.Fatalf("DropUSD = %v, want 5.5", delta.DropUSD)
	}
}

func TestWeeklyBalanceDeltaIsUnknownWithOneSample(t *testing.T) {
	cleanBalanceSamples(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if err := testStore.RecordBalanceSample(ctx, BalanceSample{
		Provider: "openuncensored", Subject: "auth0|b", RemainingUSD: 9, Source: "read", ReadAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	delta, err := testStore.WeeklyBalanceDelta(ctx, "openuncensored", "auth0|b", now)
	if err != nil {
		t.Fatal(err)
	}
	if delta.Known {
		t.Fatalf("Known = true with one sample: %+v", delta)
	}
	if delta.DropUSD != 0 {
		t.Fatalf("DropUSD = %v, want 0 when unknown", delta.DropUSD)
	}
}

func TestATopUpIsNotANegativeDrop(t *testing.T) {
	cleanBalanceSamples(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	for _, in := range []BalanceSample{
		{Provider: "openuncensored", Subject: "auth0|c", RemainingUSD: 5, Source: "scheduled", ReadAt: now.Add(-8 * 24 * time.Hour)},
		{Provider: "openuncensored", Subject: "auth0|c", RemainingUSD: 50, Source: "read", ReadAt: now},
	} {
		if err := testStore.RecordBalanceSample(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	delta, err := testStore.WeeklyBalanceDelta(ctx, "openuncensored", "auth0|c", now)
	if err != nil {
		t.Fatal(err)
	}
	if !delta.Known || delta.DropUSD != 0 {
		t.Fatalf("delta = %+v, want a known zero drop after a top-up", delta)
	}
}

func TestOldSamplesArePrunedOnWrite(t *testing.T) {
	cleanBalanceSamples(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if err := testStore.RecordBalanceSample(ctx, BalanceSample{
		Provider: "openuncensored", Subject: "auth0|d", RemainingUSD: 1,
		Source: "read", ReadAt: now.Add(-91 * 24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if err := testStore.RecordBalanceSample(ctx, BalanceSample{
		Provider: "openuncensored", Subject: "auth0|d", RemainingUSD: 2,
		Source: "read", ReadAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := testStore.pool.QueryRow(ctx,
		"SELECT count(*) FROM provider_balance_samples WHERE subject = 'auth0|d'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("%d samples remain, want the 91-day-old one pruned", count)
	}
}

func TestLatestBalanceBySubject(t *testing.T) {
	cleanBalanceSamples(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	for _, in := range []BalanceSample{
		{Provider: "openuncensored", Subject: "auth0|e", RemainingUSD: 3, Source: "read", ReadAt: now.Add(-time.Hour)},
		{Provider: "openuncensored", Subject: "auth0|e", RemainingUSD: 2, Source: "read", ReadAt: now},
		{Provider: "openuncensored", Subject: "auth0|f", RemainingUSD: 7, Source: "read", ReadAt: now},
	} {
		if err := testStore.RecordBalanceSample(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	got, err := testStore.LatestBalanceBySubject(ctx, "openuncensored", []string{"auth0|e", "auth0|f", "auth0|none"})
	if err != nil {
		t.Fatal(err)
	}
	if got["auth0|e"].RemainingUSD != 2 {
		t.Fatalf("auth0|e = %+v, want the newest reading", got["auth0|e"])
	}
	if got["auth0|f"].RemainingUSD != 7 {
		t.Fatalf("auth0|f = %+v", got["auth0|f"])
	}
	if _, ok := got["auth0|none"]; ok {
		t.Fatal("a subject with no sample was reported")
	}
}
