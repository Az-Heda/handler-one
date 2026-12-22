package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuiltinThemes(t *testing.T) {
	for _, n := range BuiltinNames() {
		th, ok := Builtin(n)
		if !ok || th.Name != n || th.Accent == nil {
			t.Errorf("builtin %q = %+v, %v", n, th, ok)
		}
	}
	if _, ok := Builtin("nope"); ok {
		t.Error("unknown builtin")
	}
}

func TestUserTheme(t *testing.T) {
	dir := t.TempDir()
	good := "name: mine\nbase: nord\ncolors:\n  accent: \"#ff8800\"\n  good: 10\n"
	if err := os.WriteFile(filepath.Join(dir, "mine.yaml"), []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := Load("mine", dir)
	if err != nil || th.Name != "mine" {
		t.Fatalf("load = %+v, %v", th, err)
	}
	nord, _ := Builtin("nord")
	if th.Border != nord.Border {
		t.Error("base colors were not used")
	}
	cases := map[string]string{
		"badcolor": "colors:\n  accent: red\n",
		"badkey":   "colors:\n  nothing: \"#fff\"\n",
		"badbase":  "base: zzz\n",
		"badfield": "colour: 1\n",
		"big":      "colors:\n  accent: 999\n",
	}
	for name, body := range cases {
		if _, err := Parse(name+".yaml", []byte(body)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if _, err := Load("zzz", dir); err == nil {
		t.Error("unknown theme")
	}
	if len(Names(dir)) != len(BuiltinNames())+1 {
		t.Errorf("names = %v", Names(dir))
	}
}
