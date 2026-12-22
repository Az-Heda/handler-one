package ssh

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"handler-one/apps/ssh/internal/model"
	"handler-one/apps/ssh/internal/store"
	"handler-one/apps/ssh/internal/theme"
	shared "handler-one/shared/config"
)

// fileSettings is the content of the configuration file.
type fileSettings struct {
	Theme string `json:"theme"`
}

// appStore is the database, with the settings in the configuration file.
type appStore struct {
	*store.Store
	path string // the configuration file
}

// newAppStore finds the configuration file in dir.
func newAppStore(st *store.Store, dir string) (appStore, error) {
	path, err := shared.Find(dir, "config")
	return appStore{Store: st, path: path}, err
}

// LoadSettings reads the configuration file. Without a file, it returns the settings of the
// database, where earlier versions saved them.
func (s appStore) LoadSettings() (model.Settings, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s.Store.LoadSettings()
	}
	settings := model.DefaultSettings()
	if err != nil {
		return settings, err
	}
	if data, err = shared.ToJSON(data, shared.FormatOf(s.path)); err != nil {
		return settings, fmt.Errorf("%s: %w", s.path, err)
	}
	var f fileSettings
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return settings, fmt.Errorf("%s: %w", s.path, err)
	}
	if f.Theme != "" {
		if !theme.Valid(f.Theme) {
			return settings, fmt.Errorf("%s: theme must be one of %s, not %q", s.path, strings.Join(theme.Names(), ", "), f.Theme)
		}
		settings.Theme = f.Theme
	}
	return settings, nil
}

// SaveSettings writes the configuration file in the format of its extension.
func (s appStore) SaveSettings(settings model.Settings) error {
	data, err := shared.Marshal(fileSettings{Theme: settings.Theme}, shared.FormatOf(s.path))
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
