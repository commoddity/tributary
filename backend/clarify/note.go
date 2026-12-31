package clarify

import "fmt"

// ReducedSetNote is the one line a reduced clarification carries: how much of the
// report's evidence it read. It goes into the stored content, because the stored
// answer is all a reload has, and it is appended by the server rather than written
// by the model.
func ReducedSetNote(sel Selection) string {
	if sel.ReportCited <= 0 || sel.ReportSupplied >= sel.ReportCited {
		return ""
	}
	return fmt.Sprintf("Limit: this answer read %d of the report's %d cited passages; the rest were "+
		"left out for length, so an absence here is not evidence about the report.",
		sel.ReportSupplied, sel.ReportCited)
}
