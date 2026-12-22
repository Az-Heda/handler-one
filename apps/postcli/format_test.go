package postcli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"handler-one/apps/postcli/internal/config"
)

func TestConfigFormats(t *testing.T) {
	t.Setenv("POSTCLI_UI_THEME", "")
	t.Setenv("POSTCLI_PROFILE", "")
	for name, text := range map[string]string{
		"config.yaml": "# mine\nui:\n  zen: true\n",
		"config.json": `{"ui": {"zen": true}}`,
		"config.toml": "[ui]\nzen = true\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			file := filepath.Join(t.TempDir(), name)
			if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := runCfg(t, file, "set", "ui.theme", "nord"); err != nil {
				t.Fatal(err)
			}
			for key, want := range map[string]string{"ui.theme": "nord", "ui.zen": "true"} {
				if out, err := runCfg(t, file, "get", key); err != nil || strings.TrimSpace(out) != want {
					t.Errorf("get %s = %q, %v", key, out, err)
				}
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if name == "config.yaml" && !strings.Contains(string(data), "# mine") {
				t.Errorf("the comment is lost:\n%s", data)
			}
			if _, err := runCfg(t, file, "set", "ui.sidebar.width", "5"); err == nil {
				t.Error("a wrong value must fail")
			}
		})
	}
}

func TestBadFiles(t *testing.T) {
	for name, text := range map[string]string{
		"config.json": "ui: {zen: true}\n",
		"config.toml": "[ui]\nzzz = 1\n",
	} {
		file := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := runCfg(t, file, "validate"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestProjectFile(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".postcli")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(want, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := config.FindProjectFile(filepath.Join(root, "a", "b")); err != nil || got != want {
		t.Errorf("FindProjectFile = %q, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.FindProjectFile(root); err == nil {
		t.Error("two project files must fail")
	}
}
