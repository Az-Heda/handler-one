// Package sshclient opens interactive SSH sessions with the native Go client.
//
// The rest of the application uses the Connector and Session interfaces.
// Tests of other packages use a fake that does not use the network.
package sshclient

import (
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/sshman/internal/model"
)

// Session is one SSH session. Bubble Tea runs it with tea.Exec: it releases
// the terminal, calls Run and restores the interface when Run returns.
type Session interface {
	tea.ExecCommand
	// Connected reports whether the SSH connection was established.
	Connected() bool
}

// Connector creates sessions.
type Connector interface {
	// NewSession prepares a session. It does not connect.
	// password is empty when no password is saved.
	NewSession(c model.Connection, password string) Session
}

// Client is the Connector that uses golang.org/x/crypto/ssh.
type Client struct {
	// KnownHostsPath is the known_hosts file. The client creates it when it
	// does not exist.
	KnownHostsPath string
}

// NewSession implements Connector.
func (c Client) NewSession(conn model.Connection, password string) Session {
	return &session{conn: conn, password: password, knownHosts: c.KnownHostsPath}
}

// DefaultKnownHostsPath returns ~/.ssh/known_hosts.
func DefaultKnownHostsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home folder: %w", err)
	}
	return filepath.Join(home, ".ssh", "known_hosts"), nil
}
