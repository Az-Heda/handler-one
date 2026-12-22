package git

import (
	"context"
	"path/filepath"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

func TestOpenFindsRootFromSubdirectory(t *testing.T) {
	r := gittest.New(t)
	r.Write("sub/a.txt", "a")
	r.Commit("first")
	repo, err := Open(context.Background(), filepath.Join(r.Dir, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(r.Dir)
	got, _ := filepath.EvalSymlinks(repo.Root())
	if got != want {
		t.Fatalf("root = %q, want %q", got, want)
	}
}

func TestOpenNotRepo(t *testing.T) {
	_, err := Open(context.Background(), t.TempDir())
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotRepo(err) {
		t.Fatalf("IsNotRepo = false for %v", err)
	}
}
