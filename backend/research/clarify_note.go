// The one line a reduced clarification carries: how much of the report's evidence it
// read. It goes into the stored content, because the stored answer is all a reload has.

package research

import (
	"github.com/commoddity/tributary/backend/clarify"
)

func reducedSetNote(sel clarify.Selection) string {
	return clarify.ReducedSetNote(sel)
}
