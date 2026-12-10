// Command tributary-cli builds the operator CLI; invoke the binary as tributary.
package main

import (
	"os"

	"github.com/commoddity/tributary/backend/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
