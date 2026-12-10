// Command tributary-cli runs operator tasks: import, eval, migrate, and the rest.
package main

import (
	"os"

	"github.com/commoddity/tributary/backend/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
