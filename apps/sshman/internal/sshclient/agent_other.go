//go:build !windows

package sshclient

import (
	"errors"
	"net"
	"os"
)

// dialAgent connects to the ssh-agent that SSH_AUTH_SOCK names.
func dialAgent() (net.Conn, error) {
	sock := os.Getenv("SSH_AUTH_SOCK")
	if sock == "" {
		return nil, errors.New("SSH_AUTH_SOCK is not set")
	}
	return net.Dial("unix", sock)
}
