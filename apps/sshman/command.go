// Package sshman is the application that stores SSH connections and opens SSH
// sessions from a menu.
package sshman

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/term"

	"handler-one/apps/sshman/internal/secret"
	"handler-one/apps/sshman/internal/sshclient"
	"handler-one/apps/sshman/internal/store"
	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui"
)

// NewCommand returns the sshman command.
func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "sshman",
		Short: "SSH connection manager",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return run()
		},
	}
}

func run() error {
	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	if err := migrateDir(filepath.Dir(path)); err != nil {
		return err
	}
	// The folder holds the database and the secret file: only the owner gets access.
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create configuration folder: %w", err)
	}
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	defer st.Close()

	secrets, _, err := secret.Open(filepath.Dir(path), askMasterPassword)
	if err != nil {
		return err
	}

	app, err := newAppStore(st, filepath.Dir(path))
	if err != nil {
		return err
	}
	settings, err := app.LoadSettings()
	if err != nil {
		return err
	}
	settings.Theme = theme.Normalize(settings.Theme)

	knownHosts, err := sshclient.DefaultKnownHostsPath()
	if err != nil {
		return err
	}
	ssh := sshclient.Client{KnownHostsPath: knownHosts}

	_, err = tea.NewProgram(ui.New(app, secrets, ssh, settings)).Run()
	return err
}

// askMasterPassword reads the master password of the encrypted secret file
// from the terminal. The terminal does not show the typed characters.
// The program calls it only when the OS keyring is not available.
func askMasterPassword(create bool, attempt int) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", errors.New("no OS keyring is available and the input is not a terminal")
	}
	if attempt == 1 {
		fmt.Fprintln(os.Stderr, "No OS keyring is available. Passwords are stored in an encrypted file.")
	} else {
		fmt.Fprintln(os.Stderr, "Wrong master password. Try again.")
	}
	if !create {
		return readPassword(fd, "Master password: ")
	}
	for {
		pw, err := readPassword(fd, "Choose a master password: ")
		if err != nil {
			return "", err
		}
		if pw == "" {
			fmt.Fprintln(os.Stderr, "The master password must not be empty.")
			continue
		}
		again, err := readPassword(fd, "Repeat the master password: ")
		if err != nil {
			return "", err
		}
		if pw == again {
			return pw, nil
		}
		fmt.Fprintln(os.Stderr, "The passwords are different. Try again.")
	}
}

func readPassword(fd int, prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
