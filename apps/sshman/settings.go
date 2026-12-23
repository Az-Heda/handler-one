package sshman

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/store"
	"handler-one/apps/sshman/internal/theme"
	shared "handler-one/shared/config"
)

// fileSettings is the content of the configuration file.
type fileSettings struct {
	Theme string `json:"theme,omitempty"`
}

// appStore is the database, with the settings in the configuration file.
type appStore struct {
	*store.Store
	path   string // the configuration file
	common string // the theme without the configuration file
	pinned bool   // the file had a theme at the start
}

// newAppStore finds the configuration file in dir.
func newAppStore(st *store.Store, dir string) (appStore, error) {
	s := appStore{Store: st, common: model.DefaultTheme}
	var err error
	if s.path, err = shared.Find(dir, "config"); err != nil {
		return s, err
	}
	common, err := shared.LoadCommon()
	if err != nil {
		return s, err
	}
	if common.Theme != "" {
		s.common = common.Theme
	}
	f, err := s.read()
	s.pinned = err == nil && f.Theme != "" // LoadSettings reports the error
	return s, nil
}

// read returns the content of the configuration file. A missing file is empty.
func (s appStore) read() (fileSettings, error) {
	var f fileSettings
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if data, err = shared.ToJSON(data, shared.FormatOf(s.path)); err != nil {
		return f, fmt.Errorf("%s: %w", s.path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return f, fmt.Errorf("%s: %w", s.path, err)
	}
	if f.Theme != "" && !theme.Valid(f.Theme) {
		return f, fmt.Errorf("%s: theme must be one of %s, not %q", s.path, strings.Join(theme.Names(), ", "), f.Theme)
	}
	return f, nil
}

// LoadSettings returns the theme of the configuration file, else of the common file.
func (s appStore) LoadSettings() (model.Settings, error) {
	settings := model.Settings{Theme: s.common}
	f, err := s.read()
	if f.Theme != "" && err == nil {
		settings.Theme = f.Theme
	}
	return settings, err
}

// SaveSettings writes the configuration file in the format of its extension.
func (s appStore) SaveSettings(settings model.Settings) error {
	var f fileSettings
	// Without an own theme, the file stays empty, so that the common theme can still change.
	if s.pinned || settings.Theme != s.common {
		f.Theme = settings.Theme
	}
	data, err := shared.Marshal(f, shared.FormatOf(s.path))
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}
