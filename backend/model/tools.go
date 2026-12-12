package model

// ToolCall is one model-requested tool invocation.
//
// No answer path declares tools today: the clarification makes one generation call, and
// the harvest runs its own two-stage prompt loop. The type stays because a response can
// still carry tool calls and the chain has to recognise them.
type ToolCall struct {
	Name      string
	Arguments string
}
