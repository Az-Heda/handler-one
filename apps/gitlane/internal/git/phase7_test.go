package git

import (
	"context"
	"errors"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

func TestPullArgs(t *testing.T) {
	tests := []struct {
		mode, want string
		fail       bool
	}{
		{PullFFOnly, "pull --ff-only --progress", false},
		{PullMerge, "pull --no-rebase --no-edit --progress", false},
		{PullRebase, "pull --rebase --progress", false},
		{"", "", true},
		{"squash", "", true},
	}
	for _, tc := range tests {
		got, err := PullArgs(tc.mode)
		if (err != nil) != tc.fail || strings.Join(got, " ") != tc.want {
			t.Errorf("PullArgs(%q) = %v, %v", tc.mode, got, err)
		}
	}
}

// divergedClone has one local commit and one remote commit that the clone does not have.
func divergedClone(t *testing.T, localFile, remoteFile string) (*gittest.Repo, *Repo) {
	t.Helper()
	remote := gittest.NewBare(t)
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("base")
	g.Git("remote", "add", "origin", remote)
	g.Git("push", "-q", "-u", "origin", "main")
	other := gittest.Clone(t, remote)
	other.Write(remoteFile, "remote\n")
	other.Commit("remote change")
	other.Git("push", "-q")
	g.Write(localFile, "local\n")
	g.Commit("local change")
	return g, open(t, g)
}

func TestPullModesOnDivergedBranch(t *testing.T) {
	ctx := context.Background()

	t.Run("ff-only fails", func(t *testing.T) {
		_, r := divergedClone(t, "l.txt", "r.txt")
		if err := r.Pull(ctx, PullFFOnly, nil); err == nil {
			t.Fatal("ff-only must fail when the branches diverged")
		}
	})

	t.Run("merge creates a merge commit", func(t *testing.T) {
		g, r := divergedClone(t, "l.txt", "r.txt")
		if err := r.Pull(ctx, PullMerge, nil); err != nil {
			t.Fatal(err)
		}
		parents := strings.Fields(g.Git("log", "-1", "--format=%P"))
		if len(parents) != 2 {
			t.Fatalf("HEAD parents = %v, want a merge commit", parents)
		}
	})

	t.Run("rebase keeps a linear history", func(t *testing.T) {
		g, r := divergedClone(t, "l.txt", "r.txt")
		if err := r.Pull(ctx, PullRebase, nil); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(subjects(t, g), " "); got != "local change remote change base" {
			t.Fatalf("log = %q", got)
		}
		if m := refNamed(t, r, "main"); m.Ahead != 1 || m.Behind != 0 {
			t.Fatalf("main = %+v", m)
		}
	})

	t.Run("unknown mode", func(t *testing.T) {
		_, r := divergedClone(t, "l.txt", "r.txt")
		if err := r.Pull(ctx, "squash", nil); err == nil {
			t.Fatal("unknown mode must fail")
		}
	})
}

func TestPullConflictReturnsConflictError(t *testing.T) {
	ctx := context.Background()
	for _, mode := range []string{PullMerge, PullRebase} {
		t.Run(mode, func(t *testing.T) {
			g, r := divergedClone(t, "same.txt", "same.txt")
			err := r.Pull(ctx, mode, nil)
			var ce *ConflictError
			if !errors.As(err, &ce) {
				t.Fatalf("err = %v, want ConflictError", err)
			}
			wantOp := map[string]string{PullMerge: "merge", PullRebase: "rebase"}[mode]
			if ce.Op != wantOp || r.InProgress() != wantOp {
				t.Fatalf("op = %q, in progress = %q, want %q", ce.Op, r.InProgress(), wantOp)
			}
			if err := r.Abort(ctx); err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(g.Git("log", "-1", "--format=%s")); got != "local change" {
				t.Fatalf("HEAD after abort = %q", got)
			}
		})
	}
}

func TestCommitMessage(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Git("add", "-A")
	g.Git("commit", "-q", "-m", "subject line", "-m", "body line")
	r := open(t, g)
	got, err := r.CommitMessage(context.Background(), "HEAD")
	if err != nil || got != "subject line\n\nbody line" {
		t.Fatalf("message = %q, %v", got, err)
	}
}

func TestRewordHeadIgnoresStagedChanges(t *testing.T) {
	g, r := featureRepo(t)
	g.Write("staged.txt", "s\n")
	g.Git("add", "staged.txt")
	before := strings.TrimSpace(g.Git("rev-parse", "HEAD"))
	if err := r.Reword(context.Background(), "HEAD", "f3 new\n\nwith a body"); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(g.Git("rev-parse", "HEAD")) == before {
		t.Fatal("HEAD must change")
	}
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%B")); got != "f3 new\n\nwith a body" {
		t.Fatalf("message = %q", got)
	}
	if got := strings.TrimSpace(g.Git("diff", "--cached", "--name-only")); got != "staged.txt" {
		t.Fatalf("staged file must stay staged, index = %q", got)
	}
	if got := strings.TrimSpace(g.Git("show", "--name-only", "--format=", "HEAD")); got != "f3.txt" {
		t.Fatalf("the commit must keep its files, got %q", got)
	}
}

