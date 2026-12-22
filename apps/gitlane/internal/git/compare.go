package git

import (
	"context"
	"fmt"
	"strings"
)

// RefFilter limits which references the commit list follows. The zero value follows all
// references (except the stash). With a filter, HEAD is always followed, unless Only is set.
type RefFilter struct {
	HideLocal, HideRemote, HideTags bool
	Hidden                          []string // full names of single references to hide, for example refs/heads/old
	Only                            string   // full name of the only reference to follow
}

// Active reports whether the filter hides anything.
func (f RefFilter) Active() bool {
	return f.HideLocal || f.HideRemote || f.HideTags || len(f.Hidden) > 0 || f.Only != ""
}

// IsHidden reports whether the filter hides the reference. HEAD's branch stays visible through HEAD.
func (f RefFilter) IsHidden(r Ref) bool {
	if f.Only != "" {
		return r.FullName() != f.Only
	}
	switch {
	case r.Kind == RefLocal && f.HideLocal, r.Kind == RefRemote && f.HideRemote, r.Kind == RefTag && f.HideTags:
		return true
	}
	for _, h := range f.Hidden {
		if h == r.FullName() {
			return true
		}
	}
	return false
}

// revArgs returns the revision arguments of git log. The result is empty if nothing is left to follow.
func (f RefFilter) revArgs(withHead bool) []string {
	if !f.Active() {
		return []string{"--exclude=refs/stash", "--all"}
	}
	if f.Only != "" {
		return []string{f.Only}
	}
	var args []string
	for _, k := range []struct {
		hide        bool
		prefix, opt string
	}{
		{f.HideLocal, "refs/heads/", "--branches"},
		{f.HideRemote, "refs/remotes/", "--remotes"},
		{f.HideTags, "refs/tags/", "--tags"},
	} {
		if k.hide {
			continue
		}
		for _, h := range f.Hidden {
			// Patterns for --branches, --remotes and --tags do not start with refs/<kind>/.
			if rest, ok := strings.CutPrefix(h, k.prefix); ok {
				args = append(args, "--exclude="+rest)
			}
		}
		args = append(args, k.opt)
	}
	if withHead {
		args = append(args, "HEAD")
	}
	return args
}

// ResolveCommit returns the full hash of the commit that rev names (a branch, a tag, a hash, HEAD, @{u}).
func (r *Repo) ResolveCommit(ctx context.Context, rev string) (string, error) {
	if strings.TrimSpace(rev) == "" || strings.HasPrefix(rev, "-") {
		return "", fmt.Errorf("%q is not a revision", rev)
	}
	return r.revParse(ctx, rev+"^{commit}")
}

// Comparison is the result of comparing two revisions.
type Comparison struct {
	Ahead     []Commit // reachable from "to", not from "from"
	Behind    []Commit // reachable from "from", not from "to"
	MergeBase string   // "" when the histories are unrelated
	Stat      string   // summary of the diff from "from" to "to"
	Truncated bool     // a list was cut at the limit
}

// Compare lists the commits that differ between two revisions, at most limit for each side.
func (r *Repo) Compare(ctx context.Context, from, to string, limit int) (Comparison, error) {
	var c Comparison
	side := func(rng string) ([]Commit, bool, error) {
		out, err := r.runner.Run(ctx, "log", "--topo-order", "-z", "--no-color", "--format="+logFormat, "--decorate=short",
			fmt.Sprintf("--max-count=%d", limit+1), rng, "--")
		if err != nil {
			return nil, false, err
		}
		cs, err := parseCommits(out)
		if err != nil {
			return nil, false, err
		}
		if len(cs) > limit {
			return cs[:limit], true, nil
		}
		return cs, false, nil
	}
	var cut bool
	var err error
	if c.Ahead, cut, err = side(from + ".." + to); err != nil {
		return c, err
	}
	c.Truncated = cut
	if c.Behind, cut, err = side(to + ".." + from); err != nil {
		return c, err
	}
	c.Truncated = c.Truncated || cut
	if out, err := r.runner.Run(ctx, "merge-base", from, to); err == nil {
		c.MergeBase = strings.TrimSpace(string(out))
	}
	out, err := r.runner.Run(ctx, "diff", "--shortstat", "--no-color", "--no-ext-diff", from, to, "--")
	if err != nil {
		return c, err
	}
	c.Stat = strings.TrimSpace(string(out))
	return c, nil
}

// DiffRange returns the patch from one revision to another (git diff from to).
func (r *Repo) DiffRange(ctx context.Context, from, to string, o DiffOptions) (string, error) {
	args := append([]string{"diff", "-p", "--no-color", "--no-ext-diff", "-M"}, o.args()...)
	out, err := r.runner.Run(ctx, append(args, from, to, "--")...)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(out), "\r\n", "\n"), nil
}
