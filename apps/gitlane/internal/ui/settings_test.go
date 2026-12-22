package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git/gittest"
)

func TestTailwindPalette(t *testing.T) {
	if len(tailwind) != 22 {
		t.Fatalf("hues = %d", len(tailwind))
	}
	re := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	seen := map[string]bool{}
	for _, h := range tailwind {
		if seen[h.Name] {
			t.Errorf("duplicate hue %s", h.Name)
		}
		seen[h.Name] = true
		for i, v := range h.Shades {
			if !re.MatchString(v) {
				t.Errorf("%s-%s = %q", h.Name, twShades[i], v)
			}
		}
		// Shades go from light to dark.
		if h.Shades[0] == h.Shades[10] {
			t.Errorf("%s has no gradient", h.Name)
		}
	}
	for _, name := range []string{"red", "blue", "emerald", "slate"} {
		if !seen[name] {
			t.Errorf("missing hue %s", name)
		}
	}
	if tailwind[16].Name != "blue" && tailwind[15].Name != "blue" {
		t.Log("blue position changed")
	}
}

func settingsApp(t *testing.T) (*App, string) {
	t.Helper()
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("first")
	a := newHistApp(t, g)
	path := filepath.Join(t.TempDir(), "cfg", "config.json")
	a.SetConfigPath(path)
	return a, path
}

func selectSetting(t *testing.T, a *App, label string) {
	t.Helper()
	for i, it := range settingItems() {
		if it.label == label {
			a.screen.list.set(i, len(settingItems()), 10)
			return
		}
	}
	t.Fatalf("setting %q not found", label)
}

func TestSettingsToggleSavesFile(t *testing.T) {
	a, path := settingsApp(t)
	press(a, ",")
	if a.screen == nil || a.screen.kind != screenSettings {
		t.Fatal("settings screen expected")
	}
	out := view(a)
	for _, want := range []string{"Settings", "Mouse", "Date format", "Colors", "added"} {
		if !strings.Contains(out, want) {
			t.Errorf("settings view misses %q\n%s", want, out)
		}
	}
	selectSetting(t, a, "Mouse (click and wheel)")
	press(a, "enter")
	if !a.cfg.Mouse {
		t.Fatal("mouse must be on")
	}
	saved, err := config.Load(path, true)
	if err != nil || !saved.Mouse {
		t.Fatalf("saved = %+v, err %v", saved, err)
	}
	selectSetting(t, a, "Show author column")
	press(a, "enter")
	if a.cfg.View.ShowAuthor {
		t.Fatal("author must be off")
	}
	selectSetting(t, a, "Tab width in diffs")
	press(a, "enter")
	press(a, "enter")
	if a.cfg.View.TabWidth != 6 || a.theme.Tab != "      " {
		t.Fatalf("tab width %d, theme %q", a.cfg.View.TabWidth, a.theme.Tab)
	}
	selectSetting(t, a, "Tab width in diffs")
	for i := 0; i < 10; i++ {
		press(a, "right")
	}
	if a.cfg.View.TabWidth != 8 {
		t.Fatalf("tab width must stop at 8, got %d", a.cfg.View.TabWidth)
	}
	press(a, "esc")
	if a.screen != nil {
		t.Fatal("esc must close")
	}
}

func TestSettingsDateFormatAndViewOptions(t *testing.T) {
	a, _ := settingsApp(t)
	press(a, ",")
	selectSetting(t, a, "Date format")
	press(a, "enter")
	press(a, "esc")
	row, _ := a.commitRow(0, 100)
	if !strings.Contains(row, "/") {
		t.Fatalf("row must use the new date format: %q", row)
	}
	press(a, ",")
	selectSetting(t, a, "Show author column")
	press(a, "enter")
	press(a, "esc")
	if row, _ := a.commitRow(0, 100); strings.Contains(row, "Test User") {
		t.Fatalf("author column must be hidden: %q", row)
	}
}

func TestSettingsBranchPaneWidth(t *testing.T) {
	a, _ := settingsApp(t)
	press(a, ",")
	selectSetting(t, a, "Branch pane width (0 = auto)")
	press(a, "right")
	if a.cfg.Layout.RefsWidth != 12 {
		t.Fatalf("width = %d", a.cfg.Layout.RefsWidth)
	}
	press(a, "right")
	if a.cfg.Layout.RefsWidth != 14 {
		t.Fatalf("width = %d", a.cfg.Layout.RefsWidth)
	}
	press(a, "left")
	press(a, "left")
	if a.cfg.Layout.RefsWidth != 0 {
		t.Fatalf("width = %d", a.cfg.Layout.RefsWidth)
	}
}

