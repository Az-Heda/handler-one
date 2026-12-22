package git

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

const refsFormat = "%(refname)%1f%(objectname)%1f%(HEAD)%1f%(*objectname)%1f%(upstream:short)%1f%(upstream:track)"

// Commits returns up to limit commits of all references, starting after skip commits.
func (r *Repo) Commits(ctx context.Context, skip, limit int) ([]Commit, error) {
	return r.FilteredCommits(ctx, RefFilter{}, skip, limit)
}

// FilteredCommits is like Commits, but it follows only the references that the filter allows.
func (r *Repo) FilteredCommits(ctx context.Context, f RefFilter, skip, limit int) ([]Commit, error) {
	withHead := f.Active() && f.Only == "" && r.hasHead(ctx)
	revs := f.revArgs(withHead)
	if len(revs) == 0 {
		return nil, nil
	}
	args := []string{"log", "--topo-order", "-z", "--no-color", "--format=" + logFormat, "--decorate=short",
		fmt.Sprintf("--skip=%d", skip), fmt.Sprintf("--max-count=%d", limit)}
	args = append(args, revs...)
	if f.Only != "" {
		args = append(args, "--")
	}
	out, err := r.runner.Run(ctx, args...)
	if err != nil {
		return nil, err
	}
	return parseCommits(out)
}

// CommitDetail returns one commit with its full message.
func (r *Repo) CommitDetail(ctx context.Context, hash string) (Commit, error) {
	out, err := r.runner.Run(ctx, "log", "-1", "-z", "--no-color", "--decorate=short",
		"--format="+detailFormat, hash)
	if err != nil {
		return Commit{}, err
	}
	cs, err := parseCommits(out)
	if err != nil {
		return Commit{}, err
	}
	if len(cs) == 0 {
		return Commit{}, fmt.Errorf("commit %s not found", hash)
	}
	return cs[0], nil
}

// Refs returns local branches, remote branches and tags.
func (r *Repo) Refs(ctx context.Context) ([]Ref, error) {
	out, err := r.runner.Run(ctx, "for-each-ref", "--format="+refsFormat,
		"refs/heads", "refs/remotes", "refs/tags")
	if err != nil {
		return nil, err
	}
	refs := parseRefs(out)
	sort.SliceStable(refs, func(i, j int) bool {
		if refs[i].Kind != refs[j].Kind {
			return refs[i].Kind < refs[j].Kind
		}
		if refs[i].IsHead != refs[j].IsHead {
			return refs[i].IsHead
		}
		return strings.ToLower(refs[i].Name) < strings.ToLower(refs[j].Name)
	})
	return refs, nil
}

// diffTreeArgs builds the diff-tree arguments for one commit.
// For a merge, it compares with the first parent. A root commit uses --root.
func (r *Repo) diffTreeArgs(ctx context.Context, hash string, extra ...string) ([]string, error) {
	out, err := r.runner.Run(ctx, "rev-list", "--parents", "-n", "1", hash)
	if err != nil {
		return nil, err
	}
	f := strings.Fields(string(out))
	args := []string{"diff-tree", "-r", "--no-commit-id"}
	args = append(args, extra...)
	if len(f) < 2 {
		return append(args, "--root", hash), nil
	}
	return append(args, f[1], hash), nil
}

// CommitFiles returns the files changed by a commit. For a merge it compares with the first parent.
func (r *Repo) CommitFiles(ctx context.Context, hash string) ([]FileChange, error) {
	args, err := r.diffTreeArgs(ctx, hash, "--name-status", "-z", "-M")
	if err != nil {
		return nil, err
	}
	out, err := r.runner.Run(ctx, args...)
	if err != nil {
		return nil, err
	}
	return parseNameStatus(out), nil
}

// Diff returns the patch of a commit. If paths is empty, it returns the patch of all files.
func (r *Repo) Diff(ctx context.Context, hash string, o DiffOptions, paths ...string) (string, error) {
	args, err := r.diffTreeArgs(ctx, hash, append([]string{"-p", "--no-color", "-M"}, o.args()...)...)
	if err != nil {
		return "", err
	}
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	out, err := r.runner.Run(ctx, args...)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(out), "\r\n", "\n"), nil
}
