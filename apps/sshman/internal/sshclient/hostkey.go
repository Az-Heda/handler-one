package sshclient

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// ErrHostKeyRejected means that the user did not trust an unknown host.
var ErrHostKeyRejected = errors.New("host key not trusted")

// HostKeyCallback checks host keys against the known_hosts file at path.
//
//   - Known host, same key: accept.
//   - Unknown host: show the fingerprint and ask the user. When the user
//     answers yes, add the key to the file.
//   - Known host, different key: refuse. The user must remove the old line.
//
// It never ignores host keys.
func HostKeyCallback(path string, p Prompter) (ssh.HostKeyCallback, error) {
	if err := ensureFile(path); err != nil {
		return nil, err
	}
	check, err := knownhosts.New(path)
	if err != nil {
		return nil, fmt.Errorf("read known_hosts: %w", err)
	}
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		err := check(hostname, remote, key)
		if err == nil {
			return nil
		}
		var revoked *knownhosts.RevokedError
		if errors.As(err, &revoked) {
			return fmt.Errorf("the host key of %s is revoked in %s", hostname, path)
		}
		var keyErr *knownhosts.KeyError
		if !errors.As(err, &keyErr) {
			return err
		}
		if len(keyErr.Want) > 0 {
			return fmt.Errorf("the host key of %s does not match the key in %s. "+
				"This can be an attack. The connection is refused. "+
				"If the server key changed on purpose, remove the old line from the file", hostname, path)
		}
		return trustNewHost(path, hostname, key, p)
	}, nil
}

// trustNewHost asks the user and saves the key when the user agrees.
func trustNewHost(path, hostname string, key ssh.PublicKey, p Prompter) error {
	question := fmt.Sprintf("The authenticity of host %s cannot be established.\n"+
		"The %s key fingerprint is %s.\nTrust this host and continue?",
		hostname, key.Type(), ssh.FingerprintSHA256(key))
	ok, err := p.Confirm(question)
	if err != nil {
		return fmt.Errorf("ask about host key: %w", err)
	}
	if !ok {
		return ErrHostKeyRejected
	}
	return appendKnownHost(path, hostname, key)
}

func appendKnownHost(path, hostname string, key ssh.PublicKey) error {
	prefix, err := newlinePrefix(path)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open known_hosts: %w", err)
	}
	line := prefix + knownhosts.Line([]string{hostname}, key) + "\n"
	if _, err := f.WriteString(line); err != nil {
		f.Close()
		return fmt.Errorf("write known_hosts: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write known_hosts: %w", err)
	}
	return nil
}

// newlinePrefix returns "\n" when the file does not end with a newline.
func newlinePrefix(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read known_hosts: %w", err)
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		return "\n", nil
	}
	return "", nil
}

// ensureFile creates the known_hosts file and its folder when they do not exist.
func ensureFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create known_hosts folder: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		return fmt.Errorf("create known_hosts: %w", err)
	}
	return f.Close()
}
