// Package config holds the configuration code that the applications share.
package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// DirName is the name of the configuration folder next to the executable.
const DirName = "config"

// AppDir returns the folder for the configuration files and the data of one application:
// config/<app> in the folder of the executable. Symbolic links to the executable are resolved.
// AppDir does not create the folder.
func AppDir(app string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("find executable: %w", err)
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("resolve executable path: %w", err)
	}
	return filepath.Join(filepath.Dir(exe), DirName, app), nil
}
