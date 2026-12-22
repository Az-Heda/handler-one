//go:build windows

package sshclient

import (
	"net"

	"github.com/Microsoft/go-winio"
)

// agentPipe is the named pipe of the Windows OpenSSH agent service.
const agentPipe = `\\.\pipe\openssh-ssh-agent`

// dialAgent connects to the ssh-agent.
func dialAgent() (net.Conn, error) {
	return winio.DialPipe(agentPipe, nil)
}
