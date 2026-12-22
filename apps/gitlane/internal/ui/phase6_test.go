package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git/gittest"
)

func TestKeyMsgRoundTrip(t *testing.T) {
	km := config.DefaultKeys()
	for _, b := range km.FullHelp() {
		for _, k := range b.Keys {
			msg, ok := keyMsg(k)
			if !ok {
				t.Errorf("keyMsg(%q) failed", k)
				continue
			}
			if got := msg.String(); got != k {
				t.Errorf("keyMsg(%q).String() = %q", k, got)
			}
		}
	}
	if _, ok := keyMsg("nonsense"); ok {
		t.Error("nonsense must fail")
	}
}

func TestPaletteRunsCommand(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	press(a, "ctrl+p")
	if a.modal == nil || a.modal.kind != modalPalette {
		t.Fatal("palette expected")
	}
	if n := len(a.modal.shown); n < 25 {
		t.Fatalf("palette lists %d commands", n)
	}
	out := view(a)
	if !strings.Contains(out, "Command palette") || !strings.Contains(out, "fetch") {
		t.Fatalf("palette view:\n%s", out)
	}
	typeText(a, "recover lost")
	if len(a.modal.shown) != 1 || a.modal.shown[0].Key != "L" {
		t.Fatalf("filter result: %+v", a.modal.shown)
	}
	press(a, "enter")
	if a.modal != nil || a.screen == nil || a.screen.kind != screenReflog {
		t.Fatalf("the palette must run the command: screen %+v", a.screen)
	}
}

func TestPaletteFilterAndCancel(t *testing.T) {
	a := newApp(t, makeRepo(2))
	press(a, "ctrl+p")
	typeText(a, "zzzz")
	if len(a.modal.shown) != 0 || !strings.Contains(view(a), "No command matches") {
		t.Fatal("empty result expected")
	}
	press(a, "enter") // nothing to run
	if a.modal != nil {
		t.Fatal("enter must close the palette")
	}
	press(a, "ctrl+p")
	press(a, "esc")
	if a.modal != nil {
		t.Fatal("esc must close the palette")
	}
}

func TestPaletteHidesScreenKeys(t *testing.T) {
	for _, b := range config.DefaultKeys().PaletteItems() {
		if b.Screen {
			t.Errorf("%s is a screen key", b.Help)
		}
		if b.Help == "command palette" || b.Help == "up" {
			t.Errorf("%q must not be in the palette", b.Help)
		}
	}
}

