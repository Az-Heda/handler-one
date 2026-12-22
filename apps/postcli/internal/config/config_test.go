package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestDefaults(t *testing.T) {
	res, err := Loader{Env: envOf(nil)}.Load()
	if err != nil {
		t.Fatal(err)
	}
	c := res.Config
	if c.UI.Theme != "default" || !c.UI.Mouse || c.UI.Sidebar.Width != 30 || c.Request.Timeout != "30s" ||
		c.Mouse.DoubleClickMS != 400 || c.Editor.TabWidth != 4 || len(c.Network.NoProxy) != 2 || c.Response.MaxBodyMB != 50 {
		t.Errorf("defaults = %+v", c)
	}
	if v, src, _ := res.Value("ui.theme"); v != "default" || src != SourceDefault {
		t.Errorf("value = %q from %q", v, src)
	}
}

func TestLayersPriority(t *testing.T) {
	dir := t.TempDir()
	user := write(t, dir, "user.yaml", "ui:\n  theme: nord\n  sidebar:\n    width: 40\nrequest:\n  timeout: 5s\n")
	proj := write(t, dir, "proj/.postcli/config.yaml", "ui:\n  theme: dracula\nrequest:\n  headers:\n    X-A: one\n")
	res, err := Loader{
		UserFile: user, ProjectFile: proj,
		Env: envOf(map[string]string{"POSTCLI_REQUEST_TIMEOUT": "9s", "POSTCLI_NETWORK_NO_PROXY": "a.com, b.com"}),
		Set: map[string]string{"ui.sidebar.width": "50", "request.headers.X-B": "two"},
	}.Load()
	if err != nil {
		t.Fatal(err)
	}
	c := res.Config
	if c.UI.Theme != "dracula" {
		t.Errorf("theme = %q (project must win over user)", c.UI.Theme)
	}
	if c.Request.Timeout != "9s" {
		t.Errorf("timeout = %q (env must win over files)", c.Request.Timeout)
	}
	if c.UI.Sidebar.Width != 50 {
		t.Errorf("width = %d (flag must win)", c.UI.Sidebar.Width)
	}
	if len(c.Network.NoProxy) != 2 || c.Network.NoProxy[1] != "b.com" {
		t.Errorf("no_proxy = %v", c.Network.NoProxy)
	}
	if c.Request.Headers["X-A"] != "one" || c.Request.Headers["X-B"] != "two" {
		t.Errorf("headers = %v", c.Request.Headers)
	}
	for path, want := range map[string]string{
		"ui.theme": SourceProject, "request.timeout": SourceEnv, "ui.sidebar.width": SourceFlag, "ui.mouse": SourceDefault,
	} {
		if _, src, _ := res.Value(path); src != want {
			t.Errorf("source of %s = %q, want %q", path, src, want)
		}
	}
	if len(res.Files) != 2 {
		t.Errorf("files = %v", res.Files)
	}
}

func TestProfiles(t *testing.T) {
	dir := t.TempDir()
	user := write(t, dir, "c.yaml", "ui:\n  theme: nord\nprofiles:\n  work:\n    ui:\n      theme: dracula\n    network:\n      proxy: http://proxy:3128\n")
	res, err := Loader{UserFile: user, Profile: "work", Env: envOf(nil)}.Load()
	if err != nil || res.Config.UI.Theme != "dracula" || res.Config.Network.Proxy != "http://proxy:3128" || res.Profile != "work" {
		t.Fatalf("flag profile: %+v %v", res.Config.UI, err)
	}
	res, err = Loader{UserFile: user, Env: envOf(map[string]string{"POSTCLI_PROFILE": "work"})}.Load()
	if err != nil || res.Config.UI.Theme != "dracula" {
		t.Errorf("env profile: %v", err)
	}
	// The env variable has priority over the profile.
	res, _ = Loader{UserFile: user, Profile: "work", Env: envOf(map[string]string{"POSTCLI_UI_THEME": "dracula"})}.Load()
	if res.Config.UI.Theme != "dracula" {
		t.Errorf("theme = %q", res.Config.UI.Theme)
	}
	if _, err := (Loader{UserFile: user, Profile: "nope", Env: envOf(nil)}).Load(); err == nil || !strings.Contains(err.Error(), "known profiles: work") {
		t.Errorf("unknown profile: %v", err)
	}
	// A profile is validated too.
	bad := write(t, dir, "bad.yaml", "profiles:\n  x:\n    ui:\n      sidebar:\n        width: 500\n")
	if _, err := (Loader{UserFile: bad, Env: envOf(nil)}).Load(); err == nil || !strings.Contains(err.Error(), "at most 120") {
		t.Errorf("profile validation: %v", err)
	}
}

