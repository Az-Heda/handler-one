package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadCommon(t *testing.T) {
	read := func(name, text string) (Common, error) {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return readCommon(path)
	}
	for name, text := range map[string]string{
		"common.yaml": "theme: nord\nmouse: false\n",
		"common.json": `{"theme": "nord", "mouse": false}`,
		"common.toml": "theme = \"nord\"\nmouse = false\n",
	} {
		c, err := read(name, text)
		if err != nil || c.Theme != "nord" || c.Mouse == nil || *c.Mouse {
			t.Errorf("%s: %+v, %v", name, c, err)
		}
	}
	for _, text := range []string{"theme: nope\n", "mouze: true\n", "mouse: 3\n"} {
		if _, err := read("common.yaml", text); err == nil {
			t.Errorf("%q: no error", text)
		}
	}
	if c, err := readCommon(filepath.Join(t.TempDir(), "common.yaml")); err != nil || c != (Common{}) {
		t.Errorf("missing file: %+v, %v", c, err)
	}
}