func TestApplyConfig(t *testing.T) {
	a := New(makeRepo(3))
	cfg, err := config.Parse([]byte(`{
		"keys": {"refresh": ["R"], "rename": ["ctrl+r"]},
		"colors": {"branch": "#112233", "added": {"light": "#010203", "dark": "#040506"}},
		"layout": {"top_height_percent": 40, "refs_width": 20, "ascii_graph": true, "side_by_side": true, "poll_ms": 500},
		"mouse": true
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	drain(a, a.reload())
	if !a.keys.Refresh.Matches("R") || a.keys.Refresh.Matches("r") {
		t.Fatal("key not changed")
	}
	if !a.graph.ascii || !a.sbs || a.work.pollEach.Milliseconds() != 500 {
		t.Fatalf("options: ascii %v sbs %v poll %v", a.graph.ascii, a.sbs, a.work.pollEach)
	}
	if l := a.lay(); l.refsW != 20 || l.topH != (40-2)*40/100 {
		t.Fatalf("layout = %+v", l)
	}
	if a.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("mouse mode must be on")
	}
	// Theme: dark by default. The branch style carries the configured color.
	if got := a.theme.Branch.GetForeground(); got == nil {
		t.Fatal("branch color missing")
	}
	a.Update(tea.BackgroundColorMsg{})
	if a.theme.Added.GetForeground() == nil {
		t.Fatal("theme must keep the colors after a background change")
	}
}

func TestApplyConfigErrors(t *testing.T) {
	a := New(makeRepo(1))
	cfg, _ := config.Parse([]byte(`{"colors": {"nonexistent": "#112233"}}`))
	if err := a.ApplyConfig(cfg); err == nil || !strings.Contains(err.Error(), "unknown name") {
		t.Fatalf("err = %v", err)
	}
	cfg, _ = config.Parse([]byte(`{"keys": {"quit": ["j"]}}`))
	if err := a.ApplyConfig(cfg); err == nil {
		t.Fatal("duplicate key must fail")
	}
}

func TestLayoutNeverTooNarrow(t *testing.T) {
	a := New(makeRepo(1))
	cfg, _ := config.Parse([]byte(`{"layout": {"refs_width": 60}}`))
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	for w := 60; w < 200; w += 7 {
		a.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		l := a.lay()
		if l.commitsW < minCommitsW {
			t.Fatalf("width %d: commits pane has %d cells", w, l.commitsW)
		}
		if l.refsW+l.commitsW+l.rightW != w {
			t.Fatalf("width %d: panes add up to %d", w, l.refsW+l.commitsW+l.rightW)
		}
	}
}

func mouseApp(t *testing.T, n int) *App {
	a := newApp(t, makeRepo(n))
	cfg := config.Default()
	cfg.Mouse = true
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return a
}

func click(a *App, x, y int) {
	_, cmd := a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	drain(a, cmd)
}

func wheel(a *App, x, y int, b tea.MouseButton) {
	_, cmd := a.Update(tea.MouseWheelMsg{X: x, Y: y, Button: b})
	drain(a, cmd)
}

func TestMouseClickSelectsCommit(t *testing.T) {
	a := mouseApp(t, 30)
	l := a.lay()
	x := l.refsW + 5
	click(a, x, 1+1+4) // fifth row of the commit list
	if a.focus != paneCommits || a.commitsList.cursor != 4 {
		t.Fatalf("focus %v cursor %d", a.focus, a.commitsList.cursor)
	}
	if a.detailHash != a.commits[4].Hash {
		t.Fatal("the detail pane must show the clicked commit")
	}
	click(a, l.refsW+l.commitsW+3, 1+l.detailH+2) // second file
	if a.focus != paneFiles || a.filesList.cursor != 1 {
		t.Fatalf("files: focus %v cursor %d", a.focus, a.filesList.cursor)
	}
	click(a, 3, 1+2)
	if a.focus != paneRefs || a.refsList.cursor != 1 {
		t.Fatalf("refs: focus %v cursor %d", a.focus, a.refsList.cursor)
	}
	click(a, 10, 1+l.topH+2)
	if a.focus != paneDiff {
		t.Fatal("the diff pane must get the focus")
	}
}

func TestMouseWheel(t *testing.T) {
	a := mouseApp(t, 30)
	l := a.lay()
	wheel(a, l.refsW+5, 5, tea.MouseWheelDown)
	if a.commitsList.cursor != wheelStep {
		t.Fatalf("cursor = %d", a.commitsList.cursor)
	}
	wheel(a, l.refsW+5, 5, tea.MouseWheelUp)
	if a.commitsList.cursor != 0 {
		t.Fatalf("cursor = %d", a.commitsList.cursor)
	}
}

func TestMouseOffByDefault(t *testing.T) {
	a := newApp(t, makeRepo(30))
	l := a.lay()
	click(a, l.refsW+5, 6)
	if a.commitsList.cursor != 0 {
		t.Fatal("mouse must be off without the setting")
	}
	if a.View().MouseMode != tea.MouseModeNone {
		t.Fatal("mouse mode must be off")
	}
}

func TestMouseInChangesView(t *testing.T) {
	g := baseRepo(t)
	g.Write("a.txt", "changed\n")
	g.Write("f.txt", "changed too\n")
	a := newWorkApp(t, g)
	cfg := config.Default()
	cfg.Mouse = true
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	a.SetPollInterval(0)
	if len(a.work.unstaged) != 2 {
		t.Fatalf("unstaged = %d", len(a.work.unstaged))
	}
	click(a, 3, 1+1+1) // second row of the unstaged list
	if a.work.focus != wUnstaged || a.work.unList.cursor != 1 {
		t.Fatalf("focus %v cursor %d", a.work.focus, a.work.unList.cursor)
	}
	click(a, 80, 5)
	if a.work.focus != wDiff {
		t.Fatal("diff must get the focus")
	}
}

func TestMouseInScreen(t *testing.T) {
	g := gittest.New(t)
	for _, s := range []string{"c1", "c2", "c3", "c4"} {
		g.Write(s+".txt", s+"\n")
		g.Commit(s)
	}
	a := newHistApp(t, g)
	cfg := config.Default()
	cfg.Mouse = true
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	drain(a, a.openReflog())
	click(a, 10, 1+1+2)
	if a.screen.list.cursor != 2 {
		t.Fatalf("cursor = %d", a.screen.list.cursor)
	}
	wheel(a, 10, 3, tea.MouseWheelUp)
	if a.screen.list.cursor != 0 {
		t.Fatalf("cursor = %d", a.screen.list.cursor)
	}
}

func TestViewsFitTerminal(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\ntwo\n")
	g.Commit("c1")
	g.Write("a.txt", "one\nTWO\n")
	g.Commit("c2")
	a := newHistApp(t, g)
	for _, size := range [][2]int{{60, 14}, {80, 24}, {120, 36}, {200, 50}} {
		a.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		views := map[string]func(){
			"history": func() {},
			"palette": func() { press(a, "ctrl+p") },
			"reflog":  func() { press(a, "esc"); press(a, "L") },
			"help":    func() { press(a, "esc"); press(a, "?") },
		}
		for _, name := range []string{"history", "palette", "reflog", "help"} {
			views[name]()
			out := view(a)
			lines := strings.Split(out, "\n")
			if len(lines) != size[1] {
				t.Errorf("%s %v: %d lines", name, size, len(lines))
			}
			for _, ln := range lines {
				if w := ansi.StringWidth(ln); w > size[0] {
					t.Errorf("%s %v: line of %d cells: %q", name, size, w, ln)
					break
				}
			}
		}
		press(a, "esc")
		press(a, "esc")
	}
}
