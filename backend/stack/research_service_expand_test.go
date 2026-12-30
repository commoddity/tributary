package stack

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

type stackExpandRetriever struct {
	text string
	err  error
}

func (r *stackExpandRetriever) Search(context.Context, search.SearchRequest) (search.SearchResponse, error) {
	return search.SearchResponse{}, nil
}

func (r *stackExpandRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, errors.New("not used")
}

func (r *stackExpandRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	if r.err != nil {
		return reading.Unit{}, r.err
	}
	return reading.Unit{Text: r.text}, nil
}

func (r *stackExpandRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, errors.New("not used")
}

func (r *stackExpandRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

func TestNewResearchService_writerPassageTextExpandsTheParentSection(t *testing.T) {
	st, err := store.Open(context.Background(), "postgres://u:p@127.0.0.1:1/none?sslmode=disable")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	retriever := &stackExpandRetriever{text: "the parent section text"}
	svc, svcErr := NewResearchService(config.Config{SearchKeep: 12}, st, retriever, &model.Chain{}, slog.DiscardHandler)
	if svcErr != nil {
		t.Fatalf("wire the service: %v", svcErr)
	}
	got, ok := svc.Writer.PassageText(context.Background(), 42)
	if !ok || !strings.Contains(got, "the parent section text") {
		t.Fatalf("PassageText = %q, %v; want the expanded parent section", got, ok)
	}
}
