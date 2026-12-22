package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
)

func setCommands(t *testing.T, a *App, cmds ...config.Command) {
	t.Helper()
	cfg := a.cfg
	cfg.Commands = cmds
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
}

func envRef(name string) string {
	if runtime.GOOS == "windows" {
		return "%" + name + "%"
	}
	return "$" + name
}

// ---- custom commands ----

func TestCustomCommandInPalette(t *testing.T) {
	a := newHistApp(t, twoBranchRepo(t))
	press(a, "ctrl+p")
	typeText(a, "hello")
	if len(a.modal.shown) != 0 {
		t.Fatal("no custom command yet")
	}
	press(a, "esc")
	setCommands(t, a, config.Command{Name: "Say hello", Command: "echo  hello-custom"})
	press(a, "ctrl+p")
	typeText(a, "say hello")
	if len(a.modal.shown) != 1 || a.modal.shown[0].Key != "run" {
		t.Fatalf("the palette must list the command: %+v", a.modal.shown)
	}
	if out := view(a); !strings.Contains(out, "Say hello:  echo hello-custom") {
		t.Fatalf("the palette shows the name and the command\n%s", out)
	}
	press(a, "esc")
	press(a, "ctrl+p")
	typeText(a, "run")
	if len(a.modal.shown) != 1 {
		t.Fatalf("the word run must list the custom commands: %d", len(a.modal.shown))
	}
}

func TestCustomCommandAsksOncePerSession(t *testing.T) {
	a := newHistApp(t, twoBranchRepo(t))
	setCommands(t, a, config.Command{Name: "Say hello", Command: "echo hello-custom"})
	run := func() {
		press(a, "ctrl+p")
		typeText(a, "say hello")
		press(a, "enter")
	}
	run()
	if a.modal == nil || a.modal.kind != modalConfirm || !strings.Contains(a.modal.title, "Say hello") {
		t.Fatalf("a confirmation expected: %+v", a.modal)
	}
	out := view(a)
	for _, want := range []string{"echo hello-custom", a.repo.Root(), "GITLANE_HASH"} {
		if !strings.Contains(out, want) {
			t.Errorf("the confirmation must show %q\n%s", want, out)
		}
	}
	press(a, "n") // refuse: nothing runs
	if a.modal != nil || a.cmdOK["echo hello-custom"] {
		t.Fatalf("a refused command must not run: modal %+v", a.modal)
	}
	run()
	press(a, "y")
	if a.modal == nil || a.modal.kind != modalMessage || !strings.Contains(a.modal.text, "hello-custom") {
		t.Fatalf("the output must be shown: %+v", a.modal)
	}
	if !strings.Contains(a.modal.title, "done") {
		t.Fatalf("title %q", a.modal.title)
	}
	press(a, "x") // close the message
	run()
	if a.modal == nil || a.modal.kind != modalMessage {
		t.Fatalf("the second run must start at once: %+v", a.modal)
	}
}

func TestCustomCommandEnvironment(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	setCommands(t, a, config.Command{Name: "Env", Command: "echo ROOT=" + envRef("GITLANE_ROOT") + " HASH=" + envRef("GITLANE_HASH") + " BRANCH=" + envRef("GITLANE_BRANCH")})
	press(a, "ctrl+p")
	typeText(a, "env")
	press(a, "enter")
	press(a, "y")
	if a.modal == nil || a.modal.kind != modalMessage {
		t.Fatalf("output expected: %+v", a.modal)
	}
	text := a.modal.text
	if !strings.Contains(text, "HASH="+a.commits[0].Hash) {
		t.Errorf("the hash of the selected commit is missing: %q", text)
	}
	if !strings.Contains(text, "BRANCH=main") {
		t.Errorf("the branch is missing: %q", text)
	}
	if !strings.Contains(text, "ROOT=") || strings.Contains(text, "ROOT=\n") {
		t.Errorf("the root is missing: %q", text)
	}
}

