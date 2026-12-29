package admin_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/balance"
)

type fakeSubjectKeys struct {
	subjects []string
	keys     map[string]string
	err      error
}

func (f *fakeSubjectKeys) KeyedSubjects(context.Context, string) ([]string, error) {
	return f.subjects, f.err
}

func (f *fakeSubjectKeys) RevealProviderKey(_ context.Context, subject, _ string) (string, error) {
	return f.keys[subject], nil
}

type countingReader struct {
	reading balance.Reading
	err     error
	keys    []string
}

func (c *countingReader) Read(_ context.Context, req balance.Request) (balance.Reading, error) {
	c.keys = append(c.keys, req.Key)
	return c.reading, c.err
}

func TestSamplerStoresTheInstanceAndEachSubject(t *testing.T) {
	reader := &countingReader{reading: balance.Reading{RemainingUSD: 5}}
	bs := &fakeBalanceStore{}
	sampler := admin.BalanceSampler{
		Reader: reader, Store: bs,
		Subjects: &fakeSubjectKeys{
			subjects: []string{"auth0|a", "auth0|b"},
			keys:     map[string]string{"auth0|a": "sk-a"},
		},
		Instance: admin.InstanceBalance{Provider: "openuncensored", Kind: "openuncensored", Key: "sk-instance"},
	}
	sampler.Run(runOnce(t))
	if len(bs.records) != 2 {
		t.Fatalf("records = %d, want the instance reading and the one subject with a key", len(bs.records))
	}
	if bs.records[0].Subject != "" || bs.records[0].Source != "scheduled" {
		t.Fatalf("first record = %+v, want the instance sample", bs.records[0])
	}
	if bs.records[1].Subject != "auth0|a" {
		t.Fatalf("second record = %+v", bs.records[1])
	}
}

func TestSamplerSkipsWithNoInstanceKey(t *testing.T) {
	reader := &countingReader{}
	bs := &fakeBalanceStore{}
	admin.BalanceSampler{
		Reader: reader, Store: bs,
		Subjects: &fakeSubjectKeys{subjects: []string{"auth0|a"}, keys: map[string]string{"auth0|a": "sk-a"}},
		Instance: admin.InstanceBalance{Provider: "openuncensored", Kind: "openuncensored"},
	}.Run(runOnce(t))
	if len(reader.keys) != 1 || reader.keys[0] != "sk-a" {
		t.Fatalf("read with keys %v, want only the subject's own", reader.keys)
	}
}

func TestSamplerKeepsGoingAfterAFailedRead(t *testing.T) {
	bs := &fakeBalanceStore{}
	admin.BalanceSampler{
		Reader: &countingReader{err: errors.New("upstream 502")}, Store: bs,
		Instance: admin.InstanceBalance{Provider: "openuncensored", Kind: "openuncensored", Key: "sk-instance"},
	}.Run(runOnce(t))
	if len(bs.records) != 0 {
		t.Fatalf("records = %+v, want none after a failed read", bs.records)
	}
}

func TestSamplerDoesNothingWithoutAReader(t *testing.T) {
	bs := &fakeBalanceStore{}
	admin.BalanceSampler{Store: bs}.Run(runOnce(t))
	if len(bs.records) != 0 {
		t.Fatal("a sampler with no reader stored something")
	}
}

func runOnce(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	t.Cleanup(cancel)
	return ctx
}
