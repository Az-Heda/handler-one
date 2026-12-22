// Command handler-one is the single entry point of the CLI applications.
package main

import (
	"fmt"
	"os"

	"handler-one/cmd"
)

func main() {
	if err := cmd.NewRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
