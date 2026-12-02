package chat

// Passage is one numbered context block supplied to the answer model.
type Passage struct {
	Number int
	Text   string
}
