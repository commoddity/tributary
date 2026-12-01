// Command tributary is the service binary.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/commoddity/tributary/internal/buildinfo"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, _ = fmt.Fprintf(stdout, "%s\n\n%s", buildinfo.Version(), usage)
		return 0
	}
	switch args[0] {
	case "version":
		if len(args) != 1 {
			_, _ = fmt.Fprintln(stderr, "tributary: version does not take arguments")
			return 2
		}
		_, _ = fmt.Fprintln(stdout, buildinfo.Version())
		return 0
	case "serve", "migrate", "push":
		_, _ = fmt.Fprintf(stderr, "tributary: %s is not implemented\n", args[0])
		return 1
	default:
		_, _ = fmt.Fprintf(stderr, "tributary: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

const usage = `Usage: tributary <command>

Commands:
  serve    start the HTTP service
  migrate  apply database migrations
  push     push documents
  version  print the version
`
