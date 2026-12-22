package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/git/gittest"
)

func subjectsOf(g *gittest.Repo) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(g.Git("log", "--format=%s"), "\n", " ")), " ")
}

func TestRebaseOntoBranchKey(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("m1")
	g.Git("switch", "-q", "-c", "feature")
	g.Write("f.txt", "f\n")
	g.Commit("f1")
	g.Git("switch", "-q", "main")
	g.Write("m.txt", "m\n")
	g.Commit("m2")
	g.Git("switch", "-q", "feature")
	a := newHistApp(t, g)
	selectRef(t, a, "main")
	press(a, "B")
	if a.modal == nil || !strings.Contains(a.modal.text, "Rebase feature onto main") {
		t.Fatalf("confirm dialog expected: %+v", a.modal)
	}
	press(a, "y")
	if got := subjectsOf(g); got != "f1 m2 m1" {
		t.Fatalf("log = %q", got)
	}
}

func TestInteractiveRebaseEditor(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("base")
	for _, n := range []string{"one", "two", "three"} {
		g.Write(n+".txt", n+"\n")
		g.Commit(n)
	}
	a := newHistApp(t, g)
	a.focus = paneCommits
	a.commitsList.set(3, len(a.commits), 10) // "base"
	press(a, "I")
	if a.screen == nil || a.screen.kind != screenRebase || len(a.screen.todo) != 3 {
		t.Fatalf("rebase editor expected: %+v", a.screen)
	}
	out := view(a)
	if !strings.Contains(out, "pick") || !strings.Contains(out, "one") {
		t.Fatalf("editor view:\n%s", out)
	}
	// Move "one" to the end, then make it a fixup. Drop "two".
	press(a, "shift+down")
	press(a, "shift+down")
	press(a, "f")
	press(a, "up")
	press(a, "up")
	press(a, "d")
	if got := todoSummary(a.screen.todo); got != "1 pick, 1 fixup, 1 drop" {
		t.Fatalf("summary = %q (%+v)", got, a.screen.todo)
	}
	press(a, "enter")
	if a.modal == nil || a.modal.kind != modalConfirm {
		t.Fatal("confirmation expected")
	}
	press(a, "y")
	if a.screen != nil {
		t.Fatal("screen must close")
	}
	if got := subjectsOf(g); got != "three base" {
		t.Fatalf("log = %q", got)
	}
	for _, f := range []string{"one.txt", "three.txt"} {
		if _, err := os.Stat(filepath.Join(g.Dir, f)); err != nil {
			t.Fatalf("%s missing", f)
		}
	}
	if _, err := os.Stat(filepath.Join(g.Dir, "two.txt")); err == nil {
		t.Fatal("two.txt must be gone")
	}
}

func TestInteractiveRebaseRejectsLeadingSquash(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("base")
	g.Write("b.txt", "b\n")
	g.Commit("b")
	g.Write("c.txt", "c\n")
	g.Commit("c")
	a := newHistApp(t, g)
	a.focus = paneCommits
	a.commitsList.set(2, len(a.commits), 10)
	press(a, "I")
	press(a, "s")
	press(a, "enter")
	if a.modal != nil {
		t.Fatal("no dialog expected for an invalid list")
	}
	if !strings.Contains(a.status, "squash") {
		t.Fatalf("status = %q", a.status)
	}
	press(a, "esc")
	if a.screen != nil {
		t.Fatal("esc must close the editor")
	}
}