func TestRewordOlderCommit(t *testing.T) {
	g, r := featureRepo(t)
	g.Write("f1.txt", "f1 edited in the working tree\n") // local change: autostash keeps it
	items, err := r.RebaseTodo(context.Background(), "main")
	if err != nil {
		t.Fatal(err)
	}
	filesBefore := g.Git("diff", "--name-only", "main", "HEAD")
	if err := r.Reword(context.Background(), items[1].Hash, "f2 reworded\n\nlong body"); err != nil {
		t.Fatal(err)
	}
	// subjects() splits the log on spaces, so "f2 reworded" is two fields.
	if got := strings.Join(subjects(t, g), " "); got != "f3 f2 reworded f1 m1" {
		t.Fatalf("log = %q", got)
	}
	if got := strings.TrimSpace(g.Git("log", "--format=%B", "-1", "HEAD~1")); got != "f2 reworded\n\nlong body" {
		t.Fatalf("message = %q", got)
	}
	if after := g.Git("diff", "--name-only", "main", "HEAD"); after != filesBefore {
		t.Fatalf("files changed: %q -> %q", filesBefore, after)
	}
	if r.InProgress() != "" {
		t.Fatal("rebase still in progress")
	}
	if got := strings.TrimSpace(g.Git("status", "--porcelain")); !strings.Contains(got, "f1.txt") {
		t.Fatalf("the local change must come back after the rebase, status = %q", got)
	}
}

func TestRewordErrors(t *testing.T) {
	g, r := featureRepo(t)
	ctx := context.Background()
	root := strings.TrimSpace(g.Git("rev-list", "--max-parents=0", "HEAD"))
	if err := r.Reword(ctx, root, "x"); err == nil || !strings.Contains(err.Error(), "first commit") {
		t.Errorf("root commit: err = %v", err)
	}
	if err := r.Reword(ctx, "HEAD", "  \n"); err == nil {
		t.Error("empty message must fail")
	}
	if err := r.Reword(ctx, "no-such-rev", "x"); err == nil {
		t.Error("unknown revision must fail")
	}
	// A commit on another branch is not on the current branch.
	g.Git("switch", "-q", "main")
	g.Write("m2.txt", "m2\n")
	g.Commit("m2")
	other := strings.TrimSpace(g.Git("rev-parse", "feature"))
	if err := r.Reword(ctx, other, "x"); err == nil {
		t.Error("a commit that is not on the current branch must fail")
	}
}

