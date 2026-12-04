package main

import (
	"context"
	"fmt"
	"io"
)

// importRun is the pipeline entry point. Slice S2 replaces this stub with the
// real run loop; S1 only establishes the flag contract.
func importRun(ctx context.Context, opts options, stdout, stderr io.Writer) int {
	if err := ctx.Err(); err != nil {
		return 1
	}
	_, _ = fmt.Fprintln(stderr, "tributary-import: not implemented")
	return 1
}
