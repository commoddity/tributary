// Command tributary is the service binary.
package main

import (
	"fmt"
	"os"

	"github.com/commoddity/tributary/internal/buildinfo"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(buildinfo.Version())
		return
	}
	fmt.Fprintln(os.Stderr, "usage: tributary version")
	os.Exit(2)
}
