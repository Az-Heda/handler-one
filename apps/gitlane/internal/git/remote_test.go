package git

import (
	"context"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

func TestPushFetchPull(t *testing.T) {
	remote := gittest.NewBare(t)
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("one")
	g.Git("remote", "add", "origin", remote)
	r := open(t, g)
	ctx := context.Background()

	remotes, err := r.Remotes(ctx)
	if err != nil || len(remotes) != 1 || remotes[0] != "origin" {
		t.Fatalf("remotes = %v, %v", remotes, err)
	}
	if refNamed(t, r, "main").Upstream != "" {
		t.Fatal("no upstream expected")
	}
	if err := r.Push(ctx, PushOptions{SetUpstream: true}, nil); err == nil {
		t.Error("missing remote must fail")
	}
	var lines []string
	if err := r.Push(ctx, PushOptions{SetUpstream: true, Remote: "origin", Branch: "main"}, func(l string) { lines = append(lines, l) }); err != nil {
		t.Fatal(err)
	}
	if len(lines) == 0 {
		t.Error("push must report progress lines")
	}
	if m := refNamed(t, r, "main"); m.Upstream != "origin/main" || m.Ahead != 0 || m.Behind != 0 {
		t.Fatalf("main = %+v", m)
	}

	// A second clone pushes a commit.
	other := gittest.Clone(t, remote)
	other.Write("b.txt", "b\n")
	other.Commit("two")
	other.Git("push", "-q")

	if err := r.Fetch(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if m := refNamed(t, r, "main"); m.Behind != 1 {
		t.Fatalf("after fetch main = %+v", m)
	}
	refNamed(t, r, "origin/main")
	if err := r.Pull(ctx, PullFFOnly, nil); err != nil {
		t.Fatal(err)
	}
	if m := refNamed(t, r, "main"); m.Behind != 0 || m.Ahead != 0 {
		t.Fatalf("after pull main = %+v", m)
	}
	cs, _ := r.Commits(ctx, 0, 10)
	if len(cs) != 2 {
		t.Fatalf("commits = %d", len(cs))
	}
}

func TestForcePushNeedsLease(t *testing.T) {
	remote := gittest.NewBare(t)
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("one")
	g.Git("remote", "add", "origin", remote)
	g.Git("push", "-q", "-u", "origin", "main")
	r := open(t, g)
	ctx := context.Background()

	g.Git("commit", "-q", "--amend", "-m", "one amended")
	if err := r.Push(ctx, PushOptions{}, nil); err == nil {
		t.Fatal("a plain push of a rewritten branch must fail")
	}
	if err := r.Push(ctx, PushOptions{ForceLease: true}, nil); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("--git-dir="+remote, "log", "-1", "--format=%s", "main")); got != "one amended" {
		t.Fatalf("remote head = %q", got)
	}

	// Someone else pushes: the lease protects their commit.
	other := gittest.Clone(t, remote)
	other.Write("x.txt", "x\n")
	other.Commit("theirs")
	other.Git("push", "-q")
	g.Git("commit", "-q", "--amend", "-m", "mine again")
	if err := r.Push(ctx, PushOptions{ForceLease: true}, nil); err == nil {
		t.Fatal("force-with-lease must refuse to overwrite unknown commits")
	}
}

func TestSetUpstreamAndDeleteRemoteBranch(t *testing.T) {
	remote := gittest.NewBare(t)
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("one")
	g.Git("remote", "add", "origin", remote)
	g.Git("push", "-q", "origin", "main", "main:extra")
	g.Git("fetch", "-q")
	r := open(t, g)
	ctx := context.Background()

	if err := r.SetUpstream(ctx, "origin/extra"); err != nil {
		t.Fatal(err)
	}
	if m := refNamed(t, r, "main"); m.Upstream != "origin/extra" {
		t.Fatalf("main = %+v", m)
	}
	if err := r.DeleteRemoteBranch(ctx, "origin/extra", nil); err != nil {
		t.Fatal(err)
	}
	if out := g.Git("--git-dir="+remote, "branch", "--list", "extra"); strings.TrimSpace(out) != "" {
		t.Fatalf("remote branch still exists: %s", out)
	}
}

func TestCheckoutRemoteBranchCreatesTracking(t *testing.T) {
	remote := gittest.NewBare(t)
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("one")
	g.Git("remote", "add", "origin", remote)
	g.Git("push", "-q", "origin", "main:feature/x")
	g.Git("fetch", "-q")
	r := open(t, g)
	if err := r.Checkout(context.Background(), refNamed(t, r, "origin/feature/x")); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("branch", "--show-current")); got != "feature/x" {
		t.Fatalf("current = %q", got)
	}
	// A second checkout uses the existing local branch.
	g.Git("switch", "-q", "main")
	if err := r.Checkout(context.Background(), refNamed(t, r, "origin/feature/x")); err != nil {
		t.Fatal(err)
	}
}

func TestPushArgs(t *testing.T) {
	got := strings.Join(PushOptions{SetUpstream: true, Remote: "origin", Branch: "b", ForceLease: true}.PushArgs(), " ")
	if got != "push --progress --force-with-lease -u origin b" {
		t.Fatalf("args = %s", got)
	}
}
