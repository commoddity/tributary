package research

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/search"
)

var (
	yes = true
	no  = false
)

func heldKinds(kinds ...string) search.Facets {
	facets := search.Facets{}
	for _, kind := range kinds {
		facets.Kinds = append(facets.Kinds, search.FacetKind{Kind: kind, Count: 3})
	}
	return facets
}

func TestResolveJobScopeDefaultsToEveryHeldKindExceptOther(t *testing.T) {
	facets := heldKinds("article", "book", "other", "report")
	got, err := ResolveJobScope(JobScopeRequest{Kinds: nil}, facets)
	if err != nil {
		t.Fatalf("an omitted scope must resolve: %v", err)
	}
	want := []string{"article", "book", "report"}
	if !slices.Equal(got.Kinds, want) {
		t.Fatalf("kinds = %v, want %v", got.Kinds, want)
	}
	if !got.IncludeJournalism {
		t.Fatal("an omitted scope must include news outlets")
	}
	if !got.RangeStated {
		t.Fatal("an omitted scope must count as a stated range, so it is never refused")
	}
	if got.PublishedAfter != nil || got.PublishedBefore != nil {
		t.Fatal("an omitted scope carried a date bound")
	}
}

func TestResolveJobScopeKeepsWhatTheReaderChose(t *testing.T) {
	facets := heldKinds("article", "book")
	after := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	exclude := false
	got, err := ResolveJobScope(JobScopeRequest{
		Kinds: []string{"book"}, IncludeJournalism: &exclude,
		PublishedAfter: &after, RangeStated: &yes,
	}, facets)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Kinds, []string{"book"}) {
		t.Fatalf("kinds = %v, want [book]", got.Kinds)
	}
	if got.IncludeJournalism {
		t.Fatal("an explicit exclude was dropped")
	}
	if got.PublishedAfter == nil || !got.PublishedAfter.Equal(after) {
		t.Fatalf("published_after = %v", got.PublishedAfter)
	}
}

