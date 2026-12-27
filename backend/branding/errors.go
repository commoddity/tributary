package branding

import "fmt"

func errTooLong(field string, limit int) error {
	return fmt.Errorf("%s is longer than %d characters", field, limit)
}
