package git

import "time"

// StatusEntry is one changed path of the working tree.
type StatusEntry struct {
	Path      string
	OrigPath  string // for renames
	X, Y      byte   // status in the index (X) and in the working tree (Y); '.' means no change
	Untracked bool
	Conflict  bool
}

// IsStaged reports whether the index has a change for this path.
func (e StatusEntry) IsStaged() bool { return !e.Untracked && !e.Conflict && e.X != '.' }

// IsUnstaged reports whether the working tree has a change that is not staged.
func (e StatusEntry) IsUnstaged() bool { return e.Untracked || e.Conflict || e.Y != '.' }

// Code returns the letter to show in the staged or unstaged list.
func (e StatusEntry) Code(staged bool) string {
	switch {
	case e.Conflict:
		return "U"
	case e.Untracked:
		return "?"
	case staged:
		return string(e.X)
	}
	return string(e.Y)
}

// Status is the state of the working tree.
type Status struct {
	Branch   string // "" when detached
	Detached bool
	Upstream string
	Ahead    int
	Behind   int
	Entries  []StatusEntry

	// InProgress is "merge", "cherry-pick", "revert", "rebase" or "".
	InProgress string
}

// Stash is one entry of the stash list.
type Stash struct {
	Ref     string // for example stash@{0}
	Hash    string
	Date    time.Time
	Message string
}
