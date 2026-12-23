package sshman

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/store"
)

func open(t *testing.T, dir string) appStore {
	t.Helper()
	db, err := store.Open(filepath.Join(dir, store.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := newAppStore(db, dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func loadTheme(t *testing.T, s appStore) string {
	t.Helper()
	got, err := s.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	return got.Theme
}

func TestSettings(t *testing.T) {
	for _, name := range []string{"", "config.json", "config.toml"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if name != "" {
				if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
					t.Fatal(err)
				}
				if name == "config.json" {
					os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600)
				}
			}
			s := open(t, dir)
			if got := loadTheme(t, s); got != model.DefaultTheme {
				t.Errorf("first theme = %q", got)
			}
			if err := s.SaveSettings(model.Settings{Theme: "dracula"}); err != nil {
				t.Fatal(err)
			}
			if got := loadTheme(t, s); got != "dracula" {
				t.Errorf("saved theme = %q", got)
			}
			want := name
			if want == "" {
				want = "config.yaml"
			}
			if _, err := os.Stat(filepath.Join(dir, want)); err != nil {
				t.Errorf("file: %v", err)
			}
		})
	}
}

func TestBadSettingsFile(t *testing.T) {
	for _, text := range []string{"theme: nope\n", "them: nord\n"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := open(t, dir).LoadSettings(); err == nil {
			t.Errorf("%q: no error", text)
		}
	}
}

func TestCommonTheme(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	s.common = "nord" // newAppStore reads it from the common file
	if got := loadTheme(t, s); got != "nord" {
		t.Errorf("without a file = %q", got)
	}
	file := func() string {
		data, err := os.ReadFile(s.path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	// The common theme is not written, so that it can still change.
	if err := s.SaveSettings(model.Settings{Theme: "nord"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(file(), "nord") {
		t.Errorf("file = %q", file())
	}
	if err := s.SaveSettings(model.Settings{Theme: "dracula"}); err != nil {
		t.Fatal(err)
	}
	if got := loadTheme(t, s); got != "dracula" {
		t.Errorf("own theme = %q", got)
	}
}
