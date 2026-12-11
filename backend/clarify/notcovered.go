package clarify

// NotCoveredAnswer is returned when no verified citation survives.
//
// It names nothing, because it is emitted when retrieval found nothing to name:
// the engine has no works to point at, and inventing them would be worse than the
// vague sentence. The answer prompt asks the model to name what it checked when
// it can; this constant is the code-side fallback for when it cannot cite at all.
const NotCoveredAnswer = "No passage in the indexed sources supports an answer to this question."
