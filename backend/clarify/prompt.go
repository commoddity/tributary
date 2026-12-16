package clarify

// PromptText fills the answer template with the numbered passages, the selection
// sentence and the question.
func PromptText(tmpl, question string, in Context) string {
	return answerPrompt(tmpl, question, in)
}

// PromptBytes is the byte length of the prompt PromptText would build, the same
// byte measure usage.Estimator sizes a reservation from.
func PromptBytes(tmpl, question string, in Context) int {
	return len(PromptText(tmpl, question, in))
}
