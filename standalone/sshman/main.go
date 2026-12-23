// Command sshman is the sshman application as its own executable.
package main

import (
	"handler-one/apps/sshman"
	"handler-one/shared/cli"
)

func main() {
	cli.Run(sshman.NewCommand())
}
