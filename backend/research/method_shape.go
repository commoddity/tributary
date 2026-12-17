// This file answers one question: what a method demands of a report's sections and of
// the search that feeds them. A new method declares its shape here rather than adding
// a switch arm in the writer and the harvest separately.
package research

import "strings"

type methodShape struct {
	sectionKey    string
	everyWorkRead bool
}

// simpleRetrievalMethod is the direct-answer method: no plan card or review loop.
const simpleRetrievalMethod = "simple-retrieval"

func shapeFor(method string) methodShape {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case methodCompareSources:
		return methodShape{sectionKey: sectionKindWork, everyWorkRead: true}
	case methodTimeline:
		return methodShape{sectionKey: sectionKindPeriod}
	case simpleRetrievalMethod:
		return methodShape{sectionKey: sectionKindSubQuestion}
	default:
		return methodShape{sectionKey: sectionKindSubQuestion}
	}
}