func TestColorPickerChoosesTailwindColor(t *testing.T) {
	a, path := settingsApp(t)
	press(a, ",")
	selectSetting(t, a, "added")
	press(a, "tab") // light variant
	press(a, "tab") // dark variant again
	press(a, "enter")
	if a.screen.picker == nil {
		t.Fatal("picker expected")
	}
	if out := view(a); !strings.Contains(out, "Tailwind") || !strings.Contains(out, "emerald") || !strings.Contains(out, "950") {
		t.Fatalf("picker view:\n%s", out)
	}
	// Go to the first row (slate) and the third shade: slate-200.
	press(a, "g")
	press(a, "right")
	press(a, "right")
	if hex, name := a.screen.picker.current(); name != "slate-200" || hex != "#e2e8f0" {
		t.Fatalf("current = %s %s", name, hex)
	}
	press(a, "enter")
	if a.screen.picker != nil {
		t.Fatal("picker must close")
	}
	want := config.ColorValue{Light: defaultColor("added", false), Dark: "#e2e8f0"}
	if got := a.cfg.Colors["added"]; got != want {
		t.Fatalf("color = %+v, want %+v", got, want)
	}
	saved, err := config.Load(path, true)
	if err != nil || saved.Colors["added"] != want {
		t.Fatalf("saved = %+v, err %v", saved.Colors, err)
	}
	if hexOf(a.theme.Added.GetForeground()) != "#e2e8f0" {
		t.Fatalf("theme color = %s", hexOf(a.theme.Added.GetForeground()))
	}
	// Reset to the default.
	press(a, "x")
	if _, ok := a.cfg.Colors["added"]; ok {
		t.Fatal("reset must remove the override")
	}
	if hexOf(a.theme.Added.GetForeground()) != defaultColor("added", true) {
		t.Fatal("theme must return to the default")
	}
}

func TestColorPickerHexInputAndCancel(t *testing.T) {
	a, _ := settingsApp(t)
	press(a, ",")
	selectSetting(t, a, "branch")
	press(a, "enter")
	press(a, "#")
	typeText(a, "zzz")
	press(a, "enter")
	if !strings.Contains(a.status, "Invalid") || a.screen.picker == nil {
		t.Fatalf("invalid color must be refused, status %q", a.status)
	}
	a.screen.picker.input.SetValue("#123456") // still in hex mode after the error
	press(a, "enter")
	if a.screen.picker != nil {
		t.Fatal("picker must close")
	}
	if a.cfg.Colors["branch"].Dark != "#123456" && a.cfg.Colors["branch"].Light != "#123456" {
		t.Fatalf("colors = %+v", a.cfg.Colors)
	}
	press(a, "enter")
	press(a, "esc") // closes the picker only
	if a.screen == nil || a.screen.picker != nil {
		t.Fatal("esc must close the picker and keep the settings")
	}
}

func TestColorPickerStartsAtCurrentColor(t *testing.T) {
	a, _ := settingsApp(t)
	cfg := a.cfg
	cfg.Colors = map[string]config.ColorValue{"tag": {Light: "#3b82f6", Dark: "#3b82f6"}}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	press(a, ",")
	selectSetting(t, a, "tag")
	press(a, "enter")
	if _, name := a.screen.picker.current(); name != "blue-500" {
		t.Fatalf("picker starts at %s", name)
	}
}

func TestPickerFitsSmallTerminal(t *testing.T) {
	a, _ := settingsApp(t)
	a.Update(sizeMsg(70, 16))
	press(a, ",")
	selectSetting(t, a, "added")
	press(a, "enter")
	press(a, "G")
	for _, line := range strings.Split(view(a), "\n") {
		if len([]rune(line)) > 400 {
			t.Fatal("line too long")
		}
	}
	if !strings.Contains(view(a), "base") {
		t.Fatalf("base row must scroll into view:\n%s", view(a))
	}
}

