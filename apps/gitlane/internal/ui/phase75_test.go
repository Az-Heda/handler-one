package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git/gittest"
)

func order(rows []projectRow) string {
	var out []string
	for _, r := range rows {
		out = append(out, r.path)
	}
	return strings.Join(out, " ")
}

func TestSortProjects(t *testing.T) {
	tests := []struct {
		name string
		mode string
		in   []projectRow
		want string
	}{
		{"added keeps the order", "added", []projectRow{{path: "a"}, {path: "b"}, {path: "c"}}, "a b c"},
		{"groups by name, no group last", "added", []projectRow{{path: "a"}, {path: "b", group: "work"}, {path: "c", group: "home"}, {path: "d", group: "work"}}, "c b d a"},
		{"group names ignore case", "added", []projectRow{{path: "a", group: "beta"}, {path: "b", group: "Alpha"}, {path: "c", group: "alpha"}}, "b c a"},
		{"recent: last use first", "recent", []projectRow{{path: "a", used: 10}, {path: "b", used: 30}, {path: "c", used: 20}}, "b c a"},
		{"recent: never used last, ties keep order", "recent", []projectRow{{path: "a"}, {path: "b", used: 5}, {path: "c"}, {path: "d", used: 5}}, "b d a c"},
		{"recent inside groups", "recent", []projectRow{{path: "a", group: "x", used: 1}, {path: "b", group: "x", used: 9}, {path: "c", used: 99}, {path: "d", group: "a", used: 2}}, "d b a c"},
		{"name ignores case", "name", []projectRow{{path: "1", name: "beta"}, {path: "2", name: "Alpha"}, {path: "3", name: "gamma"}}, "2 1 3"},
		{"same name: by path", "name", []projectRow{{path: "b", name: "x"}, {path: "a", name: "x"}}, "a b"},
		{"name inside groups", "name", []projectRow{{path: "1", name: "a"}, {path: "2", name: "z", group: "g"}, {path: "3", name: "b", group: "g"}}, "3 2 1"},
		{"empty", "recent", nil, ""},
	}
	for _, tc := range tests {
		rows := append([]projectRow(nil), tc.in...)
		sortProjects(rows, tc.mode)
		if got := order(rows); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func projectDirs(t *testing.T, n int) []string {
	var dirs []string
	for i := 0; i < n; i++ {
		dirs = append(dirs, filepath.Join(t.TempDir(), string(rune('a'+i))))
		if err := os.MkdirAll(dirs[i], 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dirs
}

func TestProjectGroups(t *testing.T) {
	a, path := settingsApp(t)
	dirs := projectDirs(t, 3)
	cfg := a.cfg
	cfg.Projects = dirs
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	press(a, "ctrl+o")
	press(a, "down") // second project
	press(a, "g")
	if a.modal == nil || a.modal.kind != modalInput || !strings.Contains(a.modal.title, "group") {
		t.Fatalf("group dialog expected: %+v", a.modal)
	}
	typeText(a, "work")
	press(a, "enter")
	if a.cfg.ProjectGroups[dirs[1]] != "work" {
		t.Fatalf("groups = %v", a.cfg.ProjectGroups)
	}
	saved, err := config.Load(path, true)
	if err != nil || saved.ProjectGroups[dirs[1]] != "work" {
		t.Fatalf("saved: %v, %v", saved.ProjectGroups, err)
	}
	rows := a.screen.projects
	if rows[0].path != dirs[1] || rows[0].prefix != "[work] " || rows[1].path != dirs[0] || rows[2].path != dirs[2] {
		t.Fatalf("the group must come first: %s", order(rows))
	}
	if a.screen.list.cursor != 0 {
		t.Fatalf("the cursor must follow the project, got %d", a.screen.list.cursor)
	}
	if out := view(a); !strings.Contains(out, "[work] b  "+dirs[1]) {
		t.Fatalf("the group shows before the path\n%s", out)
	}
	// A second project in another group sorts by group name.
	press(a, "down")
	press(a, "g")
	typeText(a, "Home")
	press(a, "enter")
	if got := a.screen.projects[0].group + "," + a.screen.projects[1].group + "," + a.screen.projects[2].group; got != "Home,work," {
		t.Fatalf("order of groups: %s", got)
	}
	// An empty name clears the group.
	press(a, "g")
	for range "Home" {
		press(a, "backspace")
	}
	a.modal.input.SetValue("")
	press(a, "enter")
	if _, ok := a.cfg.ProjectGroups[a.screen.projects[len(a.screen.projects)-1].path]; ok {
		t.Fatal("the group must be cleared")
	}
	// Remove a grouped project: its group entry goes too.
	press(a, "up")
	for a.screen.projects[a.screen.list.cursor].path != dirs[1] {
		press(a, "down")
	}
	press(a, "x")
	press(a, "y")
	if _, ok := a.cfg.ProjectGroups[dirs[1]]; ok || len(a.cfg.Projects) != 2 {
		t.Fatalf("remove must clean the group: %v %v", a.cfg.ProjectGroups, a.cfg.Projects)
	}
}

func TestProjectGroupMapIsNotSharedWithOldConfig(t *testing.T) {
	a, _ := settingsApp(t)
	dirs := projectDirs(t, 1)
	cfg := a.cfg
	cfg.Projects = dirs
	cfg.ProjectGroups = map[string]string{dirs[0]: "old"}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	old := a.cfg
	a.setGroup(dirs[0], "new")
	if old.ProjectGroups[dirs[0]] != "old" || a.cfg.ProjectGroups[dirs[0]] != "new" {
		t.Fatalf("old %v new %v", old.ProjectGroups, a.cfg.ProjectGroups)
	}
}

func TestProjectRecentList(t *testing.T) {
	a, path := settingsApp(t)
	other := gittest.New(t)
	other.Write("b.txt", "b\n")
	other.Commit("other commit")
	dirs := projectDirs(t, 2)
	now := time.Date(2026, 3, 4, 10, 30, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	cfg := a.cfg
	cfg.Projects = []string{dirs[0], other.Dir, dirs[1]}
	cfg.ProjectSort = "added"
	cfg.ProjectUsed = map[string]int64{dirs[0]: now.Add(-48 * time.Hour).Unix()}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if got := order(rowsFrom(a)); got != strings.Join([]string{dirs[0], other.Dir, dirs[1]}, " ") {
		t.Fatalf("added order: %s", got)
	}
	// Use a project: the time is stored with the clock.
	press(a, "ctrl+o")
	press(a, "down")
	press(a, "enter")
	if !samePath(a.repo.Root(), other.Dir) {
		t.Fatalf("repo = %s", a.repo.Root())
	}
	if got := a.cfg.ProjectUsed[other.Dir]; got != now.Unix() {
		t.Fatalf("used = %d, want %d", got, now.Unix())
	}
	saved, err := config.Load(path, true)
	if err != nil || saved.ProjectUsed[other.Dir] != now.Unix() {
		t.Fatalf("saved: %v, %v", saved.ProjectUsed, err)
	}
	if a.clock == nil {
		t.Fatal("the clock must survive the switch")
	}
	// Order by last use.
	press(a, "ctrl+o")
	if got := order(a.screen.projects); got != strings.Join([]string{dirs[0], other.Dir, dirs[1]}, " ") {
		t.Fatalf("added order: %s", got)
	}
	press(a, "esc")
	press(a, ",")
	selectSetting(t, a, "Project order (name, added, recent)")
	press(a, "enter")
	if a.cfg.ProjectSort != "recent" {
		t.Fatalf("sort = %q", a.cfg.ProjectSort)
	}
	press(a, "esc")
	press(a, "ctrl+o")
	if got := order(a.screen.projects); got != strings.Join([]string{other.Dir, dirs[0], dirs[1]}, " ") {
		t.Fatalf("recent order: %s", got)
	}
	out := view(a)
	if !strings.Contains(out, "used "+now.Format(a.cfg.View.DateFormat)) || !strings.Contains(out, "(current)") {
		t.Fatalf("the rows show the last use\n%s", out)
	}
	if strings.Contains(out, dirs[1]+"  used") {
		t.Fatalf("a project never used shows no date\n%s", out)
	}
}

func TestProjectNames(t *testing.T) {
	a, path := settingsApp(t)
	dirs := projectDirs(t, 2) // folders "a" and "b"
	cfg := a.cfg
	cfg.Projects = dirs
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	press(a, "ctrl+o")
	press(a, "n") // rename "a"
	if a.modal == nil || a.modal.input.Value() != "a" {
		t.Fatalf("name dialog with the folder name expected: %+v", a.modal)
	}
	a.modal.input.SetValue("zoo")
	press(a, "enter")
	saved, err := config.Load(path, true)
	if err != nil || saved.ProjectNames[dirs[0]] != "zoo" {
		t.Fatalf("saved: %v, %v", saved.ProjectNames, err)
	}
	if got := order(a.screen.projects); got != dirs[1]+" "+dirs[0] || a.screen.list.cursor != 1 {
		t.Fatalf("order %s, cursor %d", got, a.screen.list.cursor)
	}
	if out := view(a); !strings.Contains(out, "zoo  "+dirs[0]) || !strings.Contains(out, "b    "+dirs[1]) {
		t.Fatalf("names show in front of the aligned paths\n%s", out)
	}
	old := a.cfg
	a.setName(dirs[0], "")
	if _, ok := a.cfg.ProjectNames[dirs[0]]; ok || old.ProjectNames[dirs[0]] != "zoo" {
		t.Fatalf("old %v new %v", old.ProjectNames, a.cfg.ProjectNames)
	}
	a.setName(dirs[0], "zoo")
	press(a, "down")
	press(a, "x")
	press(a, "y")
	if len(a.cfg.ProjectNames) != 0 || len(a.cfg.Projects) != 1 {
		t.Fatalf("remove must clean the name: %v %v", a.cfg.ProjectNames, a.cfg.Projects)
	}
}

func TestPickerWithoutRepository(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("first")
	a := NewPicker()
	a.SetConfigPath(filepath.Join(t.TempDir(), "config.json"))
	cfg := config.Default()
	cfg.Projects = []string{g.Dir, t.TempDir()}
	cfg.ProjectSort = "added"
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	drain(a, a.Init())
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	for _, k := range []string{"esc", "w", "?", "ctrl+p", "ctrl+o", "tab", "r", "down", "pgdown", "up"} {
		press(a, k)
		if a.screen == nil || a.screen.kind != screenProjects || a.modal != nil || a.showHelp {
			t.Fatalf("%q must not leave the projects view", k)
		}
	}
	if out := view(a); !strings.Contains(out, "no repository open") || !strings.Contains(out, "q: quit") || strings.Contains(out, "(current)") {
		t.Fatalf("picker view\n%s", out)
	}
	// The settings open over the projects view. esc and q go back to it.
	for _, back := range []string{"esc", "q"} {
		press(a, ",")
		if a.screen.kind != screenSettings {
			t.Fatalf("settings expected, got %v", a.screen.kind)
		}
		press(a, back)
		if a.screen == nil || a.screen.kind != screenProjects {
			t.Fatalf("%q must return to the projects view", back)
		}
	}
	// A new order applies on return, and the cursor stays on its project.
	selected := a.screen.projects[a.screen.list.cursor].path
	press(a, ",")
	selectSetting(t, a, "Project order (name, added, recent)")
	press(a, "enter")
	press(a, "esc")
	if a.cfg.ProjectSort != "recent" || a.screen.projects[a.screen.list.cursor].path != selected {
		t.Fatalf("sort %q, cursor %d", a.cfg.ProjectSort, a.screen.list.cursor)
	}
	_, cmd := a.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("q must quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q must quit")
	}
	press(a, "enter")
	if a.noRepo || a.screen != nil || !samePath(a.repo.Root(), g.Dir) || len(a.commits) != 1 {
		t.Fatalf("the project must open: noRepo=%v root=%q commits=%d", a.noRepo, a.repo.Root(), len(a.commits))
	}
}

func rowsFrom(a *App) []projectRow {
	press(a, "ctrl+o")
	rows := append([]projectRow(nil), a.screen.projects...)
	press(a, "esc")
	return rows
}

func TestMarkUsedIgnoresOtherFolders(t *testing.T) {
	a, _ := settingsApp(t)
	a.MarkUsed() // the repository is not a project
	if len(a.cfg.ProjectUsed) != 0 {
		t.Fatalf("used = %v", a.cfg.ProjectUsed)
	}
	cfg := a.cfg
	cfg.Projects = []string{a.repo.Root()}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	a.clock = func() time.Time { return time.Unix(1700000000, 0) }
	a.MarkUsed()
	if a.cfg.ProjectUsed[a.repo.Root()] != 1700000000 {
		t.Fatalf("used = %v", a.cfg.ProjectUsed)
	}
}

func TestProjectGroupKeyInHelpNotInPalette(t *testing.T) {
	keys := config.DefaultKeys()
	if !strings.Contains(strings.Join(helpTexts(keys), "|"), keys.SetGroup.Help) {
		t.Error("the group key is not in the help view")
	}
	for _, b := range keys.PaletteItems() {
		if b.Help == keys.SetGroup.Help {
			t.Error("a screen key must not be in the palette")
		}
	}
	if err := keys.CheckDuplicates(); err != nil {
		t.Fatal(err)
	}
}

func helpTexts(k config.KeyMap) []string {
	var out []string
	for _, b := range k.FullHelp() {
		out = append(out, b.Help)
	}
	return out
}
