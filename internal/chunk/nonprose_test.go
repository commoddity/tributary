package chunk

import "testing"

// TestIsNonProse covers the section titles that made a book's index outrank its
// argument, and the real chapter titles that must survive.
//
// The failure: a question about How Europe Underdeveloped Africa returned "the
// corpus did not yield a usable passage" because the alphabetical index names
// every term a query could contain and can never answer one. These cases are the
// book's actual section titles, so the list is checked against the data that
// exposed it rather than invented strings.
func TestIsNonProse(t *testing.T) {
	apparatus := [][]string{
		{"Index"},
		{"Contents"},
		{"Table of Contents"},
		{"Guide to Further Reading"},
		{"Bibliography"},
		{"Notes"},
		{"Back Matter", "Index"},
		{"Contents."},
		{"Index:"},
		{"5 Index"},
		{"APPENDIX — NOTES"},
	}
	for _, path := range apparatus {
		if !IsNonProse(path) {
			t.Errorf("IsNonProse(%q) = false, want true", path)
		}
	}

	// The book's real chapters, and headings that merely contain an apparatus
	// word. Excluding a chapter is the failure mode this must not have.
	prose := [][]string{
		{"5"},
		{"6"},
		{"Introduction"},
		{"Foreword"},
		{"Preface"},
		{"Postscript"},
		{"Africa's Contribution to the Capitalist Development of Europe"},
		{"Contents of Capital"},
		{"Notes on the Text"},
		{"Notes toward a Theory of Underdevelopment"},
		{},
		nil,
	}
	for _, path := range prose {
		if IsNonProse(path) {
			t.Errorf("IsNonProse(%q) = true, want false", path)
		}
	}
}

// TestNonProseTitlesIsSortedAndShared pins the contract the SQL relies on: the
// list is a stable sorted slice, and it is derived from the same map IsNonProse
// reads, so ingest and search cannot drift apart.
func TestNonProseTitlesIsSortedAndShared(t *testing.T) {
	titles := NonProseTitles()
	if len(titles) != len(nonProseTitles) {
		t.Fatalf("titles = %d, map = %d", len(titles), len(nonProseTitles))
	}
	for i := 1; i < len(titles); i++ {
		if titles[i-1] > titles[i] {
			t.Fatalf("titles are not sorted at %d: %q then %q", i, titles[i-1], titles[i])
		}
	}
	for _, title := range titles {
		if !IsNonProse([]string{title}) {
			t.Fatalf("NonProseTitles lists %q but IsNonProse rejects it", title)
		}
	}
}
