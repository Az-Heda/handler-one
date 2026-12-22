package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppDir(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		t.Fatal(err)
	}
	got, err := AppDir("demo")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(filepath.Dir(exe), "config", "demo"); got != want {
		t.Errorf("AppDir = %q, want %q", got, want)
	}
}
