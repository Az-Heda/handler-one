// Command gitlane is the gitlane application as its own executable.
package main

import (
	"handler-one/apps/gitlane"
	"handler-one/shared/cli"
)

func main() {
	cli.Run(gitlane.NewCommand())
}