func TestCustomCommandFailureAndNoOutput(t *testing.T) {
	a := newHistApp(t, twoBranchRepo(t))
	setCommands(t, a,
		config.Command{Name: "Fail", Command: "echo broken && exit 3"},
		config.Command{Name: "Quiet", Command: "exit 0"})
	press(a, "ctrl+p")
	typeText(a, "fail")
	press(a, "enter")
	press(a, "y")
	if a.modal == nil || !strings.Contains(a.modal.title, "failed") || !strings.Contains(a.modal.text, "broken") ||
		!strings.Contains(a.modal.text, "exit status 3") {
		t.Fatalf("a failure dialog with the output expected: %+v", a.modal)
	}
	press(a, "x")
	press(a, "ctrl+p")
	typeText(a, "quiet")
	press(a, "enter")
	press(a, "y")
	if a.modal != nil || !strings.Contains(a.status, "Quiet: done") {
		t.Fatalf("a command without output ends with a status line: modal %+v, status %q", a.modal, a.status)
	}
}

func TestCustomCommandChangesAreSeenAfterTheRun(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	setCommands(t, a, config.Command{Name: "Make file", Command: "echo data> made.txt"})
	press(a, "ctrl+p")
	typeText(a, "make file")
	press(a, "enter")
	press(a, "y")
	if _, err := os.Stat(filepath.Join(g.Dir, "made.txt")); err != nil {
		t.Fatalf("the command runs in the root folder: %v", err)
	}
	press(a, "x")
	found := false
	for _, e := range a.work.unstaged {
		found = found || e.Path == "made.txt"
	}
	if !found {
		t.Fatalf("the status must refresh after the command: %+v", a.work.unstaged)
	}
}

func TestCustomCommandUnknownIndexAndTail(t *testing.T) {
	a := newHistApp(t, twoBranchRepo(t))
	if cmd := a.runCustom(4); cmd != nil || !strings.Contains(a.status, "does not exist") {
		t.Fatalf("status %q", a.status)
	}
	long := strings.Repeat("line\n", 100) + "last"
	got := tail(long)
	if !strings.HasPrefix(got, "…\n") || !strings.HasSuffix(got, "last") || strings.Count(got, "\n") != userOutLines {
		t.Fatalf("tail = %q", got)
	}
	if got := tail("one\r\ntwo\r\n"); got != "one\ntwo" {
		t.Fatalf("tail = %q", got)
	}
	if got := tail(strings.Repeat("é", 5000)); len([]rune(got)) > userOutChars+2 {
		t.Fatal("the output must be cut by size")
	}
}

// ---- theme presets ----

func TestPresetsCoverEveryColorName(t *testing.T) {
	for _, p := range config.ThemePresets {
		colors := config.ThemePreset(p)
		if p == "default" {
			if colors != nil {
				t.Errorf("the default preset has no colors")
			}
			continue
		}
		if err := CheckColors(colors); err != nil {
			t.Errorf("%s: %v", p, err)
		}
		var names []string
		for n, v := range colors {
			names = append(names, n)
			if !config.ValidColor(v.Light) || !config.ValidColor(v.Dark) {
				t.Errorf("%s.%s: invalid color %+v", p, n, v)
			}
		}
		if len(names) != len(ColorNames()) {
			t.Errorf("%s has %d colors, want %d", p, len(names), len(ColorNames()))
		}
	}
}

