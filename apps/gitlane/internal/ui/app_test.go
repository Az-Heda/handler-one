package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/git"
)

type fakeRepo struct {
	git.Client // unused methods panic
	commits    []git.Commit
	refs       []git.Ref
	files      map[string][]git.FileChange
	diffs      map[string]string
	err        error
}

func (f *fakeRepo) Root() string { return "/repo" }
func (f *fakeRepo) Commits(_ context.Context, skip, limit int) ([]git.Commit, error) {
	if f.err != nil {
		return nil, f.err
	}
	end := min(skip+limit, len(f.commits))
	if skip > end {
		return nil, nil
	}
	return f.commits[skip:end], nil
}
func (f *fakeRepo) FilteredCommits(ctx context.Context, _ git.RefFilter, skip, limit int) ([]git.Commit, error) {
	return f.Commits(ctx, skip, limit)
}
func (f *fakeRepo) CommitDetail(_ context.Context, hash string) (git.Commit, error) {
	for _, c := range f.commits {
		if c.Hash == hash {
			c.Body = c.Subject + "\n\nbody text"
			return c, nil
		}
	}
	return git.Commit{}, errors.New("not found")
}
func (f *fakeRepo) Refs(context.Context) ([]git.Ref, error)   { return f.refs, nil }
func (f *fakeRepo) Remotes(context.Context) ([]string, error) { return nil, nil }
func (f *fakeRepo) InProgress() string                        { return "" }
func (f *fakeRepo) CommitFiles(_ context.Context, hash string) ([]git.FileChange, error) {
	return f.files[hash], nil
}
func (f *fakeRepo) Diff(_ context.Context, hash string, _ git.DiffOptions, paths ...string) (string, error) {
	return f.diffs[hash+"|"+strings.Join(paths, ",")], nil
}

func makeRepo(n int) *fakeRepo {
	f := &fakeRepo{files: map[string][]git.FileChange{}, diffs: map[string]string{}}
	for i := 0; i < n; i++ {
		h := fmt.Sprintf("%040d", i+1)
		f.commits = append(f.commits, git.Commit{
			Hash: h, Author: "Ann", Email: "a@x", Subject: fmt.Sprintf("commit %d", i+1),
			Date: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		})
		f.files[h] = []git.FileChange{{Status: "M", Path: "a.go"}, {Status: "A", Path: "b.go"}}
		f.diffs[h+"|a.go"] = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-old\n+new\n"
		f.diffs[h+"|b.go"] = "diff --git a/b.go b/b.go\n+++ b/b.go\n@@ -0,0 +1 @@\n+only b\n"
	}
	f.refs = []git.Ref{{Name: "main", Hash: f.commits[0].Hash, IsHead: true}, {Name: "old", Hash: f.commits[n-1].Hash}}
	f.commits[0].Refs = []string{"HEAD -> main"}
	return f
}

// drain runs a command and feeds all resulting messages to the model.
func drain(a *App, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if b, ok := msg.(tea.BatchMsg); ok {
		for _, c := range b {
			drain(a, c)
		}
		return
	}
	_, next := a.Update(msg)
	drain(a, next)
}

func press(a *App, s string) {
	var k tea.KeyPressMsg
	switch s {
	case "tab":
		k = tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		k = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "enter":
		k = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		k = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "space":
		k = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "ctrl+s":
		k = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	case "ctrl+t":
		k = tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl}
	case "ctrl+b":
		k = tea.KeyPressMsg{Code: 'b', Mod: tea.ModCtrl}
	case "ctrl+p":
		k = tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
	case "ctrl+f":
		k = tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl}
	case "ctrl+l":
		k = tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl}
	case "ctrl+y":
		k = tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl}
	case "up":
		k = tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		k = tea.KeyPressMsg{Code: tea.KeyDown}
	case "shift+up":
		k = tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModShift}
	case "shift+down":
		k = tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift}
	default:
		k = tea.KeyPressMsg{Code: rune(s[0]), Text: s}
	}
	_, cmd := a.Update(k)
	drain(a, cmd)
}

func newApp(t *testing.T, f *fakeRepo) *App {
	t.Helper()
	a := New(f)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	drain(a, a.reload())
	return a
}

func view(a *App) string { return ansi.Strip(a.View().Content) }

func TestLoadAndView(t *testing.T) {
	a := newApp(t, makeRepo(3))
	v := a.View()
	if !v.AltScreen {
		t.Error("alt screen expected")
	}
	out := view(a)
	for _, want := range []string{"/repo", "Commits (3)", "commit 1", "[main]", "body text", "a.go", "+new", "Branches & tags"} {
		if !strings.Contains(out, want) {
			t.Errorf("view misses %q\n%s", want, out)
		}
	}
	lines := strings.Split(out, "\n")
	if len(lines) != 36 {
		t.Errorf("view has %d lines, want 36", len(lines))
	}
	for i, ln := range lines {
		if w := ansi.StringWidth(ln); w > 120 {
			t.Errorf("line %d is %d cells wide", i, w)
		}
	}
}

