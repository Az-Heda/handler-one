package store

import (
	"database/sql"
	"errors"
	"fmt"

	"handler-one/apps/sshman/internal/model"
)

const keyTheme = "theme"

// LoadSettings returns the saved settings. A missing value gets its default.
func (s *Store) LoadSettings() (model.Settings, error) {
	settings := model.DefaultSettings()
	var v string
	err := s.db.QueryRow("SELECT value FROM settings WHERE key = ?", keyTheme).Scan(&v)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return settings, fmt.Errorf("load settings: %w", err)
	default:
		settings.Theme = v
	}
	return settings, nil
}

// SaveSettings saves the settings.
func (s *Store) SaveSettings(settings model.Settings) error {
	_, err := s.db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		keyTheme, settings.Theme)
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}
