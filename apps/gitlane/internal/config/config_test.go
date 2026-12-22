package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultKeysHaveNoDuplicates(t *testing.T) {
	if err := DefaultKeys().CheckDuplicates(); err != nil {
		t.Fatal(err)
	}
}

func TestEveryBindingHasHelp(t *testing.T) {
	k := DefaultKeys()
	for n, b := range bindingFields(&k) {
		if len(b.Keys) == 0 || b.Key == "" || b.Help == "" {
			t.Errorf("binding %s is incomplete: %+v", n, b)
		}
	}
	listed := map[string]bool{}
	for _, b := range k.FullHelp() {
		listed[b.Help] = true
	}
	for n, b := range bindingFields(&k) {
		if !listed[b.Help] {
			t.Errorf("binding %s is not in the help view", n)
		}
	}
}

func TestSnake(t *testing.T) {
	for in, want := range map[string]string{"Quit": "quit", "StageAll": "stage_all", "InteractiveBase": "interactive_base", "UseOurs": "use_ours"} {
		if got := snake(in); got != want {
			t.Errorf("snake(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		json string
		err  string
	}{
		{"empty", `{}`, ""},
		{"full", ExampleJSON(), ""},
		{"unknown field", `{"colour": {}}`, "unknown field"},
		{"bad color", `{"colors": {"added": "red"}}`, "invalid color"},
		{"color object", `{"colors": {"added": {"light": "#112233", "dark": "34"}}}`, ""},
		{"color object bad", `{"colors": {"added": {"light": "#112233", "dark": "999"}}}`, "invalid color"},
		{"top height", `{"layout": {"top_height_percent": 10}}`, "top_height_percent"},
		{"refs width", `{"layout": {"refs_width": 5}}`, "refs_width"},
		{"poll", `{"layout": {"poll_ms": 50}}`, "poll_ms"},
		{"poll off", `{"layout": {"poll_ms": 0}}`, ""},
		{"not json", `{`, "configuration"},
	}
	for _, tt := range tests {
		_, err := Parse([]byte(tt.json))
		switch {
		case tt.err == "" && err != nil:
			t.Errorf("%s: unexpected error %v", tt.name, err)
		case tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)):
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.err)
		}
	}
}

