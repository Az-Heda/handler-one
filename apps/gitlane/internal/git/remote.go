package git

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Remotes returns the names of the remotes.
func (r *Repo) Remotes(ctx context.Context) ([]string, error) {
	out, err := r.runner.Run(ctx, "remote")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			names = append(names, l)
		}
	}
	return names, nil
}

// Fetch downloads new commits from all remotes and removes deleted remote branches.
func (r *Repo) Fetch(ctx context.Context, onLine func(string)) error {
	_, err := r.runner.RunStream(ctx, onLine, "fetch", "--all", "--prune", "--progress")
	return err
}

// Pull modes.
const (
	PullFFOnly = "ff-only" // fast-forward only: never creates a commit, fails if the branches diverged
	PullMerge  = "merge"   // merge the upstream branch
	PullRebase = "rebase"  // replay the local commits on top of the upstream branch
)

// PullModes lists the valid pull modes. The first one is the default.
var PullModes = []string{PullFFOnly, PullMerge, PullRebase}

// PullArgs returns the arguments of git for a pull mode.
func PullArgs(mode string) ([]string, error) {
	switch mode {
	case PullFFOnly:
		return []string{"pull", "--ff-only", "--progress"}, nil
	case PullMerge:
		return []string{"pull", "--no-rebase", "--no-edit", "--progress"}, nil
	case PullRebase:
		return []string{"pull", "--rebase", "--progress"}, nil
	}
	return nil, fmt.Errorf("unknown pull mode %q", mode)
}

// Pull fetches the upstream branch and joins it into the current branch as the mode says.
// A merge or rebase that stops with conflicts returns *ConflictError.
func (r *Repo) Pull(ctx context.Context, mode string, onLine func(string)) error {
	args, err := PullArgs(mode)
	if err != nil {
		return err
	}
	rr := *r.runner
	rr.Env = []string{noEditor}
	_, err = rr.RunStream(ctx, onLine, args...)
	if err != nil {
		if op := r.InProgress(); op != "" {
			return &ConflictError{Op: op, Output: err.Error()}
		}
	}
	return err
}

// PushOptions describes a push.
type PushOptions struct {
	Remote      string // needed with SetUpstream
	Branch      string // needed with SetUpstream
	SetUpstream bool
	ForceLease  bool // use --force-with-lease
}

// PushArgs returns the arguments of git for the options.
func (o PushOptions) PushArgs() []string {
	args := []string{"push", "--progress"}
	if o.ForceLease {
		args = append(args, "--force-with-lease")
	}
	if o.SetUpstream {
		args = append(args, "-u", o.Remote, o.Branch)
	}
	return args
}

// Push sends the current branch to its remote.
func (r *Repo) Push(ctx context.Context, o PushOptions, onLine func(string)) error {
	if o.SetUpstream && (o.Remote == "" || o.Branch == "") {
		return errors.New("remote and branch are needed to set the upstream")
	}
	_, err := r.runner.RunStream(ctx, onLine, o.PushArgs()...)
	return err
}
