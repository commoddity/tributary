package api

import (
	"fmt"

	"github.com/commoddity/tributary/backend/model"
)

func missingKeyMessage(err error, when string) string {
	provider := model.MissingProvider(err)
	if provider == "" {
		return fmt.Sprintf("add an API key for your provider in the admin panel %s", when)
	}
	return fmt.Sprintf("add a %s API key in the admin panel %s", provider, when)
}
