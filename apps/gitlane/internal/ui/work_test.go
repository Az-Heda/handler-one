package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/git/gittest"
)

func newWorkApp(t *testing.T, g *gittest.Repo) *App {
	t.Helper()
	repo, err := git.Open(context.Background(), g.Dir)
	if err != nil {
		t.Fatal(err)
	}
	a := New(repo)
	a.SetPollInterval(0)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	drain(a, a.reload())
	press(a, "w")
	return a
}

func typeText(a *App, s string) {
	for _, r := range s {
		if r == ' ' {
			press(a, "space")
		} else {
			press(a, string(r))
		}
	}
}

func baseRepo(t *testing.T) *gittest.Repo {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Write("f.txt", numberedLines(40, nil))
	g.Commit("init")
	return g
}

func numberedLines(n int, changed map[int]string) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		if s, ok := changed[i]; ok {
			b.WriteString(s + "\n")
		} else {
			b.WriteString("line " + string(rune('a'+i%26)) + "\n")
		}
	}
	return b.String()
}

func TestChangesStageAndCommit(t *testing.T) {
	g := baseRepo(t)
	g.Write("a.txt", "a2\n")
	g.Write("new.txt", "n\n")
	a := newWorkApp(t, g)

	out := view(a)
	for _, want := range []string{"Unstaged (2)", "Staged (0)", "a.txt", "new.txt", "+a2", "main"} {
		if !strings.Contains(out, want) {
			t.Fatalf("view misses %q\n%s", want, out)
		}
	}
	press(a, "space") // stage a.txt
	if len(a.work.staged) != 1 || a.work.staged[0].Path != "a.txt" || len(a.work.unstaged) != 1 {
		t.Fatalf("staged=%+v unstaged=%+v", a.work.staged, a.work.unstaged)
	}

	press(a, "c")
	if a.modal == nil || a.modal.kind != modalCommit {
		t.Fatal("commit dialog expected")
	}
	press(a, "ctrl+s") // empty message
	if a.modal == nil || !strings.Contains(view(a), "message is empty") {
		t.Fatal("empty message must be refused")
	}
	typeText(a, "Add change")
	press(a, "ctrl+s")
	if a.modal != nil {
		t.Fatalf("modal still open: %s", view(a))
	}
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%s")); got != "Add change" {
		t.Fatalf("last commit = %q", got)
	}
	if len(a.work.staged) != 0 {
		t.Errorf("staged list must be empty: %+v", a.work.staged)
	}
}

func TestChangesCommitNeedsStaged(t *testing.T) {
	g := baseRepo(t)
	g.Write("a.txt", "a2\n")
	a := newWorkApp(t, g)
	press(a, "c")
	if a.modal != nil || !strings.Contains(a.status, "Nothing is staged") {
		t.Fatalf("modal=%v status=%q", a.modal, a.status)
	}
}

func TestChangesAmend(t *testing.T) {
	g := baseRepo(t)
	g.Write("a.txt", "a2\n")
	a := newWorkApp(t, g)
	press(a, "C")
	if a.modal == nil || !a.modal.amend {
		t.Fatal("amend dialog expected")
	}
	if got := a.modal.area.Value(); got != "init" {
		t.Fatalf("amend must load the last message, got %q", got)
	}
	typeText(a, " v2")
	press(a, "ctrl+s")
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%s")); got != "init v2" {
		t.Fatalf("last commit = %q", got)
	}
	if n := strings.TrimSpace(g.Git("rev-list", "--count", "HEAD")); n != "1" {
		t.Fatalf("amend must not add a commit, count = %s", n)
	}
}

func TestChangesHunkStaging(t *testing.T) {
	g := baseRepo(t)
	g.Write("f.txt", numberedLines(40, map[int]string{2: "FIRST", 38: "SECOND"}))
	a := newWorkApp(t, g)
	if len(a.work.patch.Hunks) != 2 {
		t.Fatalf("hunks = %d", len(a.work.patch.Hunks))
	}
	press(a, "n") // second hunk
	press(a, "S")
	cached := g.Git("diff", "--cached")
	if !strings.Contains(cached, "SECOND") || strings.Contains(cached, "FIRST") {
		t.Fatalf("cached:\n%s", cached)
	}
	if len(a.work.unstaged) != 1 || len(a.work.staged) != 1 {
		t.Fatalf("both lists must contain f.txt: %+v / %+v", a.work.unstaged, a.work.staged)
	}
}

