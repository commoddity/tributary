package corpus

import (
	"strings"
	"testing"

	"github.com/go-richdoc/richdoc"
)

func TestHTMLHeadingHelpersRejectBoilerplate(t *testing.T) {
	if !isCaptionHeading("Chart 1. Nonfinancial and Financial Corporate Debt") {
		t.Fatal("chart caption must be rejected")
	}
	if !isCaptionHeading("Table 1: Years to Recover Job Losses") {
		t.Fatal("table caption must be rejected")
	}
	if !isNotesHeading("Notes ↩") {
		t.Fatal("notes heading must be rejected")
	}
	if !isAuthorBioHeading("Atilio Borón") {
		t.Fatal("author bio heading must be rejected")
	}
	if isCaptionHeading("What Today's Stagnation Looks Like") {
		t.Fatal("ordinary heading wrongly rejected")
	}
}

func TestDropBoilerplateParagraphs(t *testing.T) {
	paras := []string{
		"Opening prose paragraph with a real sentence long enough to read.",
		"Second prose paragraph that continues the argument in detail.",
		"Kit Klarenberg",
		"Kit Klarenberg is an investigative journalist exploring the role of intelligence services.",
		"Share this story",
	}
	got := dropBoilerplateParagraphs(paras)
	if len(got) != 2 {
		t.Fatalf("got %d paragraphs %q, want 2", len(got), got)
	}
	joined := strings.Join(got, " ")
	for _, bad := range []string{"Kit Klarenberg", "Share this story"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("boilerplate %q remained: %q", bad, joined)
		}
	}
}

func TestDropBoilerplateParagraphsDropsEndnotesTail(t *testing.T) {
	paras := []string{
		"Body prose stays.",
		"Notes",
		"↩Lukács, The Destruction of Reason, 851.",
		"↩Adrienne Rich, Natural Resources.",
	}
	got := dropBoilerplateParagraphs(paras)
	if len(got) != 1 || got[0] != "Body prose stays." {
		t.Fatalf("got %q, want the body paragraph only", got)
	}
}

func TestSectionTitleMatches(t *testing.T) {
	cases := []struct {
		text, title string
		want        bool
	}{
		{"Publisher's Note", "Publisher's Note", true},
		{"THE DISCUSSION", "The Discussion", true},
		{"ON THE DEATH OF LENIN1", "ON THE DEATH OF LENIN", true},
		{"Original Preface", "The German ideology", false},
	}
	for _, tc := range cases {
		if got := sectionTitleMatches(tc.text, tc.title); got != tc.want {
			t.Fatalf("sectionTitleMatches(%q, %q) = %v, want %v", tc.text, tc.title, got, tc.want)
		}
	}
}

func TestSectionsFromRichdocFoldsHeadingStack(t *testing.T) {
	doc := &richdoc.Document{Blocks: []richdoc.Block{
		richdoc.Heading{Level: 1, Inlines: []richdoc.Inline{richdoc.Text{Value: "Main Title"}}},
		richdoc.Heading{Level: 1, Inlines: []richdoc.Inline{richdoc.Text{Value: "Subtitle"}}},
		richdoc.Heading{Level: 3, Inlines: []richdoc.Inline{richdoc.Text{Value: "Author Name"}}},
		richdoc.Paragraph{Inlines: []richdoc.Inline{richdoc.Text{Value: "Real body prose for the chapter."}}},
	}}
	sections := sectionsFromRichdoc(doc)
	if len(sections) != 1 {
		t.Fatalf("sections = %d, want 1 folded title", len(sections))
	}
	if sections[0].Title != "Main Title" {
		t.Fatalf("title = %q, want most prominent heading", sections[0].Title)
	}
	if strings.Contains(sections[0].Text, "Main Title") {
		t.Fatalf("title repeated in body: %q", sections[0].Text)
	}
}

func TestSectionsFromRichdocDemotesWrappedBodyLines(t *testing.T) {
	doc := &richdoc.Document{Blocks: []richdoc.Block{
		richdoc.Heading{Level: 2, Inlines: []richdoc.Inline{richdoc.Text{Value: "The Book"}}},
		richdoc.Heading{Level: 6, Inlines: []richdoc.Inline{richdoc.Text{Value: "This body line starts lowercase and was styled as a heading by the PDF."}}},
		richdoc.Heading{Level: 6, Inlines: []richdoc.Inline{richdoc.Text{Value: "And this line ends with a hyphen-"}}},
		richdoc.Paragraph{Inlines: []richdoc.Inline{richdoc.Text{Value: "wrapped across a page break into the real paragraph."}}},
		richdoc.Paragraph{Inlines: []richdoc.Inline{richdoc.Text{Value: "A second paragraph under the same chapter."}}},
	}}
	sections := sectionsFromRichdoc(doc)
	if len(sections) != 1 {
		t.Fatalf("sections = %d, want 1 chapter; titles = %v", len(sections), titlesOf(sections))
	}
	if !strings.Contains(sections[0].Text, "starts lowercase") || !strings.Contains(sections[0].Text, "ends with a hyphen-") {
		t.Fatalf("demoted prose missing from section text: %q", sections[0].Text)
	}
}

func titlesOf(sections []Section) []string {
	out := make([]string, len(sections))
	for i, s := range sections {
		out[i] = s.Title
	}
	return out
}

func TestIsApparatusDocDropsFollowLibraryPromo(t *testing.T) {
	d := spineDoc{entry: "EPUB/xhtml/follow_library_promo.xhtml", text: `EXPLORE THE LIBRARY "Reading should be encouraged at all times" - Che Guevara`}
	if !isApparatusDoc(d) {
		t.Fatal("follow_library_promo.xhtml must be dropped as apparatus")
	}
	other := spineDoc{entry: "EPUB/xhtml/follow_library_promo.xhtml", text: "EXPLORE THE LIBRARY"}
	if !isApparatusDoc(other) {
		t.Fatal("Explore the Library must be dropped even when renamed")
	}
}

func TestTrailingNoteSectionUsesHeadingTitle(t *testing.T) {
	d := spineDoc{
		heading:           "Footnotes",
		text:              "Footnotes Editorial Note fn1 Fidel is referring to the Congo, Africa.",
		paragraphs:        []string{"Footnotes", "Editorial Note", "fn1 Fidel is referring to the Congo, Africa."},
		paragraphHeadings: []int{0, 1},
	}
	sec := trailingNoteSection(d, 2)
	if sec.Title != "Footnotes" {
		t.Fatalf("title = %q, want the document heading Footnotes", sec.Title)
	}
	for _, idx := range sec.ParagraphHeadings {
		if idx == 0 {
			t.Fatalf("offset-0 footnotes title remained a heading: %v", sec.ParagraphHeadings)
		}
	}
}
