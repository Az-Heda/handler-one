package postcli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
)

// execute runs the postcli command and returns its output.
func execute(args ...string) (string, error) {
	var out bytes.Buffer
	cmd := NewCommand()
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	err := cmd.Execute()
	return out.String(), err
}

func runCfg(t *testing.T, file string, args ...string) (string, error) {
	t.Helper()
	return execute(append([]string{"--config", file, "config"}, args...)...)
}

func TestConfigCommands(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.yaml")
	t.Chdir(dir)
	t.Setenv("POSTCLI_UI_THEME", "")
	t.Setenv("POSTCLI_PROFILE", "")

	if out, err := runCfg(t, file, "set", "ui.theme", "nord"); err != nil || !strings.Contains(out, "ui.theme = nord") {
		t.Fatalf("set: %q %v", out, err)
	}
	if out, err := runCfg(t, file, "get", "ui.theme"); err != nil || strings.TrimSpace(out) != "nord" {
		t.Errorf("get: %q %v", out, err)
	}
	if out, err := runCfg(t, file, "list"); err != nil || !strings.Contains(out, "ui.theme = nord    (user file)") || !strings.Contains(out, "mouse.scroll_speed = 3    (default)") {
		t.Errorf("list: %q %v", out, err)
	}
	if out, err := runCfg(t, file, "validate"); err != nil || !strings.Contains(out, "valid") {
		t.Errorf("validate: %q %v", out, err)
	}
	// Wrong values do not change the file.
	before, _ := os.ReadFile(file)
	if _, err := runCfg(t, file, "set", "ui.sidebar.width", "5"); err == nil || !strings.Contains(err.Error(), "at least 14") {
		t.Errorf("wrong value: %v", err)
	}
	if _, err := runCfg(t, file, "set", "ui.nope", "5"); err == nil {
		t.Error("an unknown key must fail")
	}
	if _, err := runCfg(t, file, "get", "ui.themee"); err == nil || !strings.Contains(err.Error(), "did you mean") {
		t.Errorf("get unknown: %v", err)
	}
	after, _ := os.ReadFile(file)
	if string(before) != string(after) {
		t.Error("the file changed")
	}
	// A value that passes the schema but fails the checks of the app: the file does not change.
	if _, err := runCfg(t, file, "set", "ui.theme", "nothing"); err == nil || !strings.Contains(err.Error(), "unknown theme") {
		t.Errorf("unknown theme: %v", err)
	}
	if again, _ := os.ReadFile(file); string(again) != string(after) {
		t.Error("the file changed after a wrong theme")
	}
	// The project file.
	if _, err := runCfg(t, file, "set", "--project", "ui.layout", "vertical"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".postcli", "config.yaml")); err != nil {
		t.Errorf("project file: %v", err)
	}
	if out, err := runCfg(t, file, "get", "ui.layout"); err != nil || strings.TrimSpace(out) != "vertical" {
		t.Errorf("project value: %q %v", out, err)
	}
	// path and schema.
	if out, err := runCfg(t, file, "path"); err != nil || !strings.Contains(out, file) || !strings.Contains(out, ".postcli") {
		t.Errorf("path: %q %v", out, err)
	}
	if out, err := runCfg(t, file, "schema"); err != nil || !strings.Contains(out, "json-schema.org") {
		t.Errorf("schema: %v", err)
	}
	if _, err := runCfg(t, file, "nothing"); err == nil {
		t.Error("an unknown command must fail")
	}
	if _, err := runCfg(t, file); err == nil {
		t.Error("a missing command must fail")
	}
}

func TestSetFlagAndProfile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.yaml")
	t.Chdir(dir)
	if err := os.WriteFile(file, []byte("profiles:\n  work:\n    ui:\n      theme: dracula\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := execute("--config", file, "--profile", "work", "--set", "ui.layout=vertical", "--no-mouse", "config", "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"ui.theme = dracula    (profile)", "ui.layout = vertical    (flag)", "ui.mouse = false    (flag)"} {
		if !strings.Contains(s, part) {
			t.Errorf("list lacks %q", part)
		}
	}
	// A flag after the command name works too.
	if out, err := execute("--config", file, "config", "get", "--profile", "work", "ui.theme"); err != nil || strings.TrimSpace(out) != "dracula" {
		t.Errorf("flag after the command: %q %v", out, err)
	}
	// A bad key=value flag.
	if _, err := execute("--set", "nonsense"); err == nil {
		t.Error("--set without = must fail")
	}
	if out, err := execute("--version"); err != nil || !strings.HasPrefix(out, "postcli ") {
		t.Errorf("version: %q %v", out, err)
	}
	if _, err := execute("frobnicate"); err == nil {
		t.Error("an unknown command must fail")
	}
}

func TestColorProfile(t *testing.T) {
	for name, want := range map[string]colorprofile.Profile{"truecolor": colorprofile.TrueColor, "256": colorprofile.ANSI256, "16": colorprofile.ANSI, "ascii": colorprofile.ASCII} {
		if p, ok := colorProfile(name); !ok || p != want {
			t.Errorf("%s = %v, %v", name, p, ok)
		}
	}
	if _, ok := colorProfile("auto"); ok {
		t.Error("auto must not force a profile")
	}
}
