package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ConflictError means an operation stopped because of conflicts.
// The repository stays in the state of that operation (see Repo.InProgress).
type ConflictError struct {
	Op     string // merge, cherry-pick or revert
	Output string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("%s stopped because of conflicts:\n%s", e.Op, e.Output)
}

// InProgress returns "merge", "cherry-pick", "revert" or "rebase" when such an operation waits for the user.
// It returns "" otherwise. It reads files only and starts no process.
func (r *Repo) InProgress() string {
	exists := func(name string) bool {
		_, err := os.Stat(filepath.Join(r.gitDir, name))
		return err == nil
	}
	switch {
	case exists("rebase-merge"), exists("rebase-apply"):
		return "rebase"
	case exists("MERGE_HEAD"):
		return "merge"
	case exists("CHERRY_PICK_HEAD"):
		return "cherry-pick"
	case exists("REVERT_HEAD"):
		return "revert"
	}
	return ""
}

// MergeMessage returns the prepared message of a merge, cherry-pick or revert. Comment lines are removed.
func (r *Repo) MergeMessage() string {
	data, err := os.ReadFile(filepath.Join(r.gitDir, "MERGE_MSG"))
	if err != nil {
		return ""
	}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (r *Repo) localBranchExists(ctx context.Context, name string) bool {
	_, err := r.runner.Run(ctx, "show-ref", "--verify", "--quiet", "refs/heads/"+name)
	return err == nil
}

// splitRemote splits "origin/feature/x" into "origin" and "feature/x".
func splitRemote(name string) (remote, branch string) {
	remote, branch, _ = strings.Cut(name, "/")
	return remote, branch
}

// Checkout switches to a branch. For a remote branch it creates a local tracking branch.
// For a tag it detaches HEAD.
func (r *Repo) Checkout(ctx context.Context, ref Ref) error {
	var err error
	switch ref.Kind {
	case RefLocal:
		_, err = r.runner.Run(ctx, "switch", ref.Name)
	case RefRemote:
		_, branch := splitRemote(ref.Name)
		if r.localBranchExists(ctx, branch) {
			_, err = r.runner.Run(ctx, "switch", branch)
		} else {
			_, err = r.runner.Run(ctx, "switch", "--track", ref.Name)
		}
	default:
		_, err = r.runner.Run(ctx, "switch", "--detach", "refs/tags/"+ref.Name)
	}
	return err
}

// CheckoutCommit detaches HEAD at a commit.
func (r *Repo) CheckoutCommit(ctx context.Context, hash string) error {
	_, err := r.runner.Run(ctx, "switch", "--detach", hash)
	return err
}

// CreateBranch creates a branch at start. With checkout, it switches to the new branch.
func (r *Repo) CreateBranch(ctx context.Context, name, start string, checkout bool) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("branch name is empty")
	}
	var err error
	if checkout {
		_, err = r.runner.Run(ctx, "switch", "-c", name, start)
	} else {
		_, err = r.runner.Run(ctx, "branch", name, start)
	}
	return err
}

// RenameBranch renames a local branch.
func (r *Repo) RenameBranch(ctx context.Context, oldName, newName string) error {
	if strings.TrimSpace(newName) == "" {
		return errors.New("branch name is empty")
	}
	_, err := r.runner.Run(ctx, "branch", "-m", oldName, newName)
	return err
}

// DeleteBranch deletes a local branch. Without force, git refuses to delete a branch that is not merged.
func (r *Repo) DeleteBranch(ctx context.Context, name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := r.runner.Run(ctx, "branch", flag, name)
	return err
}

// IsNotMerged reports whether err means that git refused to delete an unmerged branch.
func IsNotMerged(err error) bool {
	var ge *Error
	return errors.As(err, &ge) && strings.Contains(ge.Stderr+ge.Stdout, "not fully merged")
}

// DeleteRemoteBranch deletes a branch on the remote server. ref has the form "origin/feature".
func (r *Repo) DeleteRemoteBranch(ctx context.Context, ref string, onLine func(string)) error {
	remote, branch := splitRemote(ref)
	_, err := r.runner.RunStream(ctx, onLine, "push", "--progress", remote, "--delete", branch)
	return err
}

// SetUpstream sets the upstream branch of the current branch, for example "origin/main".
func (r *Repo) SetUpstream(ctx context.Context, upstream string) error {
	_, err := r.runner.Run(ctx, "branch", "--set-upstream-to="+upstream)
	return err
}

// CreateTag creates a lightweight tag at a commit.
func (r *Repo) CreateTag(ctx context.Context, name, hash string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("tag name is empty")
	}
	_, err := r.runner.Run(ctx, "tag", name, hash)
	return err
}

// DeleteTag deletes a local tag.
func (r *Repo) DeleteTag(ctx context.Context, name string) error {
	_, err := r.runner.Run(ctx, "tag", "-d", name)
	return err
}

// conflictOr converts an error to a ConflictError when the operation waits for the user.
func (r *Repo) conflictOr(op string, err error) error {
	if err == nil {
		return nil
	}
	if r.InProgress() == op {
		return &ConflictError{Op: op, Output: err.Error()}
	}
	return err
}

// Merge merges a branch or commit into the current branch.
func (r *Repo) Merge(ctx context.Context, ref string) error {
	_, err := r.runner.Run(ctx, "merge", "--no-edit", ref)
	return r.conflictOr("merge", err)
}

// CherryPick applies a commit to the current branch. For a merge commit, mainline is the parent number (usually 1).
func (r *Repo) CherryPick(ctx context.Context, hash string, mainline int) error {
	args := []string{"cherry-pick"}
	if mainline > 0 {
		args = append(args, "-m", fmt.Sprint(mainline))
	}
	_, err := r.runner.Run(ctx, append(args, hash)...)
	return r.conflictOr("cherry-pick", err)
}

// Revert creates a commit that undoes a commit.
func (r *Repo) Revert(ctx context.Context, hash string, mainline int) error {
	args := []string{"revert", "--no-edit"}
	if mainline > 0 {
		args = append(args, "-m", fmt.Sprint(mainline))
	}
	_, err := r.runner.Run(ctx, append(args, hash)...)
	return r.conflictOr("revert", err)
}

// Abort stops the merge, cherry-pick or revert that waits for the user.
func (r *Repo) Abort(ctx context.Context) error {
	op := r.InProgress()
	if op == "" {
		return errors.New("nothing to abort")
	}
	_, err := r.runner.Run(ctx, op, "--abort")
	return err
}