func TestErrorsHaveFileLineAndKey(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "config.yaml", "ui:\n  theme: dark\n  sidebar:\n    width: 500\n    positon: left\nrequest:\n  timeout: soon\n  verify_tls: maybe\nmouse:\n  scroll_speed: 0\n")
	_, err := Loader{UserFile: p, Env: envOf(nil)}.Load()
	if err == nil {
		t.Fatal("want errors")
	}
	errs, ok := err.(Errors)
	if !ok {
		t.Fatalf("type = %T", err)
	}
	want := []string{
		p + ":4: ui.sidebar.width: must be at most 120 (got 500)",
		p + ":5: ui.sidebar: unknown setting \"positon\" (did you mean \"position\"?)",
		p + ":7: request.timeout: has a wrong format",
		p + ":8: request.verify_tls: must be true or false (got \"maybe\")",
		p + ":10: mouse.scroll_speed: must be at least 1 (got 0)",
	}
	if len(errs) != len(want) {
		t.Fatalf("errors:\n%s", err)
	}
	for i, w := range want {
		if !strings.HasPrefix(errs[i].Error(), w) {
			t.Errorf("error %d = %q, want prefix %q", i, errs[i], w)
		}
	}
	// A broken YAML file.
	b := write(t, dir, "broken.yaml", "ui: [\n")
	if _, err := (Loader{UserFile: b, Env: envOf(nil)}).Load(); err == nil || !strings.Contains(err.Error(), b) {
		t.Errorf("broken: %v", err)
	}
}

func TestEnvAndFlagErrors(t *testing.T) {
	_, err := Loader{Env: envOf(map[string]string{"POSTCLI_UI_SIDEBAR_WIDTH": "wide", "POSTCLI_UI_LAYOUT": "diagonal"}),
		Set: map[string]string{"ui.themee": "x", "mouse.scroll_speed": "99"}}.Load()
	if err == nil {
		t.Fatal("want errors")
	}
	s := err.Error()
	for _, part := range []string{
		"environment variable POSTCLI_UI_SIDEBAR_WIDTH", "must be an integer",
		"POSTCLI_UI_LAYOUT", "must be one of: horizontal, vertical",
		"unknown setting \"ui.themee\" (did you mean \"ui.theme\"?)", "must be at most 20",
	} {
		if !strings.Contains(s, part) {
			t.Errorf("the error lacks %q:\n%s", part, s)
		}
	}
}

func TestKeysFileFlag(t *testing.T) {
	dir := t.TempDir()
	k := write(t, dir, "keys.yaml", "keys:\n  send: [\"ctrl+j\"]\n")
	res, err := Loader{KeysFile: k, Env: envOf(nil)}.Load()
	if err != nil || res.Config.Keys["send"][0] != "ctrl+j" {
		t.Fatalf("keys = %v, %v", res.Config.Keys, err)
	}
	if _, err := (Loader{KeysFile: filepath.Join(dir, "none.yaml"), Env: envOf(nil)}).Load(); err == nil {
		t.Error("a missing key file must fail")
	}
}

func TestSetValuesKeepsComments(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "config.yaml", "# my config\nui:\n  theme: nord # favorite\n")
	if err := SetValues(p, map[string]string{"ui.theme": "dracula", "ui.sidebar.width": "44", "network.no_proxy": "x.com,y.com", "request.headers.X-A": "1"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	s := string(data)
	for _, part := range []string{"# my config", "# favorite", "theme: dracula", "width: 44", "- x.com", "X-A:"} {
		if !strings.Contains(s, part) {
			t.Errorf("the file lacks %q:\n%s", part, s)
		}
	}
	res, err := Loader{UserFile: p, Env: envOf(nil)}.Load()
	if err != nil || res.Config.UI.Sidebar.Width != 44 || res.Config.Request.Headers["X-A"] != "1" {
		t.Fatalf("reload: %v", err)
	}
	// A wrong value changes nothing.
	before, _ := os.ReadFile(p)
	if err := SetValues(p, map[string]string{"ui.sidebar.width": "5"}); err == nil {
		t.Error("width 5 must fail")
	}
	if err := SetValues(p, map[string]string{"ui.nothing": "5"}); err == nil {
		t.Error("an unknown key must fail")
	}
	after, _ := os.ReadFile(p)
	if string(before) != string(after) {
		t.Error("the file changed after an error")
	}
	// A new file in a new folder.
	n := filepath.Join(dir, "new", "config.yaml")
	if err := SetValues(n, map[string]string{"ui.zen": "true"}); err != nil {
		t.Fatal(err)
	}
	if res, err := (Loader{UserFile: n, Env: envOf(nil)}).Load(); err != nil || !res.Config.UI.Zen {
		t.Errorf("new file: %v", err)
	}
}

func TestFindProjectFile(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, ".postcli/config.yaml", "")
	sub := filepath.Join(dir, "a", "b")
	_ = os.MkdirAll(sub, 0o755)
	if got, err := FindProjectFile(sub); err != nil || got != p {
		t.Errorf("found %q, want %q", got, p)
	}
}

func TestEntries(t *testing.T) {
	res, _ := Loader{Env: envOf(nil)}.Load()
	es := res.Entries()
	if len(es) < 40 {
		t.Errorf("only %d entries", len(es))
	}
	for _, e := range es {
		if e.Description == "" {
			t.Errorf("%s has no description", e.Path)
		}
	}
}