func TestOmittingTheNewsFieldIncludesNews(t *testing.T) {
	got, err := ResolveJobScope(JobScopeRequest{Kinds: []string{"book"}, RangeStated: &yes}, heldKinds("book"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.IncludeJournalism {
		t.Fatal("an omitted news field must include news outlets")
	}
	include := true
	got, err = ResolveJobScope(JobScopeRequest{Kinds: []string{"book"}, IncludeJournalism: &include, RangeStated: &yes}, heldKinds("book"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.IncludeJournalism {
		t.Fatal("an explicit include was dropped")
	}
}

func TestResolveJobScopeReadsTheThreeWayNewsChoice(t *testing.T) {
	facets := heldKinds("article", "book")
	facets.Counts.Journalism = 2
	cases := []struct {
		mode        string
		wantMode    string
		wantInclude bool
	}{
		{mode: store.NewsAll, wantMode: store.NewsAll, wantInclude: true},
		{mode: store.NewsOnly, wantMode: store.NewsOnly, wantInclude: true},
		{mode: store.NewsExclude, wantMode: store.NewsExclude, wantInclude: false},
		{mode: "", wantMode: store.NewsAll, wantInclude: true},
	}
	for _, c := range cases {
		got, err := ResolveJobScope(JobScopeRequest{
			Kinds: []string{"book"}, NewsMode: c.mode, RangeStated: &yes,
		}, facets)
		if err != nil {
			t.Fatalf("mode %q was refused: %v", c.mode, err)
		}
		if got.NewsMode != c.wantMode {
			t.Fatalf("mode %q resolved to %q", c.mode, got.NewsMode)
		}
		if got.IncludeJournalism != c.wantInclude {
			t.Fatalf("mode %q set include_journalism to %v", c.mode, got.IncludeJournalism)
		}
	}

	exclude := false
	got, err := ResolveJobScope(JobScopeRequest{
		Kinds: []string{"book"}, IncludeJournalism: &exclude, RangeStated: &yes,
	}, facets)
	if err != nil {
		t.Fatal(err)
	}
	if got.NewsMode != store.NewsExclude {
		t.Fatalf("an explicit exclude resolved to mode %q", got.NewsMode)
	}
}

func TestResolveJobScopeRefusesAnUnknownNewsMode(t *testing.T) {
	_, err := ResolveJobScope(JobScopeRequest{
		Kinds: []string{"book"}, NewsMode: "some", RangeStated: &yes,
	}, heldKinds("book"))
	if !errors.Is(err, ErrScopeUnknownNewsMode) {
		t.Fatalf("an unknown news mode returned %v, want ErrScopeUnknownNewsMode", err)
	}
}

func TestResolveJobScopeRefusesBadShapes(t *testing.T) {
	facets := heldKinds("article", "book")
	after := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		req  JobScopeRequest
		want error
	}{
		{
			name: "no kinds at all",
			req:  JobScopeRequest{Kinds: []string{}, RangeStated: &yes},
			want: ErrScopeEmptyKinds,
		},
		{
			name: "other is never searched",
			req:  JobScopeRequest{Kinds: []string{"book", "other"}, RangeStated: &yes},
			want: ErrScopeOtherKind,
		},
		{
			name: "a kind the library does not hold",
			req:  JobScopeRequest{Kinds: []string{"book", "documentary"}, RangeStated: &yes},
			want: ErrScopeUnknownKind,
		},
		{
			name: "a repeated kind",
			req:  JobScopeRequest{Kinds: []string{"book", "book"}, RangeStated: &yes},
			want: ErrScopeRepeatedKind,
		},
		{
			name: "an inverted range",
			req:  JobScopeRequest{Kinds: []string{"book"}, PublishedAfter: &after, PublishedBefore: &before, RangeStated: &yes},
			want: ErrScopeInvertedRange,
		},
		{
			name: "a bound with the range not stated",
			req:  JobScopeRequest{Kinds: []string{"book"}, PublishedAfter: &after, RangeStated: &no},
			want: ErrScopeRangeSilent,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ResolveJobScope(tt.req, facets)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestResolveJobScopeRefusalNamesWhatIsMissing(t *testing.T) {
	facets := heldKinds("article")
	_, err := ResolveJobScope(JobScopeRequest{Kinds: []string{"book"}, RangeStated: &yes}, facets)
	if err == nil {
		t.Fatal("an unheld kind was accepted")
	}
	if !strings.Contains(err.Error(), "book") {
		t.Fatalf("the refusal does not name the kind: %v", err)
	}
}

func TestDefaultScopeIncludesNewsAndStatesTheRange(t *testing.T) {
	scope := store.DefaultScope()
	if !scope.IncludeJournalism || !scope.RangeStated {
		t.Fatalf("DefaultScope = %+v, want news included and the range stated", scope)
	}
}

func TestResolveJobScopeRefusesNewsOnlyWithoutJournalism(t *testing.T) {
	facets := heldKinds("article", "book")
	_, err := ResolveJobScope(JobScopeRequest{
		Kinds: []string{"article"}, NewsMode: store.NewsOnly, RangeStated: &yes,
	}, facets)
	if !errors.Is(err, ErrScopeNoJournalism) {
		t.Fatalf("err = %v, want ErrScopeNoJournalism", err)
	}
}

func TestResolveJobScopeAcceptsNewsOnlyWithJournalism(t *testing.T) {
	facets := heldKinds("article", "book")
	facets.Counts.Journalism = 2
	got, err := ResolveJobScope(JobScopeRequest{
		Kinds: []string{"article"}, NewsMode: store.NewsOnly, RangeStated: &yes,
	}, facets)
	if err != nil {
		t.Fatalf("news only with journalism was refused: %v", err)
	}
	if got.NewsMode != store.NewsOnly {
		t.Fatalf("news mode = %q, want only", got.NewsMode)
	}
}

func TestResolveJobScopeRefusesExcludeWhenOnlyJournalismChosen(t *testing.T) {
	facets := search.Facets{
		Kinds:  []search.FacetKind{{Kind: "article", Count: 5}},
		Counts: search.FacetCounts{Documents: 5, Journalism: 5},
	}
	_, err := ResolveJobScope(JobScopeRequest{
		Kinds: []string{"article"}, NewsMode: store.NewsExclude, RangeStated: &yes,
	}, facets)
	if !errors.Is(err, ErrScopeOnlyJournalism) {
		t.Fatalf("err = %v, want ErrScopeOnlyJournalism", err)
	}
}

func TestResolveJobScopeAllowsExcludeWhenSomeNonJournalismRemains(t *testing.T) {
	facets := search.Facets{
		Kinds:  []search.FacetKind{{Kind: "article", Count: 8}},
		Counts: search.FacetCounts{Documents: 8, Journalism: 5},
	}
	if _, err := ResolveJobScope(JobScopeRequest{
		Kinds: []string{"article"}, NewsMode: store.NewsExclude, RangeStated: &yes,
	}, facets); err != nil {
		t.Fatalf("a mixed kind was refused for excluding news: %v", err)
	}
}
