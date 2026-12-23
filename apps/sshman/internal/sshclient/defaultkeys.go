package sshclient

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// defaultKeyFiles are the names of the keys that the ssh command tries,
// in the folder ~/.ssh.
var defaultKeyFiles = []string{"id_ed25519", "id_ecdsa", "id_rsa"}

// defaultAuth is the key authentication of a connection without a key path.
// It behaves like the ssh command: it offers the keys of the ssh-agent and
// then the default key files in ~/.ssh.
type defaultAuth struct {
	prompter  Prompter
	sshDir    string // Folder of the key files.
	dialAgent func() (net.Conn, error)

	agentConn net.Conn
}

func newDefaultAuth(p Prompter) (*defaultAuth, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home folder: %w", err)
	}
	return &defaultAuth{prompter: p, sshDir: filepath.Join(home, ".ssh"), dialAgent: dialAgent}, nil
}

// method returns the authentication method. The ssh library calls it when
// the server accepts public key authentication.
func (d *defaultAuth) method() ssh.AuthMethod {
	return ssh.PublicKeysCallback(d.signers)
}

// close closes the connection to the agent. Call it when the connection ends.
func (d *defaultAuth) close() {
	if d.agentConn != nil {
		_ = d.agentConn.Close()
		d.agentConn = nil
	}
}

func (d *defaultAuth) signers() ([]ssh.Signer, error) {
	signers := d.agentSigners()
	signers = append(signers, d.fileSigners()...)
	if len(signers) == 0 {
		return nil, errors.New("no ssh-agent key and no default key (id_ed25519, id_ecdsa, id_rsa) found")
	}
	return signers, nil
}

// agentSigners returns the keys of the ssh-agent. A missing agent is normal.
func (d *defaultAuth) agentSigners() []ssh.Signer {
	conn, err := d.dialAgent()
	if err != nil {
		return nil
	}
	signers, err := agent.NewClient(conn).Signers()
	if err != nil || len(signers) == 0 {
		_ = conn.Close()
		return nil
	}
	d.agentConn = conn // The agent signs while the connection is open.
	return signers
}

// fileSigners returns the keys of the default key files that exist.
func (d *defaultAuth) fileSigners() []ssh.Signer {
	var signers []ssh.Signer
	for _, name := range defaultKeyFiles {
		path := filepath.Join(d.sshDir, name)
		pemBytes, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		signer, err := parseKey(pemBytes, path, d.prompter)
		if err != nil {
			continue // Skip a key that the user cannot unlock.
		}
		signers = append(signers, signer)
	}
	return signers
}
