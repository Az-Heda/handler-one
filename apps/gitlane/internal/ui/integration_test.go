package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

// TestWorkflowEndToEnd drives the application with keys against a real repository.
// It covers stage, commit, branch, rebase with a conflict, interactive squash, reflog and push.
func TestWorkflowEndToEnd(t *testing.T) {
	g := gittest.New(t)
	g.Write("shared.txt", "line1\nline2\nline3\n")
	g.Commit("initial")

	// Changes view: stage a file and commit it.
	a := newWorkApp(t, g)
	g.Write("notes.txt", "first note\n")
	press(a, "r")
	if len(a.work.unstaged) != 1 {
		t.Fatalf("unstaged = %+v", a.work.unstaged)
	}
	press(a, "space")
	press(a, "c")
	typeText(a, "add notes")
	press(a, "ctrl+s")
	if got := subjectsOf(g); got != "add notes initial" {
		t.Fatalf("after commit: %q", got)
	}

	// History view: new branch "topic" at the selected commit.
	press(a, "w")
	a.focus = paneCommits
	a.commitsList.set(0, len(a.commits), 10)
	press(a, "b")
	typeText(a, "topic")
	press(a, "enter")
	if current(g) != "topic" {
		t.Fatalf("branch = %q", current(g))
	}
	g.Write("shared.txt", "line1\nTOPIC\nline3\n")
	g.Commit("topic edit 1")
	g.Write("topic.txt", "t\n")
	g.Commit("topic file")

	// main moves on and conflicts with topic.
	g.Git("switch", "-q", "main")
	g.Write("shared.txt", "line1\nMAIN\nline3\n")
	g.Commit("main edit")
	g.Git("switch", "-q", "topic")
	drain(a, a.reload())

	// Rebase topic onto main. The first commit conflicts.
	selectRef(t, a, "main")
	press(a, "B")
	press(a, "y")
	if a.modal == nil || !strings.Contains(a.modal.title, "Conflicts") {
		t.Fatalf("conflict dialog expected, modal %+v", a.modal)
	}
	press(a, "x")
	press(a, "w")
	press(a, "enter")
	if a.screen == nil || a.screen.kind != screenConflict {
		t.Fatalf("conflict view expected: %q", a.status)
	}
	press(a, "t") // keep the topic version
	press(a, "enter")
	press(a, "X")
	if a.repo.InProgress() != "" {
		t.Fatalf("rebase must finish, status %q, modal %+v", a.status, a.modal)
	}
	if got := subjectsOf(g); got != "topic file topic edit 1 main edit add notes initial" {
		t.Fatalf("after rebase: %q", got)
	}
	data, _ := os.ReadFile(filepath.Join(g.Dir, "shared.txt"))
	if !strings.Contains(string(data), "TOPIC") || strings.Contains(string(data), "MAIN") {
		t.Fatalf("shared.txt = %q", data)
	}

	// Interactive rebase: squash the two topic commits into one.
	press(a, "w")
	drain(a, a.reload())
	a.focus = paneCommits
	a.commitsList.set(2, len(a.commits), 10) // "main edit"
	if a.commits[2].Subject != "main edit" {
		t.Fatalf("selected %q", a.commits[2].Subject)
	}
	press(a, "I")
	if a.screen == nil || len(a.screen.todo) != 2 {
		t.Fatalf("editor: %+v", a.screen)
	}
	press(a, "down")
	press(a, "s")
	press(a, "enter")
	press(a, "y")
	if got := subjectsOf(g); !strings.HasPrefix(got, "topic edit 1 main edit") {
		t.Fatalf("after squash: %q", got)
	}
	if _, err := os.Stat(filepath.Join(g.Dir, "topic.txt")); err != nil {
		t.Fatal("topic.txt must survive the squash")
	}

	// Reset hard to "main edit", then recover with the reflog.
	drain(a, a.reload())
	before := strings.TrimSpace(g.Git("rev-parse", "HEAD"))
	a.focus = paneCommits
	a.commitsList.set(1, len(a.commits), 10)
	press(a, "e")
	press(a, "h")
	press(a, "y")
	if got := subjectsOf(g); !strings.HasPrefix(got, "main edit") {
		t.Fatalf("after reset: %q", got)
	}
	press(a, "L")
	for i, e := range a.screen.reflog {
		if e.Hash == before {
			a.screen.list.set(i, len(a.screen.reflog), 10)
			break
		}
	}
	press(a, "enter")
	typeText(a, "2")
	press(a, "enter")
	if strings.TrimSpace(g.Git("rev-parse", "HEAD")) != before {
		t.Fatalf("recovery failed, branch %q", current(g))
	}

	// Push to a bare remote (new branch with upstream).
	bare := gittest.NewBare(t)
	g.Git("remote", "add", "origin", bare)
	drain(a, a.reload())
	press(a, "P")
	if a.modal == nil || a.modal.kind != modalInput {
		t.Fatalf("remote dialog expected, modal %+v", a.modal)
	}
	press(a, "enter")
	out, err := gitOut(bare, "log", "--format=%s", "recovered2")
	if err != nil || !strings.Contains(out, "topic edit 1") {
		t.Fatalf("remote log %q, err %v", out, err)
	}
}

func gitOut(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"--git-dir", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
