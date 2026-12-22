package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSaveAndLoadEachFormat(t *testing.T) {
	want, err := Parse([]byte(ExampleJSON()))
	if err != nil {
		t.Fatal(err)
	}
	want.Projects = []string{"/home/me/my repo"}
	want.ProjectUsed = map[string]int64{"/home/me/my repo": 1766448000}
	want.Commands = []Command{{Name: "log", Command: "git log"}}
	want.Layouts = map[string]Layout{"wide": want.Layout}
	for _, name := range []string{"config.json", "config.yaml", "config.toml"} {
		path := filepath.Join(t.TempDir(), name)
		if err := Save(path, want); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got, err := Load(path, true)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got.inherited = nil // only Load sets it
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	for name, text := range map[string]string{"config.yaml": "mouze: true\n", "config.toml": "mouze = true\n"} {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path, true); err == nil || !strings.Contains(err.Error(), "mouze") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
