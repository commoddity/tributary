package research

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/clarify"
)

func TestReducedSetNoteNamesTheOmittedCount(t *testing.T) {
	tests := []struct {
		name string
		sel  clarify.Selection
		want string
	}{
		{
			name: "a reduced report follow-up names what it read",
			sel:  clarify.Selection{ReportCited: 57, ReportSupplied: 40},
			want: "Limit: this answer read 40 of the report's 57 cited passages",
		},
		{
			name: "a full set carries no line",
			sel:  clarify.Selection{ReportCited: 57, ReportSupplied: 57},
			want: "",
		},
		{
			name: "a corpus answer carries no line",
			sel:  clarify.Selection{Scope: clarify.ScopeCorpus, Supplied: 5, Omitted: 2},
			want: "",
		},
		{
			name: "an empty report carries no line",
			sel:  clarify.Selection{},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := reducedSetNote(tt.sel)
			if tt.want == "" {
				if got != "" {
					t.Fatalf("note = %q, want none", got)
				}
				return
			}
			if !strings.HasPrefix(got, tt.want) {
				t.Fatalf("note = %q, want it to start %q", got, tt.want)
			}
			if !strings.Contains(got, "an absence here is not evidence about the report") {
				t.Fatalf("note = %q, want it to say an absence is not evidence", got)
			}
		})
	}
}
