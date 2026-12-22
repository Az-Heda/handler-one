package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/git"
)

const remoteTimeout = 10 * time.Minute

func waitMsg(ch chan tea.Msg) tea.Cmd { return func() tea.Msg { return <-ch } }

// startRemote runs a long operation and shows its progress in a dialog.
func (a *App) startRemote(label string, run func(ctx context.Context, onLine func(string)) error) tea.Cmd {
	a.opSeq++
	id := a.opSeq
	ch := make(chan tea.Msg, 128)
	ctx, cancel := context.WithTimeout(context.Background(), remoteTimeout)
	a.modal = &modal{kind: modalProgress, title: label, id: id, ch: ch, cancel: cancel}
	go func() {
		defer cancel()
		err := run(ctx, func(line string) {
			select {
			case ch <- progressMsg{id: id, line: line}:
			default: // drop progress lines if the UI is slow
			}
		})
		ch <- progressDoneMsg{id: id, label: label, err: err}
	}()
	return waitMsg(ch)
}

func (a *App) onProgressDone(msg progressDoneMsg) tea.Cmd {
	if m := a.modal; m != nil && m.kind == modalProgress && m.id == msg.id {
		a.modal = nil
	}
	switch {
	case msg.err == nil:
		a.status = msg.label + ": done"
	case strings.Contains(msg.err.Error(), "context canceled"):
		a.status = msg.label + ": canceled"
	default:
		a.modal = errorModal(msg.label, msg.err)
	}
	return tea.Batch(a.refreshWork(), a.reload())
}

// headRef returns the current branch.
func (a *App) headRef() (git.Ref, bool) {
	for _, r := range a.refs {
		if r.Kind == git.RefLocal && r.IsHead {
			return r, true
		}
	}
	return git.Ref{}, false
}

func (a *App) selectedRef() (git.Ref, bool) {
	if a.focus != paneRefs || len(a.refs) == 0 {
		return git.Ref{}, false
	}
	return a.refs[min(a.refsList.cursor, len(a.refs)-1)], true
}

func (a *App) selectedCommit() (git.Commit, bool) {
	if a.focus != paneCommits || len(a.commits) == 0 {
		return git.Commit{}, false
	}
	return a.commits[min(a.commitsList.cursor, len(a.commits)-1)], true
}

func (a *App) selectedFile() (git.FileChange, bool) {
	if a.focus != paneFiles || len(a.files) == 0 || a.detailHash == "" {
		return git.FileChange{}, false
	}
	return a.files[min(a.filesList.cursor, len(a.files)-1)], true
}

func (a *App) currentName() string {
	if h, ok := a.headRef(); ok {
		return h.Name
	}
	return "HEAD"
}

// onGlobalKey handles remote operations. They work in both views.
func (a *App) onGlobalKey(k string) (tea.Cmd, bool) {
	switch {
	case a.keys.Fetch.Matches(k):
		return a.startRemote("fetch", func(ctx context.Context, f func(string)) error { return a.repo.Fetch(ctx, f) }), true
	case a.keys.Pull.Matches(k):
		return a.pull(), true
	case a.keys.Undo.Matches(k):
		return a.undo(), true
	case a.keys.IgnoreSpace.Matches(k):
		return a.toggleIgnoreSpace(), true
	case a.keys.Jump.Matches(k):
		a.openJumpDialog()
		return nil, true
	case a.keys.Filter.Matches(k):
		a.openFilterDialog()
		return nil, true
	case a.keys.Push.Matches(k):
		return a.push(false), true
	case a.keys.ForcePush.Matches(k):
		return a.push(true), true
	case a.keys.Abort.Matches(k):
		return a.abort(), true
	case a.keys.Continue.Matches(k):
		return a.continueOp(), true
	case a.keys.Skip.Matches(k):
		return a.skipOp(), true
	case a.keys.Settings.Matches(k):
		return a.openSettings(), true
	case a.keys.Projects.Matches(k):
		return a.openProjects(), true
	case a.keys.Layouts.Matches(k):
		return a.openLayouts(), true
	case a.keys.CommandLine.Matches(k):
		a.openCommandLine()
		return nil, true
	case a.keys.Palette.Matches(k):
		a.openPalette()
		return nil, true
	case a.keys.Search.Matches(k):
		a.openSearchDialog()
		return nil, true
	case a.keys.Reflog.Matches(k):
		return a.openReflog(), true
	case a.keys.Submodules.Matches(k):
		return a.openSubmodules(), true
	case a.keys.SideBySide.Matches(k):
		a.sbs = !a.sbs
		a.renderDiff()
		if a.mode == modeChanges {
			a.status = "Side-by-side applies to the history diff. The changes view keeps the unified diff for hunk staging."
		}
		return nil, true
	}
	return nil, false
}