func TestRewordRefusesMergeInRange(t *testing.T) {
	g, r := featureRepo(t)
	g.Git("switch", "-q", "main")
	g.Git("merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	g.Write("after.txt", "x\n")
	g.Commit("after")
	f1 := strings.TrimSpace(g.Git("rev-parse", "feature~2"))
	if err := r.Reword(context.Background(), f1, "x"); err == nil || !strings.Contains(err.Error(), "merge commit") {
		t.Fatalf("err = %v, want a merge commit error", err)
	}
}

func entry(hash, msg string) ReflogEntry { return ReflogEntry{Hash: hash, Message: msg} }

func TestPlanUndoPure(t *testing.T) {
	tests := []struct {
		name    string
		entries []ReflogEntry
		args    string
		fail    string
	}{
		{"commit", []ReflogEntry{entry("bbbbbbb1", "commit: two"), entry("aaaaaaa1", "commit: one")}, "reset --soft aaaaaaa1", ""},
		{"amend", []ReflogEntry{entry("bbbbbbb1", "commit (amend): two"), entry("aaaaaaa1", "commit: two")}, "reset --soft aaaaaaa1", ""},
		{"initial commit", []ReflogEntry{entry("aaaaaaa1", "commit (initial): one"), entry("x", "x")}, "", "first commit"},
		{"merge commit", []ReflogEntry{entry("bbbbbbb1", "commit (merge): Merge branch 'x'"), entry("aaaaaaa1", "commit: one")}, "reset --keep aaaaaaa1", ""},
		{"fast-forward merge", []ReflogEntry{entry("bbbbbbb1", "merge x: Fast-forward"), entry("aaaaaaa1", "commit: one")}, "reset --keep aaaaaaa1", ""},
		{"pull", []ReflogEntry{entry("bbbbbbb1", "pull: Fast-forward"), entry("aaaaaaa1", "commit: one")}, "reset --keep aaaaaaa1", ""},
		{"reset", []ReflogEntry{entry("aaaaaaa1", "reset: moving to HEAD~1"), entry("bbbbbbb1", "commit: two")}, "reset --keep bbbbbbb1", ""},
		{"checkout branch", []ReflogEntry{entry("bbbbbbb1", "checkout: moving from main to feature/x"), entry("aaaaaaa1", "commit: one")}, "checkout main", ""},
		{"checkout hash", []ReflogEntry{entry("bbbbbbb1", "checkout: moving from 0123456789abcdef to main"), entry("aaaaaaa1", "commit: one")}, "checkout 0123456789abcdef", ""},
		{"rebase run", []ReflogEntry{
			entry("d4", "rebase (finish): returning to refs/heads/f"),
			entry("d4", "rebase (pick): f3"),
			entry("d3", "rebase (pick): f2"),
			entry("d2", "rebase (start): checkout main"),
			entry("orig", "commit: f3"),
		}, "reset --keep orig", ""},
		{"rebase without start", []ReflogEntry{entry("d4", "rebase (pick): f3"), entry("d3", "rebase (pick): f2")}, "", "start of the rebase"},
		{"one entry", []ReflogEntry{entry("a", "commit (initial): one")}, "", "nothing to undo"},
		{"no entries", nil, "", "nothing to undo"},
		{"no move", []ReflogEntry{entry("aaaaaaa1", "reset: moving to HEAD"), entry("aaaaaaa1", "commit: one")}, "", "did not move"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := planUndo(tc.entries)
			if tc.fail != "" {
				if err == nil || !strings.Contains(err.Error(), tc.fail) {
					t.Fatalf("err = %v, want %q", err, tc.fail)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(p.Args, " "); got != tc.args {
				t.Fatalf("args = %q, want %q", got, tc.args)
			}
			if p.Summary == "" || p.Command() != "git "+tc.args {
				t.Fatalf("summary = %q, command = %q", p.Summary, p.Command())
			}
		})
	}
}

func undoOnce(t *testing.T, r *Repo) UndoPlan {
	t.Helper()
	p, err := r.PlanUndo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Undo(context.Background(), p); err != nil {
		t.Fatalf("%s: %v", p.Command(), err)
	}
	return p
}

func TestUndoCommitKeepsChangesStaged(t *testing.T) {
	g, r := featureRepo(t)
	g.Write("new.txt", "n\n")
	g.Commit("to undo")
	undoOnce(t, r)
	if got := strings.Join(subjects(t, g), " "); got != "f3 f2 f1 m1" {
		t.Fatalf("log = %q", got)
	}
	if got := strings.TrimSpace(g.Git("diff", "--cached", "--name-only")); got != "new.txt" {
		t.Fatalf("index = %q, the committed file must be staged again", got)
	}
}

func TestUndoCheckout(t *testing.T) {
	g, r := featureRepo(t)
	g.Git("switch", "-q", "main")
	if got := undoOnce(t, r).Args; strings.Join(got, " ") != "checkout feature" {
		t.Fatalf("args = %v", got)
	}
	if got := strings.TrimSpace(g.Git("branch", "--show-current")); got != "feature" {
		t.Fatalf("branch = %q", got)
	}
}

func TestUndoResetHard(t *testing.T) {
	g, r := featureRepo(t)
	g.Git("reset", "-q", "--hard", "HEAD~2")
	undoOnce(t, r)
	if got := strings.Join(subjects(t, g), " "); got != "f3 f2 f1 m1" {
		t.Fatalf("log = %q", got)
	}
}

func TestUndoMergeAndPull(t *testing.T) {
	g, r := featureRepo(t)
	g.Git("switch", "-q", "main")
	g.Git("merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	undoOnce(t, r)
	if got := strings.Join(subjects(t, g), " "); got != "m1" {
		t.Fatalf("log after undo of the merge = %q", got)
	}
}

func TestUndoWholeRebase(t *testing.T) {
	g, r := featureRepo(t)
	g.Git("switch", "-q", "main")
	g.Write("m2.txt", "m2\n")
	g.Commit("m2")
	g.Git("switch", "-q", "feature")
	before := strings.TrimSpace(g.Git("rev-parse", "HEAD"))
	if err := r.Rebase(context.Background(), "main"); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(g.Git("rev-parse", "HEAD")) == before {
		t.Fatal("rebase must change HEAD")
	}
	undoOnce(t, r)
	if got := strings.TrimSpace(g.Git("rev-parse", "HEAD")); got != before {
		t.Fatalf("HEAD = %s, want %s (the state before the rebase)", got, before)
	}
}

func TestUndoRefusesStalePlanAndOperationInProgress(t *testing.T) {
	g, r := featureRepo(t)
	ctx := context.Background()
	p, err := r.PlanUndo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	g.Write("more.txt", "m\n")
	g.Commit("newer")
	if err := r.Undo(ctx, p); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("stale plan: err = %v", err)
	}
	if got := strings.Join(subjects(t, g), " "); got != "newer f3 f2 f1 m1" {
		t.Fatalf("a stale plan must change nothing: %q", got)
	}

	// An operation in progress blocks the plan.
	cr, _ := conflictRepo(t)
	if err := cr.Merge(ctx, "other"); err == nil {
		t.Fatal("the merge must stop with conflicts")
	}
	if _, err := cr.PlanUndo(ctx); err == nil || !strings.Contains(err.Error(), "in progress") {
		t.Fatalf("err = %v, want an in progress error", err)
	}
}

func TestUndoKeepRefusesToOverwriteLocalFiles(t *testing.T) {
	g, r := featureRepo(t)
	g.Git("reset", "-q", "--hard", "HEAD~1") // reset entry: undo = reset --keep
	g.Write("f3.txt", "untracked file in the way\n")
	p, err := r.PlanUndo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Undo(context.Background(), p); err == nil {
		t.Fatal("reset --keep must refuse to overwrite a local change")
	}
	if got := strings.Join(subjects(t, g), " "); got != "f2 f1 m1" {
		t.Fatalf("a refused undo must change nothing: %q", got)
	}
}
