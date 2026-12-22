package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/git/gittest"
)

func newHistApp(t *testing.T, g *gittest.Repo) *App {
	t.Helper()
	repo, err := git.Open(context.Background(), g.Dir)
	if err != nil {
		t.Fatal(err)
	}
	a := New(repo)
	a.SetPollInterval(0)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	drain(a, a.reload())
	return a
}

func selectRef(t *testing.T, a *App, name string) {
	t.Helper()
	a.focus = paneRefs
	for i, r := range a.refs {
		if r.Name == name {
			a.refsList.set(i, len(a.refs), 10)
			return
		}
	}
	t.Fatalf("ref %q not found", name)
}

func current(g *gittest.Repo) string { return strings.TrimSpace(g.Git("branch", "--show-current")) }

func twoBranchRepo(t *testing.T) *gittest.Repo {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("init")
	g.Git("switch", "-q", "-c", "feature")
	g.Write("b.txt", "b\n")
	g.Commit("on feature")
	g.Git("switch", "-q", "main")
	return g
}

func TestCheckoutBranch(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	selectRef(t, a, "feature")
	press(a, "o")
	if current(g) != "feature" {
		t.Fatalf("current = %q", current(g))
	}
	if h, ok := a.headRef(); !ok || h.Name != "feature" {
		t.Fatalf("UI must reload the head: %+v", h)
	}
}

func TestCheckoutCommitDetaches(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	a.focus = paneCommits
	a.commitsList.set(len(a.commits)-1, len(a.commits), 10)
	press(a, "o")
	if current(g) != "" {
		t.Fatalf("HEAD must be detached, branch = %q", current(g))
	}
}

func TestNewBranchFromCommit(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	a.focus = paneCommits
	press(a, "b")
	if a.modal == nil || a.modal.kind != modalInput {
		t.Fatal("input dialog expected")
	}
	typeText(a, "topic")
	press(a, "enter")
	if current(g) != "topic" {
		t.Fatalf("current = %q", current(g))
	}
}

func TestRenameBranch(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	selectRef(t, a, "feature")
	press(a, "R")
	if a.modal == nil || a.modal.input.Value() != "feature" {
		t.Fatal("dialog must start with the old name")
	}
	typeText(a, "2")
	press(a, "enter")
	if !strings.Contains(g.Git("branch", "--list", "feature2"), "feature2") {
		t.Fatal("branch not renamed")
	}
}

func TestDeleteUnmergedBranchNeedsSecondConfirmation(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	selectRef(t, a, "feature")
	press(a, "D")
	press(a, "y")
	if a.modal == nil || !strings.Contains(a.modal.title, "not merged") {
		t.Fatalf("force dialog expected, modal = %+v", a.modal)
	}
	if !strings.Contains(g.Git("branch", "--list", "feature"), "feature") {
		t.Fatal("branch must still exist")
	}
	press(a, "y")
	if strings.Contains(g.Git("branch", "--list", "feature"), "feature") {
		t.Fatal("branch must be deleted after the second confirmation")
	}
}

func TestDeleteCurrentBranchRefused(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	selectRef(t, a, "main")
	press(a, "D")
	if a.modal != nil || !strings.Contains(a.status, "current branch") {
		t.Fatalf("modal=%v status=%q", a.modal, a.status)
	}
}

func TestTagAndDeleteTag(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	a.focus = paneCommits
	press(a, "t")
	typeText(a, "v1")
	press(a, "enter")
	if !strings.Contains(g.Git("tag", "--list"), "v1") {
		t.Fatal("tag not created")
	}
	selectRef(t, a, "v1")
	press(a, "D")
	press(a, "y")
	if strings.Contains(g.Git("tag", "--list"), "v1") {
		t.Fatal("tag not deleted")
	}
}

