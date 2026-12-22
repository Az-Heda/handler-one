package git

import (
	"context"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

func open(t *testing.T, g *gittest.Repo) *Repo {
	t.Helper()
	r, err := Open(context.Background(), g.Dir)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func find(st Status, path string) (StatusEntry, bool) {
	for _, e := range st.Entries {
		if e.Path == path {
			return e, true
		}
	}
	return StatusEntry{}, false
}

func numbered(n int, changed map[int]string) string {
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

func TestStatusAndStage(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Write("gone.txt", "x\n")
	g.Commit("init")
	g.Write("a.txt", "a2\n")
	g.Write("new.txt", "n\n")
	g.Write("dir/deep.txt", "d\n")
	g.Git("rm", "-q", "--cached", "gone.txt")
	r := open(t, g)
	ctx := context.Background()

	st, err := r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Branch != "main" {
		t.Errorf("branch = %q", st.Branch)
	}
	if e, ok := find(st, "a.txt"); !ok || !e.IsUnstaged() || e.IsStaged() || e.Y != 'M' {
		t.Errorf("a.txt = %+v", e)
	}
	if e, ok := find(st, "new.txt"); !ok || !e.Untracked {
		t.Errorf("new.txt = %+v", e)
	}
	if _, ok := find(st, "dir/deep.txt"); !ok {
		t.Error("untracked files must be listed one by one")
	}
	if e, ok := find(st, "gone.txt"); !ok || !e.IsStaged() || e.X != 'D' {
		t.Errorf("gone.txt = %+v", e)
	}

	if err := r.Stage(ctx, "a.txt", "new.txt"); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	if e, _ := find(st, "a.txt"); !e.IsStaged() || e.IsUnstaged() {
		t.Errorf("after stage a.txt = %+v", e)
	}
	if err := r.Unstage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	if e, _ := find(st, "a.txt"); e.IsStaged() || !e.IsUnstaged() {
		t.Errorf("after unstage a.txt = %+v", e)
	}
	if err := r.StageAll(ctx); err != nil {
		t.Fatal(err)
	}
	if err := r.UnstageAll(ctx); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	for _, e := range st.Entries {
		if e.IsStaged() {
			t.Errorf("%s still staged", e.Path)
		}
	}
}

func TestUnstageWithoutHead(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	r := open(t, g)
	ctx := context.Background()
	if err := r.Stage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := r.Unstage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(ctx)
	if e, _ := find(st, "a.txt"); !e.Untracked {
		t.Errorf("a.txt = %+v", e)
	}
	if err := r.Stage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := r.UnstageAll(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestDiscard(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("init")
	g.Write("a.txt", "changed\n")
	g.Write("u.txt", "u\n")
	r := open(t, g)
	ctx := context.Background()
	st, _ := r.Status(ctx)
	a, _ := find(st, "a.txt")
	u, _ := find(st, "u.txt")
	if err := r.Discard(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := r.Discard(ctx, u); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	if len(st.Entries) != 0 {
		t.Errorf("entries left: %+v", st.Entries)
	}
}

func TestHunkStaging(t *testing.T) {
	g := gittest.New(t)
	g.Write("f.txt", numbered(40, nil))
	g.Commit("init")
	g.Write("f.txt", numbered(40, map[int]string{2: "FIRST CHANGE", 38: "SECOND CHANGE"}))
	r := open(t, g)
	ctx := context.Background()
	st, _ := r.Status(ctx)
	e, _ := find(st, "f.txt")

	patch, err := r.WorkDiff(ctx, e, false, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	p := ParsePatch(patch)
	if len(p.Hunks) != 2 {
		t.Fatalf("hunks = %d\n%s", len(p.Hunks), patch)
	}
	if err := r.ApplyPatch(ctx, p.HunkPatch(1), false); err != nil {
		t.Fatal(err)
	}
	cached := g.Git("diff", "--cached")
	if !strings.Contains(cached, "SECOND CHANGE") || strings.Contains(cached, "FIRST CHANGE") {
		t.Fatalf("cached diff:\n%s", cached)
	}
	// The staged diff has one hunk. Unstage it.
	st, _ = r.Status(ctx)
	e, _ = find(st, "f.txt")
	sp, _ := r.WorkDiff(ctx, e, true, DiffOptions{})
	sparsed := ParsePatch(sp)
	if len(sparsed.Hunks) != 1 {
		t.Fatalf("staged hunks = %d", len(sparsed.Hunks))
	}
	if err := r.ApplyPatch(ctx, sparsed.HunkPatch(0), true); err != nil {
		t.Fatal(err)
	}
	if out := g.Git("diff", "--cached"); strings.TrimSpace(out) != "" {
		t.Fatalf("still staged:\n%s", out)
	}
}

func TestUntrackedPatch(t *testing.T) {
	g := gittest.New(t)
	g.Write("n.txt", "one\ntwo")
	r := open(t, g)
	st, _ := r.Status(context.Background())
	e, _ := find(st, "n.txt")
	patch, err := r.WorkDiff(context.Background(), e, false, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"+++ b/n.txt", "@@ -0,0 +1,2 @@", "+one", "+two", "No newline"} {
		if !strings.Contains(patch, want) {
			t.Errorf("patch misses %q:\n%s", want, patch)
		}
	}
}

func TestCommitAndAmend(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	r := open(t, g)
	ctx := context.Background()
	if err := r.Commit(ctx, "  ", false); err == nil {
		t.Error("empty message must fail")
	}
	if m, err := r.HeadMessage(ctx); err != nil || m != "" {
		t.Errorf("HeadMessage on empty repo = %q, %v", m, err)
	}
	r.Stage(ctx, "a.txt")
	if err := r.Commit(ctx, "first\n\nbody", false); err != nil {
		t.Fatal(err)
	}
	if m, _ := r.HeadMessage(ctx); m != "first\n\nbody" {
		t.Errorf("message = %q", m)
	}
	if err := r.Commit(ctx, "renamed", true); err != nil {
		t.Fatal(err)
	}
	cs, _ := r.Commits(ctx, 0, 10)
	if len(cs) != 1 || cs[0].Subject != "renamed" {
		t.Errorf("commits = %+v", cs)
	}
}

func TestStash(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("init")
	g.Write("a.txt", "changed\n")
	g.Write("u.txt", "u\n")
	r := open(t, g)
	ctx := context.Background()
	if err := r.StashPush(ctx, "my stash"); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(ctx)
	if len(st.Entries) != 0 {
		t.Fatalf("tree not clean: %+v", st.Entries)
	}
	list, err := r.Stashes(ctx)
	if err != nil || len(list) != 1 || !strings.Contains(list[0].Message, "my stash") || list[0].Ref != "stash@{0}" {
		t.Fatalf("stashes = %+v, %v", list, err)
	}
	patch, err := r.StashShow(ctx, list[0].Ref)
	if err != nil || !strings.Contains(patch, "+changed") {
		t.Fatalf("show = %q, %v", patch, err)
	}
	if err := r.StashApply(ctx, "stash@{0}"); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	if len(st.Entries) != 2 {
		t.Fatalf("after apply: %+v", st.Entries)
	}
	g.Git("checkout", "-q", "--", "a.txt")
	g.Git("clean", "-fq")
	if err := r.StashPop(ctx, "stash@{0}"); err != nil {
		t.Fatal(err)
	}
	if cs, _ := r.Commits(ctx, 0, 10); len(cs) != 1 {
		t.Errorf("stash commits must not appear in the history: %d", len(cs))
	}
	if list, _ := r.Stashes(ctx); len(list) != 0 {
		t.Fatalf("pop must remove the stash: %+v", list)
	}
	r.StashPush(ctx, "")
	if err := r.StashDrop(ctx, "stash@{0}"); err != nil {
		t.Fatal(err)
	}
}

func TestParseStatusRename(t *testing.T) {
	data := "# branch.head main\x00# branch.upstream origin/main\x00# branch.ab +2 -1\x00" +
		"2 R. N... 100644 100644 100644 aaaa bbbb R100 new.txt\x00old.txt\x00" +
		"u UU N... 100644 100644 100644 100644 a b c both.txt\x00? x y.txt\x00"
	st := parseStatus([]byte(data))
	if st.Branch != "main" || st.Upstream != "origin/main" || st.Ahead != 2 || st.Behind != 1 {
		t.Errorf("header: %+v", st)
	}
	if len(st.Entries) != 3 {
		t.Fatalf("entries: %+v", st.Entries)
	}
	if e := st.Entries[0]; e.Path != "new.txt" || e.OrigPath != "old.txt" || e.X != 'R' {
		t.Errorf("rename: %+v", e)
	}
	if e := st.Entries[1]; !e.Conflict || e.Path != "both.txt" {
		t.Errorf("conflict: %+v", e)
	}
	if e := st.Entries[2]; !e.Untracked || e.Path != "x y.txt" {
		t.Errorf("untracked: %+v", e)
	}
}
