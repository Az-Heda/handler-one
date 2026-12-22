//go:build !windows

package usercmd

import (
	"context"
	"os/exec"
)

const shellName = "sh -c"

func shellCommand(ctx context.Context, command string) *exec.Cmd {
	return exec.CommandContext(ctx, "sh", "-c", command)
}
