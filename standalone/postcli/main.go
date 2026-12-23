// Command postcli is the postcli application as its own executable.
package main

import (
	"handler-one/apps/postcli"
	"handler-one/shared/cli"
)

func main() {
	cli.Run(postcli.NewCommand())
}