func TestMergeConflictFlow(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "base\n")
	g.Commit("base")
	g.Git("switch", "-q", "-c", "other")
	g.Write("a.txt", "other\n")
	g.Commit("other change")
	g.Git("switch", "-q", "main")
	g.Write("a.txt", "main\n")
	g.Commit("main change")
	a := newHistApp(t, g)

	selectRef(t, a, "other")
	press(a, "m")
	if a.modal == nil || a.modal.kind != modalConfirm {
		t.Fatal("confirmation expected")
	}
	press(a, "y")
	if a.modal == nil || !strings.Contains(a.modal.title, "Conflicts") || !strings.Contains(a.modal.text, "CONFLICT") {
		t.Fatalf("conflict dialog expected: %+v", a.modal)
	}
	press(a, "x") // close dialog
	if a.modal != nil {
		t.Fatal("dialog must close")
	}
	if out := view(a); !strings.Contains(out, "MERGE IN PROGRESS") {
		t.Fatalf("title must show the merge\n%s", out)
	}
	press(a, "w")
	if len(a.work.unstaged) != 1 || !a.work.unstaged[0].Conflict {
		t.Fatalf("conflict must be listed: %+v", a.work.unstaged)
	}
	if out := view(a); !strings.Contains(out, "U a.txt") {
		t.Fatalf("conflict marker missing\n%s", out)
	}
	press(a, "x")
	if a.modal == nil || a.modal.kind != modalConfirm {
		t.Fatal("abort confirmation expected")
	}
	press(a, "y")
	if a.work.status.InProgress != "" || strings.TrimSpace(g.Git("status", "--porcelain")) != "" {
		t.Fatal("merge must be aborted")
	}
}

func TestMergeResolveAndCommitPrefillsMessage(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "base\n")
	g.Commit("base")
	g.Git("switch", "-q", "-c", "other")
	g.Write("a.txt", "other\n")
	g.Commit("other change")
	g.Git("switch", "-q", "main")
	g.Write("a.txt", "main\n")
	g.Commit("main change")
	a := newHistApp(t, g)
	selectRef(t, a, "other")
	press(a, "m")
	press(a, "y")
	press(a, "x") // close dialog
	g.Write("a.txt", "resolved\n")
	press(a, "w")
	press(a, "space") // stage the resolved file
	press(a, "c")
	if a.modal == nil || !strings.Contains(a.modal.area.Value(), "Merge branch 'other'") {
		t.Fatalf("merge message must be prefilled: %+v", a.modal)
	}
	press(a, "ctrl+s")
	if got := strings.TrimSpace(g.Git("rev-list", "--parents", "-n", "1", "HEAD")); len(strings.Fields(got)) != 3 {
		t.Fatalf("merge commit expected: %s", got)
	}
}

func TestCherryPickAndRevertFromCommitList(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	a.focus = paneCommits
	for i, c := range a.commits {
		if c.Subject == "on feature" {
			a.commitsList.set(i, len(a.commits), 10)
		}
	}
	press(a, "y")
	press(a, "y")
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%s")); got != "on feature" {
		t.Fatalf("head = %q", got)
	}
	a.focus = paneCommits
	a.commitsList.set(0, len(a.commits), 10)
	press(a, "v")
	press(a, "y")
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%s")); !strings.HasPrefix(got, "Revert") {
		t.Fatalf("head = %q", got)
	}
}

func remoteRepo(t *testing.T) (*gittest.Repo, string) {
	remote := gittest.NewBare(t)
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("one")
	g.Git("remote", "add", "origin", remote)
	return g, remote
}

func TestPushSetsUpstreamWithProgress(t *testing.T) {
	g, remote := remoteRepo(t)
	a := newHistApp(t, g)
	press(a, "P")
	if a.modal == nil || a.modal.kind != modalInput || a.modal.input.Value() != "origin" {
		t.Fatalf("remote dialog expected: %+v", a.modal)
	}
	press(a, "enter")
	if a.modal != nil {
		t.Fatalf("dialog must close after the push: %+v", a.modal)
	}
	if got := strings.TrimSpace(g.Git("--git-dir="+remote, "log", "-1", "--format=%s", "main")); got != "one" {
		t.Fatalf("remote head = %q", got)
	}
	if h, _ := a.headRef(); h.Upstream != "origin/main" {
		t.Fatalf("upstream = %q", h.Upstream)
	}
	if !strings.Contains(a.status, "push: done") {
		t.Errorf("status = %q", a.status)
	}
}