func (a *App) continueOp() tea.Cmd {
	op := a.repo.InProgress()
	if op == "" {
		a.status = "Nothing to continue."
		return nil
	}
	return a.runOp("continue "+op, true, func(ctx context.Context) error { return a.repo.Continue(ctx) })
}

func (a *App) skipOp() tea.Cmd {
	op := a.repo.InProgress()
	if op != "rebase" && op != "cherry-pick" && op != "revert" {
		a.status = "Nothing to skip."
		return nil
	}
	a.modal = newConfirm("Skip commit", "Skip the current commit of the "+op+"? Its changes are dropped.", func() tea.Cmd {
		return a.runOp("skip", true, func(ctx context.Context) error { return a.repo.Skip(ctx) })
	})
	return nil
}

func (a *App) pull() tea.Cmd {
	h, ok := a.headRef()
	switch {
	case !ok:
		a.status = "HEAD is detached: switch to a branch first."
	case h.Upstream == "":
		a.status = "No upstream branch. Push first (P) or select a remote branch and press u."
	default:
		return a.startPull(h)
	}
	return nil
}

// startPull pulls with the mode of the settings. A rebase of local commits asks first.
func (a *App) startPull(h git.Ref) tea.Cmd {
	mode := a.cfg.Git.PullMode
	args, err := git.PullArgs(mode)
	if err != nil {
		a.modal = newMessage("Pull", err.Error()+"\nChange git.pull_mode in the settings.")
		return nil
	}
	label := "pull"
	if mode != git.PullFFOnly {
		label += " (" + mode + ")"
	}
	start := func() tea.Cmd {
		return a.startRemote(label, func(ctx context.Context, f func(string)) error { return a.repo.Pull(ctx, mode, f) })
	}
	if mode == git.PullRebase && h.Ahead > 0 {
		a.modal = newConfirm("Pull with rebase", fmt.Sprintf("Run: git %s\n\nThe %d local commit(s) of %s are replayed and get new hashes.", strings.Join(args, " "), h.Ahead, h.Name), start)
		return nil
	}
	return start()
}

func (a *App) push(force bool) tea.Cmd {
	h, ok := a.headRef()
	if !ok {
		a.status = "HEAD is detached: switch to a branch first."
		return nil
	}
	start := func(o git.PushOptions) tea.Cmd {
		label := "push"
		if o.ForceLease {
			label = "force push"
		}
		return a.startRemote(label, func(ctx context.Context, f func(string)) error { return a.repo.Push(ctx, o, f) })
	}
	ask := func(o git.PushOptions) tea.Cmd {
		if !o.ForceLease {
			return start(o)
		}
		a.modal = newConfirm("Force push", "Run: git "+strings.Join(o.PushArgs(), " ")+"\n\nThe remote branch is overwritten, unless somebody else pushed after your last fetch.", func() tea.Cmd { return start(o) })
		return nil
	}
	if h.Upstream != "" {
		return ask(git.PushOptions{ForceLease: force})
	}
	if len(a.remotes) == 0 {
		a.modal = newMessage("No remote", "This repository has no remote.\nAdd one in a terminal:\n\ngit remote add origin <url>")
		return nil
	}
	remote := a.remotes[0]
	for _, r := range a.remotes {
		if r == "origin" {
			remote = r
		}
	}
	a.modal = newInput("Push "+h.Name, "The branch has no upstream. Remote to push to and track:", remote, func(r string) tea.Cmd {
		if r == "" {
			return nil
		}
		return ask(git.PushOptions{Remote: r, Branch: h.Name, SetUpstream: true, ForceLease: force})
	})
	return nil
}

func (a *App) abort() tea.Cmd {
	op := a.work.status.InProgress
	if op == "" {
		a.status = "Nothing to abort."
		return nil
	}
	a.modal = newConfirm("Abort "+op, "Abort the "+op+"? Changes of this operation are removed.", func() tea.Cmd {
		return a.runOp("abort "+op, true, func(ctx context.Context) error { return a.repo.Abort(ctx) })
	})
	return nil
}

