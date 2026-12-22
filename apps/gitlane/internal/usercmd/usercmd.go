// Package usercmd runs the custom commands of the configuration file with the shell.
package usercmd

import (
	"context"
	"time"
)

// Run runs the shell command in dir. env adds variables to the environment of the program.
// It returns the standard output and the standard error together.
func Run(ctx context.Context, dir, command string, env []string) (string, error) {
	cmd := shellCommand(ctx, command)
	cmd.Dir = dir
	// After the cancel, a child process can keep the output pipe open. Do not wait for it for long.
	cmd.WaitDelay = 500 * time.Millisecond
	cmd.Env = append(cmd.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Shell returns the name of the shell that Run uses.
func Shell() string {
	return shellName
}
