package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	shared "handler-one/shared/config"
)

func TestCommonSettings(t *testing.T) {
	on := true
	common := shared.Common{Theme: "nord", Mouse: &on}
	path := filepath.Join(t.TempDir(), "config.yaml")
	load := func() Config {
		t.Helper()
		c, err := LoadWith(path, false, common)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	save := func(c Config) string {
		t.Helper()
		if err := Save(path, c); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return "\n" + string(data)
	}

	c := load()
	if c.Theme != "nord" || !c.Mouse {
		t.Fatalf("without a file: %q %v", c.Theme, c.Mouse)
	}
	if text := save(c); strings.Contains(text, "\ntheme:") || strings.Contains(text, "\nmouse:") {
		t.Errorf("inherited values are written:%s", text)
	}

	// An own value is written and stays, also when it becomes equal to the common value.
	c.Theme, c.Mouse = "dracula", false
	save(c)
	c = load()
	if c.Theme != "dracula" || c.Mouse {
		t.Fatalf("own values: %q %v", c.Theme, c.Mouse)
	}
	c.Theme, c.Mouse = "nord", true
	if text := save(c); !strings.Contains(text, "\ntheme: nord") || !strings.Contains(text, "\nmouse: true") {
		t.Errorf("own values are lost:%s", text)
	}
}
