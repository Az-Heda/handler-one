package git

import (
	"context"
	"errors"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

func refNamed(t *testing.T, r *Repo, name string) Ref {
	t.Helper()
	refs, err := r.Refs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range refs {
		if ref.Name == name {
			return ref
		}
	}
	t.Fatalf("ref %q not found in %+v", name, refs)
	return Ref{}
}

func TestBranchLifecycle(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("init")
	r := open(t, g)
	ctx := context.Background()

	if err := r.CreateBranch(ctx, "feature", "main", true); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("branch", "--show-current")); got != "feature" {
		t.Fatalf("current = %q", got)
	}
	g.Write("b.txt", "b\n")
	g.Commit("on feature")
	if err := r.Checkout(ctx, refNamed(t, r, "main")); err != nil {
		t.Fatal(err)
	}
	if err := r.RenameBranch(ctx, "feature", "feat2"); err != nil {
		t.Fatal(err)
	}
	refNamed(t, r, "feat2")

	err := r.DeleteBranch(ctx, "feat2", false)
	if err == nil || !IsNotMerged(err) {
		t.Fatalf("delete of an unmerged branch must be refused with IsNotMerged: %v", err)
	}
	if err := r.DeleteBranch(ctx, "feat2", true); err != nil {
		t.Fatal(err)
	}
	if err := r.CreateBranch(ctx, "", "main", false); err == nil {
		t.Error("empty name must fail")
	}
}

func TestCheckoutCommitAndTags(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("one")
	g.Write("a.txt", "b\n")
	g.Commit("two")
	r := open(t, g)
	ctx := context.Background()
	cs, _ := r.Commits(ctx, 0, 10)

	if err := r.CreateTag(ctx, "v1", cs[1].Hash); err != nil {
		t.Fatal(err)
	}
	if err := r.Checkout(ctx, refNamed(t, r, "v1")); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("rev-parse", "HEAD")); got != cs[1].Hash {
		t.Fatalf("HEAD = %s", got)
	}
	if err := r.CheckoutCommit(ctx, cs[0].Hash); err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteTag(ctx, "v1"); err != nil {
		t.Fatal(err)
	}
	refs, _ := r.Refs(ctx)
	for _, ref := range refs {
		if ref.Kind == RefTag {
			t.Errorf("tag left: %+v", ref)
		}
	}
}

func conflictRepo(t *testing.T) (*Repo, *gittest.Repo) {
	g := gittest.New(t)
	g.Write("a.txt", "base\n")
	g.Commit("base")
	g.Git("switch", "-q", "-c", "other")
	g.Write("a.txt", "other side\n")
	g.Commit("other change")
	g.Git("switch", "-q", "main")
	g.Write("a.txt", "main side\n")
	g.Commit("main change")
	return open(t, g), g
}

func TestMergeConflictAndAbort(t *testing.T) {
	r, g := conflictRepo(t)
	ctx := context.Background()
	err := r.Merge(ctx, "other")
	var ce *ConflictError
	if !errors.As(err, &ce) || ce.Op != "merge" || !strings.Contains(ce.Output, "CONFLICT") {
		t.Fatalf("err = %v", err)
	}
	if r.InProgress() != "merge" {
		t.Fatalf("InProgress = %q", r.InProgress())
	}
	if !strings.Contains(r.MergeMessage(), "Merge branch 'other'") {
		t.Errorf("MergeMessage = %q", r.MergeMessage())
	}
	st, _ := r.Status(ctx)
	if e, ok := find(st, "a.txt"); !ok || !e.Conflict || st.InProgress != "merge" {
		t.Fatalf("status = %+v", st)
	}
	if err := r.Abort(ctx); err != nil {
		t.Fatal(err)
	}
	if r.InProgress() != "" {
		t.Fatal("merge must be aborted")
	}
	if out := strings.TrimSpace(g.Git("status", "--porcelain")); out != "" {
		t.Fatalf("tree not clean: %s", out)
	}
	if err := r.Abort(ctx); err == nil {
		t.Error("abort without operation must fail")
	}
}

func TestMergeResolveAndCommit(t *testing.T) {
	r, g := conflictRepo(t)
	ctx := context.Background()
	_ = r.Merge(ctx, "other")
	g.Write("a.txt", "resolved\n")
	if err := r.Stage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := r.Commit(ctx, r.MergeMessage(), false); err != nil {
		t.Fatal(err)
	}
	if r.InProgress() != "" {
		t.Fatal("merge must be finished")
	}
	cs, _ := r.Commits(ctx, 0, 1)
	if len(cs[0].Parents) != 2 {
		t.Fatalf("merge commit expected: %+v", cs[0])
	}
}

func TestMergeFastForward(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("init")
	g.Git("switch", "-q", "-c", "topic")
	g.Write("b.txt", "b\n")
	g.Commit("topic")
	g.Git("switch", "-q", "main")
	r := open(t, g)
	if err := r.Merge(context.Background(), "topic"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%s")); got != "topic" {
		t.Fatalf("head = %q", got)
	}
}

func TestCherryPickAndRevert(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("init")
	g.Git("switch", "-q", "-c", "topic")
	g.Write("b.txt", "b\n")
	g.Commit("add b")
	topic := strings.TrimSpace(g.Git("rev-parse", "HEAD"))
	g.Git("switch", "-q", "main")
	r := open(t, g)
	ctx := context.Background()

	if err := r.CherryPick(ctx, topic, 0); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%s")); got != "add b" {
		t.Fatalf("head = %q", got)
	}
	if err := r.Revert(ctx, "HEAD", 0); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%s")); !strings.HasPrefix(got, "Revert") {
		t.Fatalf("head = %q", got)
	}
}

func TestCherryPickConflict(t *testing.T) {
	r, _ := conflictRepo(t)
	ctx := context.Background()
	cs, _ := r.Commits(ctx, 0, 10)
	var other string
	for _, c := range cs {
		if c.Subject == "other change" {
			other = c.Hash
		}
	}
	err := r.CherryPick(ctx, other, 0)
	var ce *ConflictError
	if !errors.As(err, &ce) || ce.Op != "cherry-pick" {
		t.Fatalf("err = %v", err)
	}
	if r.InProgress() != "cherry-pick" {
		t.Fatalf("InProgress = %q", r.InProgress())
	}
	if err := r.Abort(ctx); err != nil {
		t.Fatal(err)
	}
}
