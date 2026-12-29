// The background loop that stores one balance reading a day.
package admin

import (
	"context"
	"log/slog"
	"time"

	"github.com/commoddity/tributary/backend/balance"
	"github.com/commoddity/tributary/backend/database/store"
)

// BalanceSampler stores one reading per day for the instance account and for each
// subject holding a key, so a seven-day drop exists without a reader pressing
// refresh. A failure is logged and retried; it never stops the loop.
type BalanceSampler struct {
	Reader   BalanceReader
	Store    BalanceStore
	Subjects SubjectKeys
	Instance InstanceBalance
	Every    time.Duration
	Retry    time.Duration
	Log      *slog.Logger
}

// SubjectKeys lists the subjects holding a key for one provider and reveals it.
type SubjectKeys interface {
	KeyedSubjects(ctx context.Context, provider string) ([]string, error)
	RevealProviderKey(ctx context.Context, subject, provider string) (string, error)
}

// Run samples until ctx is done.
func (s BalanceSampler) Run(ctx context.Context) {
	if s.Reader == nil || s.Store == nil {
		return
	}
	every := s.Every
	if every <= 0 {
		every = 24 * time.Hour
	}
	retry := s.Retry
	if retry <= 0 {
		retry = time.Hour
	}
	log := s.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	wait := func(d time.Duration) bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	for {
		err := s.sample(ctx)
		next := every
		if err != nil {
			log.InfoContext(ctx, "admin", "outcome", "error", "operation", "sample_balance",
				"error_class", "provider")
			next = retry
		}
		if !wait(next) {
			return
		}
	}
}

func (s BalanceSampler) sample(ctx context.Context) error {
	var firstErr error
	if s.Instance.Key != "" {
		if err := s.readAndStore(ctx, s.Instance.Kind, s.Instance.BaseURL, s.Instance.Provider, "", s.Instance.Key); err != nil {
			firstErr = err
		}
	}
	if s.Subjects == nil || s.Instance.Provider == "" {
		return firstErr
	}
	subjects, err := s.Subjects.KeyedSubjects(ctx, s.Instance.Provider)
	if err != nil {
		return err
	}
	for _, subject := range subjects {
		key, err := s.Subjects.RevealProviderKey(ctx, subject, s.Instance.Provider)
		if err != nil || key == "" {
			continue
		}
		if err := s.readAndStore(ctx, s.Instance.Kind, s.Instance.BaseURL, s.Instance.Provider, subject, key); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (s BalanceSampler) readAndStore(ctx context.Context, kind, baseURL, provider, subject, key string) error {
	reading, err := s.Reader.Read(ctx, balance.Request{
		ProviderKind: kind, BaseURL: baseURL, Key: key,
	})
	if err != nil {
		return err
	}
	return s.Store.Record(ctx, store.BalanceSample{
		Provider: provider, Subject: subject, RemainingUSD: reading.RemainingUSD,
		Source: "scheduled", ReadAt: reading.At,
	})
}
