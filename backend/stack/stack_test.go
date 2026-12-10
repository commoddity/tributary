package stack

import (
	"log/slog"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func TestNewRetriever_nilStore(t *testing.T) {
	ret, err := NewRetriever(config.Config{}, nil, nil, slog.DiscardHandler)
	if err != nil {
		t.Fatal(err)
	}
	if ret != nil {
		t.Fatal("nil store should yield nil retriever")
	}
}

func TestNewRetrieverWithKeep_override(t *testing.T) {
	cfg := config.Config{SearchKeep: 10}
	// Without a real store this only checks the constructor tolerates keep override;
	// nil store still returns nil retriever.
	ret, err := NewRetrieverWithKeep(cfg, nil, nil, slog.DiscardHandler, 20)
	if err != nil {
		t.Fatal(err)
	}
	if ret != nil {
		t.Fatal("nil store should yield nil retriever")
	}
}
