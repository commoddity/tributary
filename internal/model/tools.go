package model

// ToolCall is one model-requested tool invocation.
type ToolCall struct {
	Name      string
	Arguments string
}

// Chat tool names used by the quick-chat engine.
const (
	ToolSearch = "search"
	ToolExpand = "expand"
)

// Live Genkit tool loops must replay resp.History() unchanged on thinking models (see genkit.mdc).