func TestConflictViewAndContinue(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\ntwo\nthree\n")
	g.Commit("base")
	g.Git("switch", "-q", "-c", "feature")
	g.Write("a.txt", "one\nFEATURE\nthree\n")
	g.Commit("feature change")
	g.Git("switch", "-q", "main")
	g.Write("a.txt", "one\nMAIN\nthree\n")
	g.Commit("main change")
	g.Git("switch", "-q", "feature")
	a := newHistApp(t, g)
	selectRef(t, a, "main")
	press(a, "B")
	press(a, "y")
	if a.modal == nil || !strings.Contains(a.modal.title, "Conflicts") {
		t.Fatalf("conflict dialog expected: %+v", a.modal)
	}
	if !strings.Contains(a.modal.text, "X to continue") {
		t.Fatalf("dialog must explain how to continue: %q", a.modal.text)
	}
	press(a, "x") // closes the dialog
	press(a, "w")
	if len(a.work.unstaged) != 1 || !a.work.unstaged[0].Conflict {
		t.Fatalf("unstaged = %+v", a.work.unstaged)
	}
	press(a, "enter")
	if a.screen == nil || a.screen.kind != screenConflict {
		t.Fatalf("conflict screen expected, status %q", a.status)
	}
	out := view(a)
	for _, want := range []string{"MAIN", "FEATURE", "conflict 1 of 1", "ours", "theirs"} {
		if !strings.Contains(out, want) {
			t.Errorf("conflict view misses %q\n%s", want, out)
		}
	}
	press(a, "enter") // no choice yet
	if a.screen == nil || !strings.Contains(a.status, "no choice") {
		t.Fatalf("must ask for a choice, status %q", a.status)
	}
	press(a, "b")
	press(a, "enter")
	if a.screen != nil {
		t.Fatal("screen must close after saving")
	}
	if got := strings.TrimSpace(g.Git("diff", "--name-only", "--diff-filter=U")); got != "" {
		t.Fatalf("still unmerged: %q", got)
	}
	press(a, "X")
	if a.repo.InProgress() != "" {
		t.Fatal("rebase must be finished")
	}
	data, _ := os.ReadFile(filepath.Join(g.Dir, "a.txt"))
	if got := strings.ReplaceAll(string(data), "\r\n", "\n"); got != "one\nMAIN\nFEATURE\nthree\n" {
		t.Fatalf("a.txt = %q", got)
	}
}

func TestResetDialog(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "1\n")
	g.Commit("c1")
	g.Write("a.txt", "2\n")
	g.Commit("c2")
	g.Write("a.txt", "3\n")
	g.Commit("c3")
	a := newHistApp(t, g)
	a.focus = paneCommits
	a.commitsList.set(2, len(a.commits), 10) // c1
	press(a, "e")
	if a.modal == nil || a.modal.kind != modalChoice {
		t.Fatalf("choice dialog expected: %+v", a.modal)
	}
	press(a, "x") // any other key cancels
	if a.modal != nil || subjectsOf(g) != "c3 c2 c1" {
		t.Fatal("cancel must change nothing")
	}
	press(a, "e")
	press(a, "s")
	if subjectsOf(g) != "c1" || !strings.Contains(g.Git("status", "--porcelain"), "M") {
		t.Fatalf("soft reset: log %q", subjectsOf(g))
	}
	g.Git("reset", "-q", "--hard", "ORIG_HEAD")
	drain(a, a.reload())
	a.focus = paneCommits
	a.commitsList.set(2, len(a.commits), 10)
	press(a, "e")
	press(a, "h")
	if a.modal == nil || a.modal.kind != modalConfirm || !strings.Contains(a.modal.text, "git reset --hard") {
		t.Fatalf("hard reset needs a confirmation with the command: %+v", a.modal)
	}
	if subjectsOf(g) != "c3 c2 c1" {
		t.Fatal("nothing may change before the confirmation")
	}
	press(a, "y")
	if subjectsOf(g) != "c1" || strings.TrimSpace(g.Git("status", "--porcelain")) != "" {
		t.Fatalf("hard reset: log %q", subjectsOf(g))
	}
}

func TestReflogRecovery(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "1\n")
	g.Commit("c1")
	g.Write("a.txt", "2\n")
	g.Commit("lost commit")
	lost := strings.TrimSpace(g.Git("rev-parse", "HEAD"))
	g.Git("reset", "-q", "--hard", "HEAD~1")
	a := newHistApp(t, g)
	press(a, "L")
	if a.screen == nil || a.screen.kind != screenReflog || len(a.screen.reflog) < 3 {
		t.Fatalf("reflog screen expected: %+v", a.screen)
	}
	out := view(a)
	if !strings.Contains(out, "HEAD@{0}") || !strings.Contains(out, "reset") {
		t.Fatalf("reflog view:\n%s", out)
	}
	// Select the entry of the lost commit.
	for i, e := range a.screen.reflog {
		if e.Hash == lost {
			a.screen.list.set(i, len(a.screen.reflog), 10)
			break
		}
	}
	press(a, "enter")
	if a.modal == nil || a.modal.kind != modalInput {
		t.Fatal("branch name dialog expected")
	}
	press(a, "enter") // default name "recovered"
	if current(g) != "recovered" || strings.TrimSpace(g.Git("rev-parse", "HEAD")) != lost {
		t.Fatalf("branch = %q", current(g))
	}
}

