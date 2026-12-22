package git

import "time"

// Commit is one commit.
type Commit struct {
	Hash    string
	Parents []string
	Author  string
	Email   string
	Date    time.Time
	Subject string
	Body    string   // full message, only set by CommitDetail
	Refs    []string // decorations such as "HEAD -> main", "origin/main", "tag: v1"
}

// ShortHash returns the first 7 characters of the hash.
func (c Commit) ShortHash() string {
	if len(c.Hash) > 7 {
		return c.Hash[:7]
	}
	return c.Hash
}

// RefKind is the type of a reference.
type RefKind int

const (
	RefLocal RefKind = iota
	RefRemote
	RefTag
)

// Ref is a branch or a tag.
type Ref struct {
	Name   string // short name, for example "main", "origin/main", "v1.0"
	Hash   string // hash of the commit
	Kind   RefKind
	IsHead bool // the current branch

	Upstream string // for a local branch: the tracked branch, for example "origin/main"
	Ahead    int    // commits that the upstream does not have
	Behind   int    // commits that the upstream has and this branch does not have
}

// DiffOptions changes how git makes a diff.
type DiffOptions struct {
	IgnoreSpace bool // ignore all white space (git diff -w)
}

func (o DiffOptions) args() []string {
	if o.IgnoreSpace {
		return []string{"-w"}
	}
	return nil
}

// FullName returns the full name of the reference, for example "refs/heads/main".
func (r Ref) FullName() string {
	switch r.Kind {
	case RefRemote:
		return "refs/remotes/" + r.Name
	case RefTag:
		return "refs/tags/" + r.Name
	}
	return "refs/heads/" + r.Name
}

// FileChange is one changed file of a commit.
type FileChange struct {
	Status  string // A, M, D, R, C, T
	Path    string
	OldPath string // only for R and C
}
