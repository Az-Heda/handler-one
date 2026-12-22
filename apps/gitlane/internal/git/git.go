// Package git reads a Git repository through the git executable.
package git

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// Client is the interface that the UI uses. Tests use a fake.
type Client interface {
	// Root returns the absolute path of the working tree.
	Root() string
	// Commits returns up to limit commits of all references, after skip commits.
	Commits(ctx context.Context, skip, limit int) ([]Commit, error)
	// CommitDetail returns one commit with its full message.
	CommitDetail(ctx context.Context, hash string) (Commit, error)
	// Refs returns branches and tags.
	Refs(ctx context.Context) ([]Ref, error)
	// CommitFiles returns the files changed by a commit.
	CommitFiles(ctx context.Context, hash string) ([]FileChange, error)
	// Diff returns the patch of a commit, limited to paths if given.
	Diff(ctx context.Context, hash string, o DiffOptions, paths ...string) (string, error)

	// Status returns the state of the working tree.
	Status(ctx context.Context) (Status, error)
	// WorkDiff returns the patch of one changed path (staged or not).
	WorkDiff(ctx context.Context, e StatusEntry, staged bool, o DiffOptions) (string, error)
	Stage(ctx context.Context, paths ...string) error
	Unstage(ctx context.Context, paths ...string) error
	StageAll(ctx context.Context) error
	UnstageAll(ctx context.Context) error
	// Discard removes the unstaged changes of one path. It cannot be undone.
	Discard(ctx context.Context, e StatusEntry) error
	// ApplyPatch applies a patch to the index (reverse removes it).
	ApplyPatch(ctx context.Context, patch string, reverse bool) error
	Commit(ctx context.Context, message string, amend bool) error
	HeadMessage(ctx context.Context) (string, error)
	Stashes(ctx context.Context) ([]Stash, error)
	StashPush(ctx context.Context, message string) error
	StashApply(ctx context.Context, ref string) error
	StashPop(ctx context.Context, ref string) error
	StashDrop(ctx context.Context, ref string) error
	StashShow(ctx context.Context, ref string) (string, error)

	// Branches, tags, merge.
	Checkout(ctx context.Context, ref Ref) error
	CheckoutCommit(ctx context.Context, hash string) error
	CreateBranch(ctx context.Context, name, start string, checkout bool) error
	RenameBranch(ctx context.Context, oldName, newName string) error
	DeleteBranch(ctx context.Context, name string, force bool) error
	DeleteRemoteBranch(ctx context.Context, ref string, onLine func(string)) error
	SetUpstream(ctx context.Context, upstream string) error
	CreateTag(ctx context.Context, name, hash string) error
	DeleteTag(ctx context.Context, name string) error
	Merge(ctx context.Context, ref string) error
	CherryPick(ctx context.Context, hash string, mainline int) error
	Revert(ctx context.Context, hash string, mainline int) error
	// Abort stops the merge, cherry-pick or revert that waits for the user.
	Abort(ctx context.Context) error
	// InProgress returns the operation that waits for the user, or "".
	InProgress() string
	// MergeMessage returns the prepared message of the operation in progress.
	MergeMessage() string

	// Rebase, reset, history tools.
	Rebase(ctx context.Context, onto string) error
	RebaseTodo(ctx context.Context, base string) ([]TodoItem, error)
	InteractiveRebase(ctx context.Context, base string, items []TodoItem) error
	// Continue continues the operation in progress after the conflicts are resolved.
	Continue(ctx context.Context) error
	// Skip skips the current commit of a rebase, cherry-pick or revert.
	Skip(ctx context.Context) error
	Reset(ctx context.Context, target, mode string) error
	// FilteredCommits is Commits, but it follows only the references that the filter allows.
	FilteredCommits(ctx context.Context, f RefFilter, skip, limit int) ([]Commit, error)
	// ResolveCommit returns the full hash of the commit that a revision names.
	ResolveCommit(ctx context.Context, rev string) (string, error)
	// Compare lists the commits that differ between two revisions.
	Compare(ctx context.Context, from, to string, limit int) (Comparison, error)
	// DiffRange returns the patch from one revision to another.
	DiffRange(ctx context.Context, from, to string, o DiffOptions) (string, error)
	// CommitMessage returns the full message of a commit.
	CommitMessage(ctx context.Context, hash string) (string, error)
	// Reword changes the message of a commit on the current branch. It keeps all file changes.
	Reword(ctx context.Context, hash, message string) error
	// PlanUndo finds what "undo" would do, from the reflog. It changes nothing.
	PlanUndo(ctx context.Context) (UndoPlan, error)
	// Undo runs a plan from PlanUndo. It fails if the reflog changed since the plan.
	Undo(ctx context.Context, plan UndoPlan) error
	Reflog(ctx context.Context, limit int) ([]ReflogEntry, error)
	FileLog(ctx context.Context, path string, limit int) ([]Commit, error)
	Blame(ctx context.Context, rev, path string) ([]BlameLine, error)
	Search(ctx context.Context, kind SearchKind, text string, limit int) ([]Commit, error)
	Submodules(ctx context.Context) ([]Submodule, error)
	// ReadConflicts parses the conflicts of a file in the working tree.
	ReadConflicts(path string) ([]Segment, error)
	// ResolveFile writes the resolved text of a file and stages it.
	ResolveFile(ctx context.Context, path, content string) error
	// ResolveWhole takes a whole file from "ours" or "theirs" and stages it.
	ResolveWhole(ctx context.Context, path, side string) error

	// Remotes. onLine receives the progress lines.
	Remotes(ctx context.Context) ([]string, error)
	Fetch(ctx context.Context, onLine func(string)) error
	Pull(ctx context.Context, mode string, onLine func(string)) error
	Push(ctx context.Context, o PushOptions, onLine func(string)) error
}

// Repo is the Client that runs the git executable.
type Repo struct {
	root   string
	gitDir string
	runner *Runner
}

// Open finds the repository that contains path.
func Open(ctx context.Context, path string) (*Repo, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	out, err := NewRunner(abs).Run(ctx, "rev-parse", "--show-toplevel", "--absolute-git-dir")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), "\n")
	if len(lines) < 2 {
		return nil, fmt.Errorf("git rev-parse: unexpected output %q", out)
	}
	root := filepath.FromSlash(strings.TrimSpace(lines[0]))
	gitDir := filepath.FromSlash(strings.TrimSpace(lines[1]))
	return &Repo{root: root, gitDir: gitDir, runner: NewRunner(root)}, nil
}

// Root returns the absolute path of the working tree.
func (r *Repo) Root() string { return r.root }

var _ Client = (*Repo)(nil)
