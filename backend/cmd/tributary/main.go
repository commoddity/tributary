// Command tributary is the API and RAG server binary.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/commoddity/tributary/backend/buildinfo"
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
	case "serve":
		return serve(args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "tributary: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

const usage = `Usage: tributary <command>

Commands:
  serve    start the HTTP service
  version  print the version

Operator commands such as import, eval, migrate, and push run via tributary-cli.

Serve flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`
