package ui

import "handler-one/apps/gitlane/internal/git"

type commitsMsg struct {
	gen     int
	skip    int
	limit   int
	commits []git.Commit
	err     error
}

type refsMsg struct {
	refs    []git.Ref
	remotes []string
	err     error
}

type detailMsg struct {
	hash   string
	commit git.Commit
	files  []git.FileChange
	err    error
}

type diffMsg struct {
	key  string
	text string
	err  error
}

// selectTimerMsg fires after a short delay. It loads the selected commit if the user stopped moving.
type selectTimerMsg struct{ seq int }

// progressMsg carries one progress line of a remote operation.
type progressMsg struct {
	id   int
	line string
}

// progressDoneMsg ends a remote operation.
type progressDoneMsg struct {
	id    int
	label string
	err   error
}