// onHistoryAction handles branch, tag and commit actions in the history view.
func (a *App) onHistoryAction(k string) (tea.Cmd, bool) {
	ref, hasRef := a.selectedRef()
	c, hasCommit := a.selectedCommit()
	switch {
	case a.keys.Checkout.Matches(k):
		switch {
		case hasRef:
			return a.runOp("checkout "+ref.Name, true, func(ctx context.Context) error { return a.repo.Checkout(ctx, ref) }), true
		case hasCommit:
			return a.runOp("checkout "+c.ShortHash(), true, func(ctx context.Context) error { return a.repo.CheckoutCommit(ctx, c.Hash) }), true
		}
	case a.keys.NewBranch.Matches(k):
		start, what := "", ""
		switch {
		case hasRef:
			start, what = ref.Hash, ref.Name
		case hasCommit:
			start, what = c.Hash, c.ShortHash()
		default:
			return nil, true
		}
		a.modal = newInput("New branch", "Name of the new branch (starts at "+what+"). HEAD moves to it.", "", func(name string) tea.Cmd {
			if name == "" {
				return nil
			}
			return a.runOp("create branch "+name, true, func(ctx context.Context) error {
				return a.repo.CreateBranch(ctx, name, start, true)
			})
		})
		return nil, true
	case a.keys.Rename.Matches(k):
		if !hasRef || ref.Kind != git.RefLocal {
			a.status = "Select a local branch to rename."
			return nil, true
		}
		old := ref.Name
		a.modal = newInput("Rename branch", "New name for "+old+":", old, func(name string) tea.Cmd {
			if name == "" || name == old {
				return nil
			}
			return a.runOp("rename "+old, true, func(ctx context.Context) error { return a.repo.RenameBranch(ctx, old, name) })
		})
		return nil, true
	case a.keys.Delete.Matches(k):
		if !hasRef {
			return nil, true
		}
		return a.deleteRef(ref), true
	case a.keys.Merge.Matches(k):
		if !hasRef {
			return nil, true
		}
		if ref.IsHead {
			a.status = "This is the current branch."
			return nil, true
		}
		into := a.currentName()
		a.modal = newConfirm("Merge", fmt.Sprintf("Merge %s into %s?", ref.Name, into), func() tea.Cmd {
			return a.runOp("merge "+ref.Name, true, func(ctx context.Context) error { return a.repo.Merge(ctx, ref.Name) })
		})
		return nil, true
	case a.keys.SetUpstream.Matches(k):
		h, ok := a.headRef()
		if !hasRef || ref.Kind != git.RefRemote || !ok {
			a.status = "Select a remote branch while a local branch is checked out."
			return nil, true
		}
		a.modal = newConfirm("Set upstream", fmt.Sprintf("Make %s the upstream of %s?", ref.Name, h.Name), func() tea.Cmd {
			return a.runOp("set upstream", true, func(ctx context.Context) error { return a.repo.SetUpstream(ctx, ref.Name) })
		})
		return nil, true
	case a.keys.Tag.Matches(k):
		if !hasCommit {
			a.status = "Select a commit in the commit list to tag."
			return nil, true
		}
		a.modal = newInput("New tag", "Tag name for "+c.ShortHash()+":", "", func(name string) tea.Cmd {
			if name == "" {
				return nil
			}
			return a.runOp("tag "+name, true, func(ctx context.Context) error { return a.repo.CreateTag(ctx, name, c.Hash) })
		})
		return nil, true
	case a.keys.Rebase.Matches(k):
		onto, label := "", ""
		switch {
		case hasRef:
			onto, label = ref.Name, ref.Name
			if ref.Kind == git.RefTag {
				onto = "refs/tags/" + ref.Name
			}
		case hasCommit:
			onto, label = c.Hash, c.ShortHash()
		default:
			return nil, true
		}
		if hasRef && ref.IsHead {
			a.status = "This is the current branch."
			return nil, true
		}
		cur := a.currentName()
		a.modal = newConfirm("Rebase", fmt.Sprintf("Rebase %s onto %s?\nThis rewrites the commits of %s.", cur, label, cur), func() tea.Cmd {
			return a.runOp("rebase onto "+label, true, func(ctx context.Context) error { return a.repo.Rebase(ctx, onto) })
		})
		return nil, true
	case a.keys.InteractiveBase.Matches(k):
		if !hasCommit {
			a.status = "Select the commit before the first commit to change, in the commit list."
			return nil, true
		}
		return a.openRebaseEditor(c), true
	case a.keys.Pin.Matches(k):
		if !hasRef {
			a.status = "Select a branch or tag in the branch pane (tab)."
			return nil, true
		}
		a.togglePin(ref)
		return nil, true
	case a.keys.Compare.Matches(k):
		return a.markCompare(), true
	case a.keys.Amend.Matches(k):
		return tea.Batch(a.openCommit(true), a.refreshWork()), true
	case a.keys.Reword.Matches(k):
		if !hasCommit {
			a.status = "Select a commit in the commit list."
			return nil, true
		}
		return a.openReword(c), true
	case a.keys.Reset.Matches(k):
		if !hasCommit {
			a.status = "Select a commit in the commit list."
			return nil, true
		}
		return a.resetDialog(c.Hash, c.Subject), true
	case a.keys.FileHistory.Matches(k), a.keys.Blame.Matches(k):
		f, ok := a.selectedFile()
		if !ok {
			a.status = "Select a file in the Files pane (tab)."
			return nil, true
		}
		if a.keys.FileHistory.Matches(k) {
			return a.openFileLog(f.Path), true
		}
		rev := a.detailHash
		if f.Status == "D" {
			rev += "^"
		}
		return a.openBlame(rev, f.Path), true
	case a.keys.CherryPick.Matches(k), a.keys.Revert.Matches(k):
		if !hasCommit {
			a.status = "Select a commit in the commit list."
			return nil, true
		}
		return a.pickOrRevert(c, a.keys.Revert.Matches(k)), true
	}
	return nil, false
}

