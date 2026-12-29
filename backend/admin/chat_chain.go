package admin

// ChatChainControl reads and changes the live chat model without a restart.
type ChatChainControl interface {
	ChatHead() (provider, model string)
	ChatModels() []string
	PricedChatModels() []string
	SetChatModel(name string) error
}
