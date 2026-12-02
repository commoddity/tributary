package embed

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/commoddity/tributary/internal/chunk"
)

func TestFormatQuery(t *testing.T) {
	tests := []struct {
		name        string
		instruction string
		query       string
		want        string
		wantErr     bool
	}{
		{name: "spaced format", instruction: "Find it", query: "Where is it?", want: "Instruct: Find it\nQuery: Where is it?"},
		{name: "empty query", instruction: "Find it", query: "", wantErr: true},
		{name: "blank query", instruction: "Find it", query: " \t", wantErr: true},
		{name: "empty instruction", instruction: "", query: "q", wantErr: true},
		{name: "instruction with newline", instruction: "Find\nit", query: "q", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FormatQuery(tt.instruction, tt.query)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("FormatQuery = %q, want error", got)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("FormatQuery = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func norm(v []float32) float64 {
	var s float64
	for _, x := range v {
		s += float64(x) * float64(x)
	}
	return math.Sqrt(s)
}

func TestFake(t *testing.T) {
	ctx := t.Context()
	f := NewFake("Find it")
	got, err := f.EmbedDocuments(ctx, []string{"alpha", "beta", "alpha"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || len(got[0]) != Dimensions {
		t.Fatalf("shape = %d x %d", len(got), len(got[0]))
	}
	if !slices.Equal(got[0], got[2]) {
		t.Fatal("same text gave different vectors")
	}
	if slices.Equal(got[0], got[1]) {
		t.Fatal("different text gave the same vector")
	}
	for i, v := range got {
		if math.Abs(norm(v)-1) > 1e-5 {
			t.Fatalf("vector %d norm = %v", i, norm(v))
		}
	}
	if len(f.Calls) != 1 || !slices.Equal(f.Calls[0], []string{"alpha", "beta", "alpha"}) {
		t.Fatalf("Calls = %v", f.Calls)
	}

	q, err := f.EmbedQuery(ctx, "Where?")
	if err != nil {
		t.Fatal(err)
	}
	formatted, _ := FormatQuery("Find it", "Where?")
	want, _ := f.EmbedDocuments(ctx, []string{formatted})
	if !slices.Equal(q, want[0]) {
		t.Fatal("EmbedQuery did not hash the formatted string")
	}
	if !slices.Equal(f.QueryCalls, []string{"Where?"}) {
		t.Fatalf("QueryCalls = %v", f.QueryCalls)
	}

	boom := errors.New("boom")
	f.Err = boom
	if _, err := f.EmbedDocuments(ctx, []string{"gamma"}); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if last := f.Calls[len(f.Calls)-1]; !slices.Equal(last, []string{"gamma"}) {
		t.Fatalf("failed call not recorded: %v", f.Calls)
	}
	if _, err := f.EmbedQuery(ctx, "again"); !errors.Is(err, boom) {
		t.Fatalf("query err = %v, want boom", err)
	}
	if f.QueryCalls[len(f.QueryCalls)-1] != "again" {
		t.Fatalf("failed query not recorded: %v", f.QueryCalls)
	}
}

func TestCosine(t *testing.T) {
	tests := []struct {
		name    string
		a, b    []float32
		want    float64
		wantErr bool
	}{
		{name: "parallel", a: []float32{1, 2, 3}, b: []float32{2, 4, 6}, want: 1},
		{name: "orthogonal", a: []float32{1, 0}, b: []float32{0, 1}, want: 0},
		{name: "zero vector", a: []float32{0, 0}, b: []float32{1, 0}, wantErr: true},
		{name: "nan", a: []float32{float32(math.NaN()), 1}, b: []float32{1, 0}, wantErr: true},
		{name: "length mismatch", a: []float32{1, 0}, b: []float32{1}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Cosine(tt.a, tt.b)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Cosine = %v, want error", got)
				}
				return
			}
			if err != nil || math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("Cosine = %v, %v; want %v", got, err, tt.want)
			}
		})
	}
}

func TestCompatible(t *testing.T) {
	if !Compatible(0.99) {
		t.Fatal("0.99 should be compatible")
	}
	if Compatible(math.Nextafter(0.99, 0)) {
		t.Fatal("just below 0.99 should not be compatible")
	}
	if MinCompatibleCosine != 0.99 {
		t.Fatalf("MinCompatibleCosine = %v", MinCompatibleCosine)
	}
}

// stub returns vec(text) for every input and records which method saw it.
type stub struct {
	vec     func(text string) []float32
	docs    [][]string
	queries []string
}

func (s *stub) EmbedDocuments(_ context.Context, texts []string) ([][]float32, error) {
	s.docs = append(s.docs, texts)
	out := make([][]float32, len(texts))
	for i, text := range texts {
		out[i] = s.vec(text)
	}
	return out, nil
}

func (s *stub) EmbedQuery(_ context.Context, query string) ([]float32, error) {
	s.queries = append(s.queries, query)
	return s.vec("query:" + query), nil
}

func TestCheck(t *testing.T) {
	docs := []string{"d1", "d2"}
	queries := []string{"q1"}
	same := func(string) []float32 { return []float32{1, 0} }
	// cos(theta) = 0.98 against {1, 0}.
	tilted := func(text string) []float32 {
		if text == "d2" {
			return []float32{0.98, float32(math.Sqrt(1 - 0.98*0.98))}
		}
		return []float32{1, 0}
	}

	t.Run("identical vectors pass", func(t *testing.T) {
		local, bulk := &stub{vec: same}, &stub{vec: same}
		got, err := Check(t.Context(), local, bulk, docs, queries)
		if err != nil || !Compatible(got) {
			t.Fatalf("Check = %v, %v", got, err)
		}
		for _, s := range []*stub{local, bulk} {
			if len(s.docs) != 1 || !slices.Equal(s.docs[0], docs) {
				t.Fatalf("docs calls = %v", s.docs)
			}
			if !slices.Equal(s.queries, queries) {
				t.Fatalf("query calls = %v", s.queries)
			}
		}
	})
	t.Run("pair at 0.98 refuses", func(t *testing.T) {
		got, err := Check(t.Context(), &stub{vec: same}, &stub{vec: tilted}, docs, queries)
		if err != nil {
			t.Fatal(err)
		}
		if Compatible(got) || math.Abs(got-0.98) > 1e-6 {
			t.Fatalf("min = %v, want 0.98", got)
		}
	})
}

func TestCompatibilityTexts(t *testing.T) {
	docs, queries, err := CompatibilityTexts(3072)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 3 || len(queries) != 2 {
		t.Fatalf("got %d docs, %d queries", len(docs), len(queries))
	}
	n, err := chunk.Count(docs[2])
	if err != nil {
		t.Fatal(err)
	}
	if n <= 3072-64 || n > 3072 {
		t.Fatalf("near-limit doc has %d tokens", n)
	}
}
