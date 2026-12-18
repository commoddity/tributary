package research

import "testing"

func TestShapeForNamesTheKeyEachMethodTitlesItsSectionsWith(t *testing.T) {
	cases := map[string]struct {
		key      string
		everyOne bool
	}{
		methodCompareSources:    {key: sectionKindWork, everyOne: true},
		methodTimeline:          {key: sectionKindPeriod},
		methodLiteratureReview:  {key: sectionKindSubQuestion},
		simpleRetrievalMethod:   {key: sectionKindSubQuestion},
		"a method nobody added": {key: sectionKindSubQuestion},
	}
	for method, want := range cases {
		got := shapeFor(method)
		if got.sectionKey != want.key || got.everyWorkRead != want.everyOne {
			t.Errorf("shapeFor(%q) = %+v, want %+v", method, got, want)
		}
	}
}

func TestShapeForIgnoresCaseAndSpaceAroundAMethodName(t *testing.T) {
	if got := shapeFor("  Compare-Sources "); got.sectionKey != sectionKindWork {
		t.Fatalf("a method name with padding lost its shape: %+v", got)
	}
}

func TestOnlyAComparisonReadsEveryWork(t *testing.T) {
	for _, method := range []string{methodTimeline, methodLiteratureReview, simpleRetrievalMethod} {
		if shapeFor(method).everyWorkRead {
			t.Fatalf("%s demands every work read, which only a comparison does", method)
		}
	}
}