func TestProjectsAddSwitchRemove(t *testing.T) {
	a, path := settingsApp(t)
	other := gittest.New(t)
	other.Write("b.txt", "b\n")
	other.Commit("other repo commit")
	plainDir := t.TempDir()

	press(a, "ctrl+o")
	if a.screen == nil || a.screen.kind != screenProjects {
		t.Fatal("projects screen expected")
	}
	if !strings.Contains(view(a), "Projects (0)") {
		t.Fatalf("empty list expected:\n%s", view(a))
	}
	press(a, "a")
	if a.modal == nil || a.modal.kind != modalInput {
		t.Fatal("path dialog expected")
	}
	a.modal.input.SetValue(plainDir)
	press(a, "enter")
	if a.modal == nil || !strings.Contains(a.modal.title, "Cannot add") {
		t.Fatalf("a folder without a repository must be refused: %+v", a.modal)
	}
	press(a, "x")
	press(a, "a")
	a.modal.input.SetValue(other.Dir)
	press(a, "enter")
	if len(a.cfg.Projects) != 1 {
		t.Fatalf("projects = %v", a.cfg.Projects)
	}
	saved, _ := config.Load(path, true)
	if len(saved.Projects) != 1 {
		t.Fatalf("saved projects = %v", saved.Projects)
	}
	// Adding the same folder twice does nothing.
	press(a, "a")
	a.modal.input.SetValue(other.Dir)
	press(a, "enter")
	if len(a.cfg.Projects) != 1 {
		t.Fatalf("duplicate added: %v", a.cfg.Projects)
	}
	if out := view(a); !strings.Contains(out, "Projects (1)") {
		t.Fatalf("view:\n%s", out)
	}

	press(a, "enter") // switch
	if a.screen != nil {
		t.Fatal("screen must close")
	}
	if !samePath(a.repo.Root(), other.Dir) {
		t.Fatalf("repo = %s", a.repo.Root())
	}
	if len(a.commits) != 1 || a.commits[0].Subject != "other repo commit" {
		t.Fatalf("commits = %+v", a.commits)
	}
	out := view(a)
	if !strings.Contains(out, "other repo commit") || strings.Contains(out, "first") {
		t.Fatalf("view must show the new repository:\n%s", out)
	}
	if a.cfgPath != path || len(a.cfg.Projects) != 1 || a.width != 120 {
		t.Fatal("configuration and size must survive the switch")
	}

	press(a, "ctrl+o")
	press(a, "x")
	press(a, "y")
	if len(a.cfg.Projects) != 0 {
		t.Fatalf("projects = %v", a.cfg.Projects)
	}
}

func TestProjectsMissingFolderShown(t *testing.T) {
	a, _ := settingsApp(t)
	cfg := a.cfg
	cfg.Projects = []string{filepath.Join(t.TempDir(), "gone")}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	press(a, "ctrl+o")
	if !strings.Contains(view(a), "folder missing") {
		t.Fatalf("view:\n%s", view(a))
	}
	press(a, "enter")
	if a.modal == nil || !strings.Contains(a.modal.title, "Cannot open") {
		t.Fatalf("modal = %+v", a.modal)
	}
}

func TestSwitchIgnoresStaleMessages(t *testing.T) {
	a, _ := settingsApp(t)
	other := gittest.New(t)
	other.Write("b.txt", "b\n")
	other.Commit("other")
	oldGen := a.commitsGen
	r, err := a.open(context.Background(), other.Dir)
	if err != nil {
		t.Fatal(err)
	}
	drain(a, a.switchRepo(r))
	if a.commitsGen <= oldGen {
		t.Fatal("generation must grow")
	}
	a.Update(commitsMsg{gen: oldGen, skip: 0, limit: pageSize, commits: nil})
	if len(a.commits) != 1 {
		t.Fatal("stale page must be ignored")
	}
}

func TestSettingsNoConfigPathKeepsSession(t *testing.T) {
	g := gittest.New(t)
	g.Write("a", "1\n")
	g.Commit("c")
	a := newHistApp(t, g)
	press(a, ",")
	selectSetting(t, a, "Mouse (click and wheel)")
	press(a, "enter")
	if !a.cfg.Mouse || !strings.Contains(a.status, "session only") {
		t.Fatalf("status = %q", a.status)
	}
}

func TestConfigSaveRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x", "c.json")
	c := config.Default()
	c.Projects = []string{"/a", "/b"}
	c.View.DateFormat = config.DateFormats[3]
	c.Colors = map[string]config.ColorValue{"tag": {Light: "#010203", Dark: "#040506"}}
	if err := config.Save(p, c); err != nil {
		t.Fatal(err)
	}
	got, err := config.Load(p, true)
	if err != nil || got.View.DateFormat != c.View.DateFormat || len(got.Projects) != 2 || got.Colors["tag"] != c.Colors["tag"] {
		t.Fatalf("got %+v err %v", got, err)
	}
	if _, err := os.Stat(p + ".tmp"); err == nil {
		t.Fatal("temporary file must be gone")
	}
	c.View.TabWidth = 99
	if err := config.Save(p, c); err == nil {
		t.Fatal("invalid configuration must not be saved")
	}
}

func sizeMsg(w, h int) tea.WindowSizeMsg { return tea.WindowSizeMsg{Width: w, Height: h} }
