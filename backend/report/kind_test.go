package report

import (
	"bytes"
	"strings"
	"testing"
)

func withKinds(r Report, kind string) Report {
	out := r
	out.Sections = make([]Section, len(r.Sections))
	copy(out.Sections, r.Sections)
	for i := range out.Sections {
		out.Sections[i].ID = "A Study of Uneven Growth"
		out.Sections[i].Kind = kind
	}
	return out
}

func withoutKinds(r Report) Report {
	out := r
	out.Sections = make([]Section, len(r.Sections))
	copy(out.Sections, r.Sections)
	for i := range out.Sections {
		out.Sections[i].ID = ""
		out.Sections[i].Kind = ""
	}
	return out
}

func TestASectionKindChangesNoExport(t *testing.T) {
	for _, kind := range []string{"work", "period", "sub_question"} {
		t.Run(kind, func(t *testing.T) {
			base := withoutKinds(sample())
			kinded := withKinds(sample(), kind)

			if got, want := kinded.Markdown(), base.Markdown(); got != want {
				t.Fatalf("markdown differs when a section carries kind %q:\n%s", kind, got)
			}
			if got, want := kinded.PrintHTML(), base.PrintHTML(); got != want {
				t.Fatalf("print page differs when a section carries kind %q", kind)
			}
			gotEPUB, err := kinded.EPUB()
			if err != nil {
				t.Fatal(err)
			}
			wantEPUB, err := base.EPUB()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(gotEPUB, wantEPUB) {
				t.Fatalf("EPUB bytes differ when a section carries kind %q", kind)
			}
		})
	}
}

func TestACombinedReportExportsTheSameWhateverItsKinds(t *testing.T) {
	first := sample()
	second := sample()
	second.Question = "How did the practice change?"
	second.Sections = []Section{{
		ID: "after independence", Kind: "period", Title: "What changed",
		Blocks: []Block{{Text: "It settled [1].", Footnotes: []int{1}}},
	}}
	second.Sources = nil

	plain := withoutKinds(Combine([]Turn{
		{Question: first.Question, Summary: first.Summary, Sections: withoutKinds(first).Sections, Sources: first.Sources, OpenQuestions: first.OpenQuestions},
		{Question: second.Question, Summary: second.Summary, Sections: withoutKinds(second).Sections, Sources: second.Sources, OpenQuestions: second.OpenQuestions},
	}))
	kinded := Combine([]Turn{
		{Question: first.Question, Summary: first.Summary, Sections: first.Sections, Sources: first.Sources, OpenQuestions: first.OpenQuestions},
		{Question: second.Question, Summary: second.Summary, Sections: second.Sections, Sources: second.Sources, OpenQuestions: second.OpenQuestions},
	})

	if got, want := kinded.Markdown(), plain.Markdown(); got != want {
		t.Fatalf("a compiled markdown report differs when its sections carry kinds:\n%s", got)
	}
	if got, want := kinded.PrintHTML(), plain.PrintHTML(); got != want {
		t.Fatal("a compiled print page differs when its sections carry kinds")
	}
	gotEPUB, err := kinded.EPUB()
	if err != nil {
		t.Fatal(err)
	}
	wantEPUB, err := plain.EPUB()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotEPUB, wantEPUB) {
		t.Fatal("a compiled EPUB differs when its sections carry kinds")
	}
}

func TestACombinedReportKeepsTheKindOfEachSection(t *testing.T) {
	combined := Combine([]Turn{{
		Question: "How did the term change?",
		Sections: []Section{{ID: "after independence", Kind: "period", Title: "What changed"}},
	}})
	if len(combined.Sections) != 2 {
		t.Fatalf("sections = %d, want the turn's chapter and its one section", len(combined.Sections))
	}
	chapter, section := combined.Sections[0], combined.Sections[1]
	if chapter.Level != 1 || !strings.Contains(chapter.Title, "How did the term change?") {
		t.Fatalf("the chapter is wrong: %+v", chapter)
	}
	if section.Kind != "period" {
		t.Fatalf("the compiled section lost its kind: %q", section.Kind)
	}
	if !strings.Contains(section.Title, "What changed") {
		t.Fatalf("the compiled section lost its title: %q", section.Title)
	}
}