func TestThemePresetChangesTheTheme(t *testing.T) {
	a, path := settingsApp(t)
	base := a.theme.Branch.GetForeground()
	press(a, ",")
	selectSetting(t, a, "Theme preset")
	press(a, "enter") // default -> nord
	if a.cfg.Theme != "nord" {
		t.Fatalf("theme = %q", a.cfg.Theme)
	}
	if a.theme.Branch.GetForeground() == base {
		t.Fatal("the preset must change the colors")
	}
	saved, err := config.Load(path, true)
	if err != nil || saved.Theme != "nord" {
		t.Fatalf("saved %+v, %v", saved.Theme, err)
	}
	if !strings.Contains(view(a), "nord") {
		t.Fatalf("the row must show the preset\n%s", view(a))
	}
	// An own color stays above the preset. Reset shows the preset color again.
	a.changeConfig(func(c *config.Config) {
		c.Colors = map[string]config.ColorValue{"branch": {Light: "#010203", Dark: "#040506"}}
	})
	if got := effectiveColor(a.cfg, "branch", true); got != "#040506" {
		t.Fatalf("own color = %s", got)
	}
	a.changeConfig(func(c *config.Config) { delete(c.Colors, "branch") })
	if got, want := effectiveColor(a.cfg, "branch", true), config.ThemePreset("nord")["branch"].Dark; got != want {
		t.Fatalf("after the reset: %s, want %s", got, want)
	}
	for i := 0; i < len(config.ThemePresets)-1; i++ {
		press(a, "enter")
	}
	if a.cfg.Theme != "default" || a.theme.Branch.GetForeground() != base {
		t.Fatalf("a full cycle returns to the default: %q", a.cfg.Theme)
	}
}

