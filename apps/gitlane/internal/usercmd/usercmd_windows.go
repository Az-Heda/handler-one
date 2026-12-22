//go:build windows

package usercmd

import (
	"context"
	"os/exec"
	"syscall"
)

const shellName = "cmd /C"

// shellCommand sets the command line by hand: Go would escape the quotes of the command.
func shellCommand(ctx context.Context, command string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "cmd")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: "cmd /C " + command, HideWindow: true}
	return cmd
}