func (a *App) pickOrRevert(c git.Commit, revert bool) tea.Cmd {
	mainline := 0
	if len(c.Parents) > 1 {
		mainline = 1
	}
	verb, title := "Cherry-pick", "Cherry-pick"
	if revert {
		verb, title = "Revert", "Revert"
	}
	text := fmt.Sprintf("%s %s %q on %s?", verb, c.ShortHash(), c.Subject, a.currentName())
	if mainline > 0 {
		text += "\nThis is a merge commit. The first parent is the mainline."
	}
	a.modal = newConfirm(title, text, func() tea.Cmd {
		return a.runOp(strings.ToLower(verb)+" "+c.ShortHash(), true, func(ctx context.Context) error {
			if revert {
				return a.repo.Revert(ctx, c.Hash, mainline)
			}
			return a.repo.CherryPick(ctx, c.Hash, mainline)
		})
	})
	return nil
}

func (a *App) deleteRef(ref git.Ref) tea.Cmd {
	switch ref.Kind {
	case git.RefLocal:
		if ref.IsHead {
			a.status = "Cannot delete the current branch."
			return nil
		}
		name := ref.Name
		a.modal = newConfirm("Delete branch", "Delete the local branch "+name+"?", func() tea.Cmd {
			return a.runOpErr("delete "+name, true,
				func(ctx context.Context) error { return a.repo.DeleteBranch(ctx, name, false) },
				func(err error) *modal {
					if !git.IsNotMerged(err) {
						return nil
					}
					return newConfirm("Branch is not merged", name+" has commits that are not merged.\nDelete it anyway? These commits can be lost.", func() tea.Cmd {
						return a.runOp("force delete "+name, true, func(ctx context.Context) error { return a.repo.DeleteBranch(ctx, name, true) })
					})
				})
		})
	case git.RefRemote:
		name := ref.Name
		a.modal = newConfirm("Delete remote branch", "Delete "+name+" on the server?\nThis changes the remote repository.", func() tea.Cmd {
			return a.startRemote("delete "+name, func(ctx context.Context, f func(string)) error {
				return a.repo.DeleteRemoteBranch(ctx, name, f)
			})
		})
	default:
		name := ref.Name
		a.modal = newConfirm("Delete tag", "Delete the local tag "+name+"?", func() tea.Cmd {
			return a.runOp("delete tag "+name, true, func(ctx context.Context) error { return a.repo.DeleteTag(ctx, name) })
		})
	}
	return nil
}