func TestNavigateCommitsLoadsDetail(t *testing.T) {
	a := newApp(t, makeRepo(5))
	press(a, "j")
	press(a, "j")
	if a.commitsList.cursor != 2 {
		t.Fatalf("cursor = %d", a.commitsList.cursor)
	}
	if a.detailHash != a.commits[2].Hash || a.detail.Subject != "commit 3" {
		t.Errorf("detail not loaded for selected commit: %q", a.detail.Subject)
	}
}

func TestFileSelectionChangesDiff(t *testing.T) {
	a := newApp(t, makeRepo(2))
	press(a, "tab") // files
	if a.focus != paneFiles {
		t.Fatalf("focus = %v", a.focus)
	}
	press(a, "j")
	if out := view(a); !strings.Contains(out, "+only b") {
		t.Errorf("diff of b.go missing\n%s", out)
	}
}

func TestFocusCycleSkipsHiddenRefs(t *testing.T) {
	a := newApp(t, makeRepo(2))
	a.Update(tea.WindowSizeMsg{Width: 70, Height: 30})
	if a.lay().refsW != 0 {
		t.Fatal("refs should be hidden")
	}
	for i := 0; i < 6; i++ {
		press(a, "tab")
		if a.focus == paneRefs {
			t.Fatal("focus on hidden pane")
		}
	}
}

func TestJumpToRef(t *testing.T) {
	a := newApp(t, makeRepo(4))
	press(a, "tab") // refs is before commits in the cycle: commits -> files
	a.focus = paneRefs
	press(a, "j") // "old"
	press(a, "enter")
	if a.focus != paneCommits || a.commitsList.cursor != 3 {
		t.Fatalf("focus=%v cursor=%d", a.focus, a.commitsList.cursor)
	}
}

func TestPaging(t *testing.T) {
	a := newApp(t, makeRepo(pageSize+50))
	if len(a.commits) != pageSize || a.commitsDone {
		t.Fatalf("first page: %d done=%v", len(a.commits), a.commitsDone)
	}
	press(a, "G")
	if len(a.commits) != pageSize+50 || !a.commitsDone {
		t.Fatalf("after load more: %d done=%v", len(a.commits), a.commitsDone)
	}
}

func TestErrorState(t *testing.T) {
	f := makeRepo(1)
	f.err = errors.New("boom")
	a := newApp(t, f)
	if out := view(a); !strings.Contains(out, "boom") {
		t.Errorf("error not shown\n%s", out)
	}
}

func TestEmptyRepo(t *testing.T) {
	f := &fakeRepo{}
	a := New(f)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drain(a, a.reload())
	if out := view(a); !strings.Contains(out, "No commits yet") {
		t.Errorf("empty state missing\n%s", out)
	}
}

func TestTooSmall(t *testing.T) {
	a := newApp(t, makeRepo(1))
	a.Update(tea.WindowSizeMsg{Width: 30, Height: 8})
	if out := view(a); !strings.Contains(out, "too small") {
		t.Errorf("got %q", out)
	}
}

func TestHelpAndQuit(t *testing.T) {
	a := newApp(t, makeRepo(1))
	press(a, "?")
	if !strings.Contains(view(a), "next pane") {
		t.Error("help not shown")
	}
	press(a, "x")
	if a.showHelp {
		t.Error("help should close")
	}
	_, cmd := a.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("quit command expected")
	}
}

func TestSmallSizesDoNotPanic(t *testing.T) {
	a := newApp(t, makeRepo(30))
	for _, sz := range [][2]int{{60, 14}, {61, 15}, {89, 20}, {90, 14}, {200, 60}} {
		a.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		for _, k := range []string{"j", "tab", "tab", "G", "tab", "j"} {
			press(a, k)
		}
		lines := strings.Split(view(a), "\n")
		if len(lines) != sz[1] {
			t.Errorf("%v: %d lines", sz, len(lines))
		}
	}
}

func TestGraphColumn(t *testing.T) {
	f := &fakeRepo{files: map[string][]git.FileChange{}, diffs: map[string]string{}}
	mk := func(h string, parents ...string) git.Commit {
		return git.Commit{Hash: h + strings.Repeat("0", 40-len(h)), Parents: parents, Author: "Ann", Subject: "s " + h,
			Date: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	}
	full := func(h string) string { return h + strings.Repeat("0", 40-len(h)) }
	f.commits = []git.Commit{mk("a1", full("b1"), full("c1")), mk("b1", full("d1")), mk("c1", full("d1")), mk("d1")}
	f.refs = []git.Ref{}
	a := newApp(t, f)
	out := view(a)
	if !strings.Contains(out, "●─╮") || !strings.Contains(out, "●─╯") {
		t.Errorf("graph missing\n%s", out)
	}
	a.SetASCII(true)
	if out := view(a); !strings.Contains(out, "*-.") {
		t.Errorf("ascii graph missing\n%s", out)
	}
}