func TestPushWithoutRemote(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("one")
	a := newHistApp(t, g)
	press(a, "P")
	if a.modal == nil || a.modal.kind != modalMessage || !strings.Contains(a.modal.text, "git remote add") {
		t.Fatalf("modal = %+v", a.modal)
	}
}

func TestForcePushNeedsConfirmation(t *testing.T) {
	g, remote := remoteRepo(t)
	g.Git("push", "-q", "-u", "origin", "main")
	g.Git("commit", "-q", "--amend", "-m", "one amended")
	a := newHistApp(t, g)
	press(a, "ctrl+f")
	if a.modal == nil || a.modal.kind != modalConfirm || !strings.Contains(a.modal.text, "--force-with-lease") {
		t.Fatalf("confirmation with the command expected: %+v", a.modal)
	}
	press(a, "n")
	if got := strings.TrimSpace(g.Git("--git-dir="+remote, "log", "-1", "--format=%s", "main")); got != "one" {
		t.Fatalf("remote must not change after no: %q", got)
	}
	press(a, "ctrl+f")
	press(a, "y")
	if got := strings.TrimSpace(g.Git("--git-dir="+remote, "log", "-1", "--format=%s", "main")); got != "one amended" {
		t.Fatalf("remote head = %q", got)
	}
}

func TestPlainPushRejectedShowsError(t *testing.T) {
	g, _ := remoteRepo(t)
	g.Git("push", "-q", "-u", "origin", "main")
	g.Git("commit", "-q", "--amend", "-m", "one amended")
	a := newHistApp(t, g)
	press(a, "P")
	if a.modal == nil || a.modal.kind != modalMessage || !strings.Contains(a.modal.title, "push") {
		t.Fatalf("error dialog expected: %+v", a.modal)
	}
}

func TestFetchAndPull(t *testing.T) {
	g, remote := remoteRepo(t)
	g.Git("push", "-q", "-u", "origin", "main")
	other := gittest.Clone(t, remote)
	other.Write("b.txt", "b\n")
	other.Commit("two")
	other.Git("push", "-q")

	a := newHistApp(t, g)
	press(a, "f")
	if h, _ := a.headRef(); h.Behind != 1 {
		t.Fatalf("behind = %d", h.Behind)
	}
	if out := view(a); !strings.Contains(out, "↓1") {
		t.Fatalf("title must show behind count\n%s", out)
	}
	press(a, "F")
	if h, _ := a.headRef(); h.Behind != 0 {
		t.Fatalf("behind after pull = %d", h.Behind)
	}
	if len(a.commits) != 2 {
		t.Fatalf("commits = %d", len(a.commits))
	}
}

func TestPullWithoutUpstream(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	press(a, "F")
	if !strings.Contains(a.status, "No upstream") {
		t.Fatalf("status = %q", a.status)
	}
}

func TestSetUpstreamFromRemoteBranch(t *testing.T) {
	g, _ := remoteRepo(t)
	g.Git("push", "-q", "origin", "main:extra")
	g.Git("fetch", "-q")
	a := newHistApp(t, g)
	selectRef(t, a, "origin/extra")
	press(a, "u")
	press(a, "y")
	if h, _ := a.headRef(); h.Upstream != "origin/extra" {
		t.Fatalf("upstream = %q", h.Upstream)
	}
}

func TestAbortWithoutOperation(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	press(a, "x")
	if !strings.Contains(a.status, "Nothing to abort") {
		t.Fatalf("status = %q", a.status)
	}
}