func TestChangesDiscard(t *testing.T) {
	g := baseRepo(t)
	g.Write("a.txt", "changed\n")
	a := newWorkApp(t, g)
	press(a, "d")
	if a.modal == nil || a.modal.kind != modalConfirm {
		t.Fatal("confirm dialog expected")
	}
	press(a, "n")
	if len(a.work.unstaged) != 1 {
		t.Fatal("answer no must keep the change")
	}
	press(a, "d")
	press(a, "y")
	if len(a.work.unstaged) != 0 {
		t.Fatalf("change must be discarded: %+v", a.work.unstaged)
	}
	if out := strings.TrimSpace(g.Git("status", "--porcelain")); out != "" {
		t.Fatalf("status: %s", out)
	}
}

func TestChangesStash(t *testing.T) {
	g := baseRepo(t)
	g.Write("a.txt", "changed\n")
	a := newWorkApp(t, g)
	press(a, "z")
	if a.modal == nil || a.modal.kind != modalInput {
		t.Fatal("input dialog expected")
	}
	typeText(a, "wip")
	press(a, "enter")
	if len(a.work.stashes) != 1 || len(a.work.unstaged) != 0 {
		t.Fatalf("stashes=%d unstaged=%d", len(a.work.stashes), len(a.work.unstaged))
	}
	if out := view(a); !strings.Contains(out, "wip") || !strings.Contains(out, "+changed") {
		t.Fatalf("stash and its diff must be visible\n%s", out)
	}
	press(a, "tab")
	press(a, "tab") // stash pane
	press(a, "p")
	if len(a.work.stashes) != 0 || len(a.work.unstaged) != 1 {
		t.Fatalf("after pop: stashes=%d unstaged=%d", len(a.work.stashes), len(a.work.unstaged))
	}
}

func TestChangesErrorShownInDialog(t *testing.T) {
	g := baseRepo(t)
	g.Write("a.txt", "a2\n")
	a := newWorkApp(t, g)
	press(a, "tab")
	press(a, "tab")
	press(a, "p") // pop with no stash selected
	if !strings.Contains(a.status, "Select a stash") {
		t.Fatalf("status = %q", a.status)
	}
}

func TestChangesBackToHistory(t *testing.T) {
	g := baseRepo(t)
	a := newWorkApp(t, g)
	if !strings.Contains(view(a), "Nothing to commit") {
		t.Fatalf("empty state missing\n%s", view(a))
	}
	press(a, "esc")
	if a.mode != modeHistory || !strings.Contains(view(a), "Commits") {
		t.Fatal("history view expected")
	}
}

func TestModalQDoesNotQuit(t *testing.T) {
	g := baseRepo(t)
	g.Write("a.txt", "x\n")
	a := newWorkApp(t, g)
	press(a, "z")
	_, cmd := a.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd != nil {
		if _, ok := cmd().(tea.QuitMsg); ok {
			t.Fatal("q in an input dialog must type, not quit")
		}
	}
	if a.modal.input.Value() != "q" {
		t.Fatalf("value = %q", a.modal.input.Value())
	}
}

func TestChangesRefreshSeesDiskChanges(t *testing.T) {
	g := baseRepo(t)
	a := newWorkApp(t, g)
	if len(a.work.unstaged) != 0 {
		t.Fatal("clean tree expected")
	}
	g.Write("late.txt", "x\n")
	drain(a, a.refreshWork())
	if len(a.work.unstaged) != 1 || a.work.unstaged[0].Path != "late.txt" {
		t.Fatalf("unstaged = %+v", a.work.unstaged)
	}
	g.Write("late.txt", "x\ny\n")
	drain(a, a.refreshWork())
	if !strings.Contains(a.work.rawPatch, "+y") {
		t.Fatalf("diff must follow disk changes:\n%s", a.work.rawPatch)
	}
}

func TestPollTickIsScheduled(t *testing.T) {
	g := baseRepo(t)
	a := newWorkApp(t, g)
	a.work.pollEach = 1
	if cmd := a.onWorkTick(); cmd == nil {
		t.Fatal("tick must schedule a refresh")
	}
	a.mode = modeHistory
	if cmd := a.onWorkTick(); cmd != nil || a.work.ticking {
		t.Fatal("polling must stop outside the changes view")
	}
}
