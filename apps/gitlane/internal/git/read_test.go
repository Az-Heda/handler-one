package git

import (
	"context"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

func newHistory(t *testing.T) (*Repo, *gittest.Repo) {
	t.Helper()
	g := gittest.New(t)
	g.Write("a.txt", "one\n")
	g.Commit("first commit")
	g.Git("tag", "v1")
	g.Git("checkout", "-q", "-b", "feature")
	g.Write("b.txt", "two\n")
	g.Commit("add b\n\nlong body line")
	g.Git("checkout", "-q", "main")
	g.Write("a.txt", "one\nthree\n")
	g.Commit("change a")
	g.Git("merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	repo, err := Open(context.Background(), g.Dir)
	if err != nil {
		t.Fatal(err)
	}
	return repo, g
}

func TestCommitsPaging(t *testing.T) {
	repo, _ := newHistory(t)
	ctx := context.Background()
	all, err := repo.Commits(ctx, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 {
		t.Fatalf("got %d commits, want 4", len(all))
	}
	if all[0].Subject != "merge feature" || len(all[0].Parents) != 2 {
		t.Errorf("unexpected head commit: %+v", all[0])
	}
	page, err := repo.Commits(ctx, 2, 1)
	if err != nil || len(page) != 1 || page[0].Hash != all[2].Hash {
		t.Errorf("paging failed: %v %v", page, err)
	}
	if all[0].Author != "Test User" || all[0].Date.IsZero() {
		t.Errorf("author/date not parsed: %+v", all[0])
	}
}

func TestCommitsEmptyRepo(t *testing.T) {
	g := gittest.New(t)
	repo, err := Open(context.Background(), g.Dir)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := repo.Commits(context.Background(), 0, 10)
	if err != nil || len(cs) != 0 {
		t.Fatalf("got %v, %v", cs, err)
	}
}

func TestCommitDetailBody(t *testing.T) {
	repo, _ := newHistory(t)
	cs, _ := repo.Commits(context.Background(), 0, 100)
	var feature Commit
	for _, c := range cs {
		if c.Subject == "add b" {
			feature = c
		}
	}
	d, err := repo.CommitDetail(context.Background(), feature.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.Body, "long body line") {
		t.Errorf("body = %q", d.Body)
	}
}

func TestRefs(t *testing.T) {
	repo, _ := newHistory(t)
	refs, err := repo.Refs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range refs {
		names = append(names, r.Name)
	}
	got := strings.Join(names, ",")
	if got != "main,feature,v1" {
		t.Fatalf("refs = %s", got)
	}
	if !refs[0].IsHead || refs[2].Kind != RefTag {
		t.Errorf("unexpected refs: %+v", refs)
	}
}

func TestCommitFilesAndDiff(t *testing.T) {
	repo, _ := newHistory(t)
	ctx := context.Background()
	cs, _ := repo.Commits(ctx, 0, 100)

	// Root commit.
	root := cs[len(cs)-1]
	files, err := repo.CommitFiles(ctx, root.Hash)
	if err != nil || len(files) != 1 || files[0].Status != "A" || files[0].Path != "a.txt" {
		t.Fatalf("root files = %+v, %v", files, err)
	}

	// Merge commit: first-parent diff adds b.txt.
	files, err = repo.CommitFiles(ctx, cs[0].Hash)
	if err != nil || len(files) != 1 || files[0].Path != "b.txt" {
		t.Fatalf("merge files = %+v, %v", files, err)
	}
	d, err := repo.Diff(ctx, cs[0].Hash, DiffOptions{}, "b.txt")
	if err != nil || !strings.Contains(d, "+two") {
		t.Fatalf("diff = %q, %v", d, err)
	}
}

func TestRenameStatus(t *testing.T) {
	g := gittest.New(t)
	g.Write("old.txt", strings.Repeat("line\n", 20))
	g.Commit("add")
	g.Git("mv", "old.txt", "new.txt")
	g.Commit("rename")
	repo, _ := Open(context.Background(), g.Dir)
	cs, _ := repo.Commits(context.Background(), 0, 1)
	files, err := repo.CommitFiles(context.Background(), cs[0].Hash)
	if err != nil || len(files) != 1 || files[0].Status != "R" || files[0].OldPath != "old.txt" || files[0].Path != "new.txt" {
		t.Fatalf("files = %+v, %v", files, err)
	}
}
