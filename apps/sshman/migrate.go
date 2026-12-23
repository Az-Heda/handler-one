package sshman

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// oldDirName is the name of the configuration folder up to version 1.0.0,
// when the application was named ssh.
const oldDirName = "ssh"

// migrateDir renames the old configuration folder to dir, so that the saved
// connections stay. It does nothing when dir exists or there is no old folder.
func migrateDir(dir string) error {
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	old := filepath.Join(filepath.Dir(dir), oldDirName)
	if err := os.Rename(old, dir); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("move %s to %s: %w", old, dir, err)
	}
	return nil
}
