// Package migrations embeds the goose SQL migrations applied by tributary migrate.
package migrations

import (
	"embed"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

// FS holds every goose migration file.
//
//go:embed *.sql
var FS embed.FS

// Target returns the newest migration version embedded in FS.
func Target() (int64, error) {
	names, err := fs.Glob(FS, "*.sql")
	if err != nil {
		return 0, fmt.Errorf("migrations: %w", err)
	}
	var target int64
	for _, name := range names {
		prefix, _, ok := strings.Cut(name, "_")
		if !ok {
			return 0, fmt.Errorf("migrations: %s has no version prefix", name)
		}
		v, err := strconv.ParseInt(prefix, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("migrations: %s: %w", name, err)
		}
		target = max(target, v)
	}
	return target, nil
}