func TestParseKeepsDefaults(t *testing.T) {
	c, err := Parse([]byte(`{"layout": {"ascii_graph": true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Layout.TopHeightPercent != 55 || !c.Layout.ASCIIGraph || c.Layout.PollMS != 2000 {
		t.Fatalf("layout = %+v", c.Layout)
	}
}

func TestApplyKeys(t *testing.T) {
	k := DefaultKeys()
	c, err := Parse([]byte(`{"keys": {"quit": ["Q"], "stage_all": ["ctrl+a", "alt+a"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ApplyKeys(&k); err != nil {
		t.Fatal(err)
	}
	if k.Quit.Matches("q") || !k.Quit.Matches("Q") || k.Quit.Key != "Q" {
		t.Fatalf("quit = %+v", k.Quit)
	}
	if !k.StageAll.Matches("alt+a") || k.StageAll.Key != "ctrl+a/alt+a" || k.StageAll.Help == "" {
		t.Fatalf("stage_all = %+v", k.StageAll)
	}
}

func TestApplyKeysErrors(t *testing.T) {
	tests := []struct{ json, err string }{
		{`{"keys": {"nope": ["x"]}}`, "unknown binding"},
		{`{"keys": {"quit": []}}`, "empty"},
		{`{"keys": {"quit": [" q"]}}`, "invalid key"},
		{`{"keys": {"quit": ["j"]}}`, "used by"}, // j belongs to down
	}
	for _, tt := range tests {
		c, err := Parse([]byte(tt.json))
		if err != nil {
			t.Fatal(err)
		}
		k := DefaultKeys()
		if err := c.ApplyKeys(&k); err == nil || !strings.Contains(err.Error(), tt.err) {
			t.Errorf("%s: err = %v, want %q", tt.json, err, tt.err)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "none.json")
	if _, err := Load(missing, false); err != nil {
		t.Fatalf("missing optional file: %v", err)
	}
	if _, err := Load(missing, true); err == nil {
		t.Fatal("missing required file must fail")
	}
	p := filepath.Join(dir, "c.json")
	if err := os.WriteFile(p, []byte(`{"mouse": true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(p, true)
	if err != nil || !c.Mouse {
		t.Fatalf("c = %+v, err = %v", c, err)
	}
}

func TestKeyNames(t *testing.T) {
	names := KeyNames()
	found := false
	for _, n := range names {
		if n == "stage_all" {
			found = true
		}
	}
	if !found || len(names) < 40 {
		t.Fatalf("names = %v", names)
	}
}

func TestPullMode(t *testing.T) {
	if got := Default().Git.PullMode; got != "ff-only" {
		t.Fatalf("default pull mode = %q", got)
	}
	for _, m := range PullModes {
		c, err := Parse([]byte(`{"git": {"pull_mode": "` + m + `"}}`))
		if err != nil || c.Git.PullMode != m {
			t.Errorf("mode %q: %v, %q", m, err, c.Git.PullMode)
		}
	}
	for _, bad := range []string{`{"git": {"pull_mode": "squash"}}`, `{"git": {"pull_mode": ""}}`, `{"git": {"pull": "merge"}}`} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("%s must fail", bad)
		}
	}
	// A file without the git section keeps the default.
	c, err := Parse([]byte(`{"mouse": true}`))
	if err != nil || c.Git.PullMode != "ff-only" {
		t.Fatalf("missing section: %v, %q", err, c.Git.PullMode)
	}
}

func TestPinned(t *testing.T) {
	c, err := Parse([]byte(`{"pinned": {"C:\\work\\api": ["refs/heads/main", "refs/tags/v1", "refs/remotes/origin/dev"]}}`))
	if err != nil || len(c.Pinned) != 1 {
		t.Fatalf("pinned = %v, err = %v", c.Pinned, err)
	}
	for _, bad := range []string{
		`{"pinned": {"/r": ["main"]}}`,
		`{"pinned": {"/r": ["refs/notes/x"]}}`,
		`{"pinned": {"": ["refs/heads/main"]}}`,
	} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("%s must fail", bad)
		}
	}
	if d := Default(); d.Pinned != nil {
		t.Errorf("default pinned = %v", d.Pinned)
	}
}

func TestNewNavigationKeysExist(t *testing.T) {
	names := strings.Join(KeyNames(), " ")
	for _, n := range []string{"filter", "jump", "pin", "compare"} {
		if !strings.Contains(" "+names+" ", " "+n+" ") {
			t.Errorf("key name %q is missing", n)
		}
	}
}

func TestViewDiffOptionsDefaultsAndJSON(t *testing.T) {
	d := Default()
	if !d.View.Syntax || !d.View.WordDiff || d.View.IgnoreWhitespace {
		t.Fatalf("defaults: %+v", d.View)
	}
	data, err := json.Marshal(d.View)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"syntax":true`, `"word_diff":true`, `"ignore_whitespace":false`} {
		if !strings.Contains(string(data), key) {
			t.Errorf("JSON misses %s: %s", key, data)
		}
	}
}

func TestNewSectionsDefaultsAndValidation(t *testing.T) {
	d := Default()
	if d.Theme != "default" || d.KeyMap != "default" || d.StatusBar != (StatusBar{true, true, true}) || d.Layouts != nil || d.Commands != nil {
		t.Fatalf("defaults: %+v", d)
	}
	good := d
	good.Theme, good.KeyMap = "nord", "vim"
	good.Layouts = map[string]Layout{"wide": {TopHeightPercent: 60, HideRefsBelow: 80, PollMS: 1000}}
	good.Commands = []Command{{Name: "Build", Command: "make"}, {Name: "Test", Command: "make test"}}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		mut  func(*Config)
		want string
	}{
		{"theme", func(c *Config) { c.Theme = "neon" }, "theme must be one of"},
		{"empty theme", func(c *Config) { c.Theme = "" }, "theme must be one of"},
		{"keymap", func(c *Config) { c.KeyMap = "emacs" }, "keymap must be one of"},
		{"layout name", func(c *Config) { c.Layouts = map[string]Layout{" ": d.Layout} }, "a name is empty"},
		{"layout value", func(c *Config) { c.Layouts = map[string]Layout{"x": {TopHeightPercent: 5}} }, "layouts.x.top_height_percent"},
		{"command name", func(c *Config) { c.Commands = []Command{{Command: "make"}} }, "the name is empty"},
		{"command text", func(c *Config) { c.Commands = []Command{{Name: "A", Command: "  "}} }, "the command is empty"},
		{"command twice", func(c *Config) { c.Commands = []Command{{"A", "x"}, {"A", "y"}} }, "used twice"},
	}
	for _, tc := range tests {
		c := d
		tc.mut(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestNewSectionsJSONRoundTrip(t *testing.T) {
	src := `{"theme":"dracula","keymap":"vim","status_bar":{"ahead_behind":false,"stash":true,"operation":true},
"layouts":{"wide":{"top_height_percent":70,"refs_width":20,"hide_refs_below":50,"ascii_graph":true,"side_by_side":true,"poll_ms":0}},
"commands":[{"name":"Open","command":"code ."}]}`
	c, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if c.Theme != "dracula" || c.KeyMap != "vim" || c.StatusBar.AheadBehind || c.Layouts["wide"].RefsWidth != 20 || c.Commands[0].Command != "code ." {
		t.Fatalf("parsed: %+v", c)
	}
	path := filepath.Join(t.TempDir(), "c.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	back, err := Load(path, true)
	if err != nil || back.Theme != c.Theme || back.Layouts["wide"] != c.Layouts["wide"] || back.Commands[0] != c.Commands[0] || back.StatusBar != c.StatusBar {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
	if _, err := Parse([]byte(`{"commands":[{"name":"a","cmd":"b"}]}`)); err == nil {
		t.Error("an unknown field of a command must be an error")
	}
	if _, err := Parse([]byte(`{"status_bar":{"stashes":true}}`)); err == nil {
		t.Error("an unknown status item must be an error")
	}
	if old, err := Parse([]byte(`{"mouse":true}`)); err != nil || old.Theme != "default" || !old.StatusBar.Stash {
		t.Fatalf("an old file keeps the new defaults: %+v, %v", old, err)
	}
}

func TestThemePresetsAndEffectiveColors(t *testing.T) {
	if ThemePreset("default") != nil || ThemePreset("nope") != nil {
		t.Error("only real presets have colors")
	}
	base := ThemePreset("nord")
	if len(base) != 29 {
		t.Fatalf("nord has %d colors", len(base))
	}
	for _, name := range ThemePresets[1:] {
		p := ThemePreset(name)
		if len(p) != len(base) {
			t.Errorf("%s has %d colors", name, len(p))
		}
		if p["selected"].Light == p["selected"].Dark {
			t.Errorf("%s: light and dark must differ", name)
		}
	}
	c := Default()
	if len(c.EffectiveColors()) != 0 {
		t.Error("the default theme has no colors of its own")
	}
	c.Theme = "nord"
	c.Colors = map[string]ColorValue{"tag": {Light: "#000000", Dark: "#ffffff"}}
	eff := c.EffectiveColors()
	if eff["tag"].Dark != "#ffffff" || eff["branch"] != base["branch"] || len(eff) != len(base) {
		t.Fatalf("effective colors: %+v", eff["tag"])
	}
	if base["tag"].Dark == "#ffffff" {
		t.Error("EffectiveColors must not change the preset data")
	}
}

func TestThemeFile(t *testing.T) {
	data, err := MarshalTheme(map[string]ColorValue{"tag": {Light: "#000000", Dark: "#ffffff"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseTheme(data)
	if err != nil || got["tag"].Dark != "#ffffff" {
		t.Fatalf("%v %+v", err, got)
	}
	if _, err := ParseTheme([]byte(`{"colors":{"tag":"#12"}}`)); err == nil {
		t.Error("an invalid color is an error")
	}
	if _, err := ParseTheme([]byte(`{}`)); err == nil {
		t.Error("an empty theme is an error")
	}
}

func TestKeyPresets(t *testing.T) {
	apply := func(c Config) (KeyMap, error) {
		k := DefaultKeys()
		return k, c.ApplyKeys(&k)
	}
	k, err := apply(Default())
	if err != nil || !k.ForcePush.Matches("ctrl+f") || !k.Blame.Matches("ctrl+b") {
		t.Fatalf("default keys changed: %v", err)
	}
	c := Default()
	c.KeyMap = "vim"
	k, err = apply(c)
	if err != nil {
		t.Fatal(err)
	}
	if !k.PageDown.Matches("ctrl+f") || !k.PageUp.Matches("ctrl+b") || !k.Blame.Matches("ctrl+g") ||
		!k.ForcePush.Matches("ctrl+x") || k.Blame.Matches("ctrl+b") {
		t.Fatalf("vim keys: %+v", k)
	}
	if k.PageDown.Key != "pgdn/ctrl+f" {
		t.Errorf("label = %q", k.PageDown.Key)
	}
	// The own keys come after the preset.
	c.Keys = map[string][]string{"force_push": {"ctrl+e"}, "quit": {"Q"}}
	k, err = apply(c)
	if err != nil || !k.ForcePush.Matches("ctrl+e") || k.ForcePush.Matches("ctrl+x") || !k.Quit.Matches("Q") {
		t.Fatalf("own keys must win: %v", err)
	}
	// A clash between an own key and a key of the preset is found.
	c.Keys = map[string][]string{"quit": {"ctrl+g"}}
	if _, err := apply(c); err == nil {
		t.Error("ctrl+g is used by blame in the vim preset")
	}
	for _, name := range KeyPresets {
		for n := range keyPreset(name) {
			if _, ok := bindingFields(&k)[n]; !ok {
				t.Errorf("preset %s: unknown binding %q", name, n)
			}
		}
	}
	if keyPreset("default") != nil {
		t.Error("the default preset changes nothing")
	}
}

func TestProjectSettings(t *testing.T) {
	d := Default()
	if d.ProjectSort != "name" || d.ProjectNames != nil || d.ProjectGroups != nil || d.ProjectUsed != nil {
		t.Fatalf("defaults: %+v", d)
	}
	for name, mut := range map[string]func(*Config){
		"sort":        func(c *Config) { c.ProjectSort = "size" },
		"empty name":  func(c *Config) { c.ProjectNames = map[string]string{"/p": " "} },
		"empty group": func(c *Config) { c.ProjectGroups = map[string]string{"/p": " "} },
		"empty path":  func(c *Config) { c.ProjectGroups = map[string]string{"": "g"} },
		"negative":    func(c *Config) { c.ProjectUsed = map[string]int64{"/p": -1} },
	} {
		c := d
		mut(&c)
		if err := c.Validate(); err == nil {
			t.Errorf("%s: an error is expected", name)
		}
	}
	src := `{"project_sort":"recent","project_groups":{"C:\\a":"work"},"project_used":{"C:\\a":1700000000},"projects":["C:\\a"]}`
	c, err := Parse([]byte(src))
	if err != nil || c.ProjectSort != "recent" || c.ProjectGroups[`C:\a`] != "work" || c.ProjectUsed[`C:\a`] != 1700000000 {
		t.Fatalf("parsed: %+v, %v", c, err)
	}
	path := filepath.Join(t.TempDir(), "c.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	back, err := Load(path, true)
	if err != nil || back.ProjectGroups[`C:\a`] != "work" || back.ProjectUsed[`C:\a`] != 1700000000 || back.ProjectSort != "recent" {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
}

func TestProjectName(t *testing.T) {
	c := Default()
	c.ProjectNames = map[string]string{"/a/one": "My app"}
	for path, want := range map[string]string{"/a/one": "My app", "/a/two": "two", "/a/three/": "three"} {
		if got := c.ProjectName(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}
