package admin

import (
	"context"
	"strings"
)

// ChatChainControl reads and changes the live chat model and router without a
// restart. Every method is safe to call while calls are in flight.
type ChatChainControl interface {
	ChatHead() (provider, model string)
	ChatModels() []string
	PricedChatModels() []string
	SetChatModel(name string) error
	Routing() (strategy string, ok bool)
	RoutingChoices() []string
	SetRouting(ctx context.Context, strategy string) error
	KeyLast4() string
	SetInstanceKey(ctx context.Context, key string) error
}

func containsFold(values []string, want string) bool {
	for _, v := range values {
		if strings.EqualFold(v, want) {
			return true
		}
	}
	return false
}