func TestSearchScreen(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "alpha\n")
	g.Commit("Add alpha")
	g.Write("b.txt", "beta\n")
	g.Commit("Add beta")
	a := newHistApp(t, g)
	press(a, "/")
	if a.modal == nil || a.modal.kind != modalInput {
		t.Fatal("search dialog expected")
	}
	typeText(a, "content:alpha")
	press(a, "enter")
	if a.screen == nil || a.screen.kind != screenSearch || len(a.screen.commits) != 1 || a.screen.commits[0].Subject != "Add alpha" {
		t.Fatalf("search result: %+v", a.screen)
	}
	drain(a, a.schedulePreview())
	if out := view(a); !strings.Contains(out, "Add alpha") || !strings.Contains(out, "+alpha") {
		t.Fatalf("search view:\n%s", out)
	}
	press(a, "enter") // show in history
	if a.screen != nil || a.mode != modeHistory || a.commits[a.commitsList.cursor].Subject != "Add alpha" {
		t.Fatalf("history must select the commit: screen %v", a.screen)
	}
}

func TestParseSearch(t *testing.T) {
	tests := []struct {
		in   string
		text string
	}{
		{"fix bug", "fix bug"}, {"author: zed", "zed"}, {"content:needle", "needle"}, {"msg:x", "x"},
	}
	for _, tt := range tests {
		if _, text := parseSearch(tt.in); text != tt.text {
			t.Errorf("%q: text = %q", tt.in, text)
		}
	}
	if k, _ := parseSearch("author:z"); k != git.SearchAuthor {
		t.Fail()
	}
	if k, _ := parseSearch("content:z"); k != git.SearchContent {
		t.Fail()
	}
}

func TestFileHistoryAndBlame(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\n")
	g.Commit("add a")
	g.Write("a.txt", "one\ntwo\n")
	g.Commit("extend a")
	g.Write("b.txt", "b\n")
	g.Commit("add b")
	a := newHistApp(t, g)
	a.focus = paneCommits
	a.commitsList.set(1, len(a.commits), 10) // "extend a"
	drain(a, a.loadSelected())
	a.focus = paneFiles
	press(a, "H")
	if a.screen == nil || a.screen.kind != screenFileLog || len(a.screen.commits) != 2 {
		t.Fatalf("file history: %+v", a.screen)
	}
	press(a, "esc")
	press(a, "ctrl+b")
	if a.screen == nil || a.screen.kind != screenBlame || len(a.screen.blame) != 2 {
		t.Fatalf("blame: %+v", a.screen)
	}
	out := view(a)
	if !strings.Contains(out, "one") || !strings.Contains(out, "Test User") {
		t.Fatalf("blame view:\n%s", out)
	}
	press(a, "q") // q closes the screen and does not quit
	if a.screen != nil {
		t.Fatal("q must close the screen")
	}
}

func TestSubmodulesScreenEmpty(t *testing.T) {
	g := baseRepo(t)
	a := newHistApp(t, g)
	press(a, "M")
	if a.screen == nil || a.screen.kind != screenSubmodules {
		t.Fatal("submodule screen expected")
	}
	if out := view(a); !strings.Contains(out, "Nothing found") {
		t.Fatalf("view:\n%s", out)
	}
	press(a, "esc")
}

func TestSideBySideToggle(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\ntwo\n")
	g.Commit("init")
	g.Write("a.txt", "one\nTWO\n")
	g.Commit("change")
	a := newHistApp(t, g)
	drain(a, a.loadDiff())
	if strings.Contains(view(a), " │ TWO") {
		t.Fatal("unified view expected first")
	}
	press(a, "|")
	if !a.sbs {
		t.Fatal("toggle must switch on")
	}
	out := view(a)
	if !strings.Contains(out, "two") || !strings.Contains(out, "│ ") {
		t.Fatalf("side-by-side expected:\n%s", out)
	}
	press(a, "|")
	if a.sbs {
		t.Fatal("toggle must switch off")
	}
}