func TestThemeExportImport(t *testing.T) {
	cfg := config.Default()
	cfg.Theme = "gruvbox"
	cfg.Colors = map[string]config.ColorValue{"tag": {Light: "#111111", Dark: "#222222"}}
	data, err := ExportTheme(cfg)
	if err != nil {
		t.Fatal(err)
	}
	colors, err := config.ParseTheme(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(colors) != len(ColorNames()) {
		t.Fatalf("export has %d colors, want %d", len(colors), len(ColorNames()))
	}
	if colors["tag"].Dark != "#222222" || colors["branch"] != config.ThemePreset("gruvbox")["branch"] {
		t.Fatalf("the export must hold the colors in use: %+v %+v", colors["tag"], colors["branch"])
	}
	other := config.Default()
	other.Theme = "nord"
	if err := ImportTheme(&other, data); err != nil {
		t.Fatal(err)
	}
	if other.Theme != "default" || other.Colors["tag"].Light != "#111111" {
		t.Fatalf("import: %q %+v", other.Theme, other.Colors["tag"])
	}
	for _, n := range ColorNames() {
		if effectiveColor(other, n, true) != effectiveColor(cfg, n, true) || effectiveColor(other, n, false) != effectiveColor(cfg, n, false) {
			t.Errorf("%s differs after the round trip", n)
		}
	}
	for name, bad := range map[string]string{
		"unknown name":    `{"colors":{"nope":"#ffffff"}}`,
		"invalid color":   `{"colors":{"tag":"red"}}`,
		"empty":           `{"colors":{}}`,
		"unknown field":   `{"color":{"tag":"#ffffff"}}`,
		"not json":        `tag`,
		"unknown section": `{"colors":{"tag":"#ffffff"},"x":1}`,
	} {
		c := config.Default()
		if err := ImportTheme(&c, []byte(bad)); err == nil {
			t.Errorf("%s: an error is expected", name)
		}
		if c.Colors != nil || c.Theme != "default" {
			t.Errorf("%s: a failed import must not change the configuration", name)
		}
	}
	part := config.Default()
	if err := ImportTheme(&part, []byte(`{"colors":{"tag":"#ffffff"}}`)); err != nil || len(part.Colors) != 1 {
		t.Fatalf("a file with one color is valid: %v", err)
	}
}

// ---- key map presets ----

func TestKeyMapPresetInSettings(t *testing.T) {
	a, _ := settingsApp(t)
	if a.keys.ForcePush.Matches("ctrl+x") || !a.keys.ForcePush.Matches("ctrl+f") {
		t.Fatal("the default force push key is ctrl+f")
	}
	press(a, ",")
	selectSetting(t, a, "Key map preset (default, vim)")
	press(a, "enter")
	if a.cfg.KeyMap != "vim" {
		t.Fatalf("keymap = %q", a.cfg.KeyMap)
	}
	if !a.keys.PageDown.Matches("ctrl+f") || !a.keys.PageUp.Matches("ctrl+b") ||
		!a.keys.Blame.Matches("ctrl+g") || !a.keys.ForcePush.Matches("ctrl+x") || a.keys.ForcePush.Matches("ctrl+f") {
		t.Fatalf("the vim preset is not active: %+v", a.keys)
	}
	press(a, "enter")
	if a.cfg.KeyMap != "default" || !a.keys.ForcePush.Matches("ctrl+f") {
		t.Fatal("a second change returns to the default keys")
	}
}

func TestKeyPresetKeysSurviveThePalette(t *testing.T) {
	for _, preset := range config.KeyPresets {
		cfg := config.Default()
		cfg.KeyMap = preset
		keys := config.DefaultKeys()
		if err := cfg.ApplyKeys(&keys); err != nil {
			t.Fatalf("%s: %v", preset, err)
		}
		for _, b := range keys.FullHelp() {
			for _, k := range b.Keys {
				if km, ok := keyMsg(k); !ok || km.String() != k {
					t.Errorf("%s: key %q gives %q", preset, k, km.String())
				}
			}
		}
	}
}

// ---- status items ----

func TestStatusBarItems(t *testing.T) {
	g := twoBranchRepo(t)
	g.Write("a.txt", "changed\n")
	g.Git("stash")
	a := newHistApp(t, g)
	drain(a, a.refreshWork())
	a.refs = []git.Ref{{Kind: git.RefLocal, IsHead: true, Name: "main", Ahead: 2, Behind: 1}}
	bar := func() string { return ansi.Strip(a.titleBar()) }
	if got := bar(); !strings.Contains(got, "↑2 ↓1") || !strings.Contains(got, "stash 1") {
		t.Fatalf("the title bar must show all items: %q", got)
	}
	a.work.status.InProgress = "merge"
	if got := bar(); !strings.Contains(got, "MERGE IN PROGRESS") {
		t.Fatalf("operation: %q", got)
	}
	for name, off := range map[string]func(*config.StatusBar){
		"↑2 ↓1":             func(s *config.StatusBar) { s.AheadBehind = false },
		"stash 1":           func(s *config.StatusBar) { s.Stash = false },
		"MERGE IN PROGRESS": func(s *config.StatusBar) { s.Operation = false },
	} {
		cfg := config.Default()
		off(&cfg.StatusBar)
		if err := a.ApplyConfig(cfg); err != nil {
			t.Fatal(err)
		}
		got := bar()
		if strings.Contains(got, name) {
			t.Errorf("%q must be hidden: %q", name, got)
		}
		for _, other := range []string{"↑2 ↓1", "stash 1", "MERGE IN PROGRESS"} {
			if other != name && !strings.Contains(got, other) {
				t.Errorf("%q must stay visible when %q is off: %q", other, name, got)
			}
		}
	}
}

func TestStatusBarSettingsRows(t *testing.T) {
	a, path := settingsApp(t)
	press(a, ",")
	for _, label := range []string{"Show ahead / behind", "Show stash count", "Show operation in progress"} {
		selectSetting(t, a, label)
		press(a, "enter")
	}
	if a.cfg.StatusBar != (config.StatusBar{}) {
		t.Fatalf("all items must be off: %+v", a.cfg.StatusBar)
	}
	saved, err := config.Load(path, true)
	if err != nil || saved.StatusBar != (config.StatusBar{}) {
		t.Fatalf("saved: %+v, %v", saved.StatusBar, err)
	}
}

// ---- layouts ----

func layoutApp(t *testing.T) (*App, string) {
	a, path := settingsApp(t)
	return a, path
}

func TestLayoutsSaveLoadRemove(t *testing.T) {
	a, path := layoutApp(t)
	press(a, "ctrl+y")
	if a.screen == nil || a.screen.kind != screenLayouts {
		t.Fatalf("layouts screen expected: %+v", a.screen)
	}
	press(a, "enter")
	if !strings.Contains(a.status, "No layouts yet") {
		t.Fatalf("status = %q", a.status)
	}
	press(a, "a")
	typeText(a, "wide")
	press(a, "enter")
	orig := a.cfg.Layout
	if got, ok := a.cfg.Layouts["wide"]; !ok || got != orig {
		t.Fatalf("the layout must be saved: %+v", a.cfg.Layouts)
	}
	if out := view(a); !strings.Contains(out, "wide") || !strings.Contains(out, "(current)") || !strings.Contains(out, "list 55%") {
		t.Fatalf("the screen must show the layout\n%s", out)
	}
	saved, err := config.Load(path, true)
	if err != nil || saved.Layouts["wide"] != orig {
		t.Fatalf("saved: %+v, %v", saved.Layouts, err)
	}
	// Change the layout, save it, then load the first one.
	a.changeConfig(func(c *config.Config) { c.Layout.TopHeightPercent = 70; c.Layout.SideBySide = true })
	a.refreshLayouts()
	if a.screen.layouts[0].current {
		t.Fatal("the saved layout is not the current one after a change")
	}
	press(a, "a")
	typeText(a, "tall")
	press(a, "enter")
	if len(a.screen.layouts) != 2 || a.screen.layouts[0].name != "tall" || !a.screen.layouts[0].current || a.screen.layouts[1].current {
		t.Fatalf("rows: %+v", a.screen.layouts)
	}
	press(a, "down") // wide
	press(a, "enter")
	if a.cfg.Layout != orig {
		t.Fatalf("the layout must be loaded: %+v", a.cfg.Layout)
	}
	if a.sbs {
		t.Fatal("the side-by-side option must follow the layout")
	}
	if !a.screen.layouts[1].current || a.screen.layouts[0].current {
		t.Fatalf("the current mark must move: %+v", a.screen.layouts)
	}
	// Remove "wide" with a confirmation.
	press(a, "x")
	if a.modal == nil || a.modal.kind != modalConfirm || !strings.Contains(a.modal.text, "wide") {
		t.Fatalf("confirmation expected: %+v", a.modal)
	}
	press(a, "n")
	if _, ok := a.cfg.Layouts["wide"]; !ok {
		t.Fatal("a refused removal must keep the layout")
	}
	press(a, "x")
	press(a, "y")
	if _, ok := a.cfg.Layouts["wide"]; ok || len(a.screen.layouts) != 1 {
		t.Fatalf("the layout must be removed: %+v", a.cfg.Layouts)
	}
	press(a, "esc")
	if a.screen != nil {
		t.Fatal("esc closes the screen")
	}
}

func TestLayoutsReplaceAndIgnoreEmptyName(t *testing.T) {
	a, _ := layoutApp(t)
	press(a, "ctrl+y")
	press(a, "a")
	typeText(a, "one")
	press(a, "enter")
	a.changeConfig(func(c *config.Config) { c.Layout.RefsWidth = 30 })
	press(a, "a")
	typeText(a, "one")
	press(a, "enter")
	if len(a.cfg.Layouts) != 1 || a.cfg.Layouts["one"].RefsWidth != 30 {
		t.Fatalf("the same name must replace the layout: %+v", a.cfg.Layouts)
	}
	press(a, "a")
	press(a, "enter") // empty name
	if len(a.cfg.Layouts) != 1 {
		t.Fatalf("an empty name must not save: %+v", a.cfg.Layouts)
	}
	if !strings.Contains(view(a), "branches 30") {
		t.Fatalf("the row must show the width\n%s", view(a))
	}
}

func TestLayoutsDoNotShareTheMapWithOldConfig(t *testing.T) {
	a, _ := layoutApp(t)
	old := a.cfg
	press(a, "ctrl+y")
	press(a, "a")
	typeText(a, "x")
	press(a, "enter")
	if len(old.Layouts) != 0 {
		t.Fatal("changeConfig must copy the layouts map")
	}
}

func TestLayoutsAndPresetsInHelpAndPalette(t *testing.T) {
	keys := config.DefaultKeys()
	found := false
	for _, b := range keys.PaletteItems() {
		found = found || b.Help == keys.Layouts.Help
	}
	if !found {
		t.Error("layouts must be in the palette")
	}
	a := newHistApp(t, twoBranchRepo(t))
	if !strings.Contains(strings.Join(a.helpLines(), "\n"), "ctrl+y") {
		t.Error("the help view misses ctrl+y")
	}
}
