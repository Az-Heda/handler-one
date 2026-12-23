package sshclient

import (
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"

	"handler-one/apps/sshman/internal/model"
)

// authMethods returns the authentication methods of a connection.
// Password authentication also offers keyboard-interactive, because many
// servers ask for the password with it. When password is empty, the methods
// ask the user at the time the server needs it.
func authMethods(c model.Connection, password string, p Prompter) (methods []ssh.AuthMethod, cleanup func(), err error) {
	switch c.AuthMethod {
	case model.AuthKey:
		if c.KeyPath == "" {
			return defaultMethods(p)
		}
		signer, err := loadSigner(c.KeyPath, p)
		if err != nil {
			return nil, noop, err
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, noop, nil
	case model.AuthPassword:
		get := passwordSource(c, password, p)
		return []ssh.AuthMethod{
			ssh.PasswordCallback(get),
			ssh.KeyboardInteractive(func(_, _ string, questions []string, _ []bool) ([]string, error) {
				if len(questions) == 0 {
					return nil, nil
				}
				pw, err := get()
				if err != nil {
					return nil, err
				}
				answers := make([]string, len(questions))
				for i := range answers {
					answers[i] = pw
				}
				return answers, nil
			}),
		}, noop, nil
	default:
		return nil, noop, fmt.Errorf("unknown authentication method %q", c.AuthMethod)
	}
}

// noop is the cleanup function of methods that hold no resource.
func noop() {}

// defaultMethods returns the key authentication without a key path: the
// ssh-agent and the default key files, like the ssh command.
func defaultMethods(p Prompter) ([]ssh.AuthMethod, func(), error) {
	d, err := newDefaultAuth(p)
	if err != nil {
		return nil, noop, err
	}
	return []ssh.AuthMethod{d.method()}, d.close, nil
}

// passwordSource returns a function that gives the password. It asks the user
// once when no password is saved, and keeps the answer.
func passwordSource(c model.Connection, saved string, p Prompter) func() (string, error) {
	pw, have := saved, saved != ""
	return func() (string, error) {
		if have {
			return pw, nil
		}
		v, err := p.Secret(fmt.Sprintf("Password for %s@%s: ", c.User, c.Host))
		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}
		pw, have = v, true
		return pw, nil
	}
}

// loadSigner reads a private key file. It asks for the passphrase when the
// key is encrypted.
func loadSigner(path string, p Prompter) (ssh.Signer, error) {
	full, err := expandHome(path)
	if err != nil {
		return nil, err
	}
	pemBytes, err := os.ReadFile(full)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}
	return parseKey(pemBytes, full, p)
}

// parseKey parses a private key. It asks for the passphrase when the key is
// encrypted. label names the key in the prompt.
func parseKey(pemBytes []byte, label string, p Prompter) (ssh.Signer, error) {
	signer, err := ssh.ParsePrivateKey(pemBytes)
	var missing *ssh.PassphraseMissingError
	if !errors.As(err, &missing) {
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
		return signer, nil
	}
	pass, err := p.Secret(fmt.Sprintf("Passphrase for key %s: ", label))
	if err != nil {
		return nil, fmt.Errorf("read passphrase: %w", err)
	}
	signer, err = ssh.ParsePrivateKeyWithPassphrase(pemBytes, []byte(pass))
	if errors.Is(err, x509.IncorrectPasswordError) {
		return nil, errors.New("wrong passphrase for the private key")
	}
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	return signer, nil
}

// expandHome replaces a leading "~" with the home folder.
func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, `~\`) {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home folder: %w", err)
	}
	return filepath.Join(home, path[1:]), nil
}
