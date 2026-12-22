package ui

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
)

// ---- pinned references ----

func (a *App) pinnedSet() map[string]bool {
	names := a.cfg.Pinned[a.repo.Root()]
	if len(names) == 0 {
		return nil
	}
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set[n] = true
	}
	return set
}

func (a *App) isPinned(r git.Ref) bool { return a.pinnedSet()[r.FullName()] }

// setRefs stores the references. Pinned references come first. The order inside each group is kept.
// refsGit keeps the order of git, so an unpin can restore it.
func (a *App) setRefs(refs []git.Ref) {
	a.refsGit = refs
	sorted := slices.Clone(refs)
	if pins := a.pinnedSet(); len(pins) > 0 {
		sort.SliceStable(sorted, func(i, j int) bool {
			return pins[sorted[i].FullName()] && !pins[sorted[j].FullName()]
		})
	}
	a.refs = sorted
}

// pinnedWith returns a copy of the pinned map with one reference toggled for the project.
func pinnedWith(old map[string][]string, root, full string) (map[string][]string, bool) {
	out := make(map[string][]string, len(old)+1)
	for k, v := range old {
		out[k] = slices.Clone(v)
	}
	list := out[root]
	pinned := !slices.Contains(list, full)
	if pinned {
		list = append(list, full)
	} else {
		list = slices.DeleteFunc(list, func(s string) bool { return s == full })
	}
	if len(list) == 0 {
		delete(out, root)
	} else {
		out[root] = list
	}
	if len(out) == 0 {
		out = nil
	}
	return out, pinned
}

// togglePin pins or unpins the selected reference and keeps the cursor on it.
func (a *App) togglePin(ref git.Ref) {
	root, full := a.repo.Root(), ref.FullName()
	var pinned bool
	a.changeConfig(func(c *config.Config) { c.Pinned, pinned = pinnedWith(a.cfg.Pinned, root, full) })
	a.setRefs(a.refsGit)
	for i, r := range a.refs {
		if r.FullName() == full {
			a.refsList.set(i, len(a.refs), a.lay().refsH-2)
		}
	}
	msg := "Unpinned " + ref.Name
	if pinned {
		msg = "Pinned " + ref.Name + " (it stays at the top of the branch pane)"
	}
	if strings.HasPrefix(a.status, "Saved ") {
		a.status = msg
	}
}

// ---- graph filter ----

func shownHidden(hidden bool) string {
	if hidden {
		return "hidden"
	}
	return "shown"
}

func (a *App) filterSummary() string {
	f := a.filter
	if !f.Active() {
		return "all branches, remotes and tags are shown"
	}
	if f.Only != "" {
		return "only " + strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(f.Only, "refs/heads/"), "refs/remotes/"), "refs/tags/")
	}
	var parts []string
	for _, k := range []struct {
		hide bool
		name string
	}{{f.HideLocal, "local branches"}, {f.HideRemote, "remote branches"}, {f.HideTags, "tags"}} {
		if k.hide {
			parts = append(parts, k.name+" hidden")
		}
	}
	if n := len(f.Hidden); n > 0 {
		parts = append(parts, fmt.Sprintf("%d single ref(s) hidden", n))
	}
	return strings.Join(parts, ", ")
}

// setFilter applies a filter and reloads the commit list.
func (a *App) setFilter(f git.RefFilter) tea.Cmd {
	a.filter = f
	return a.reload()
}

// openFilterDialog shows the filter choices. The dialog closes after each choice.
func (a *App) openFilterDialog() {
	f := a.filter
	ref, hasRef := a.selectedRef()
	toggle := func(set func(f *git.RefFilter)) func() tea.Cmd {
		return func() tea.Cmd {
			n := f
			n.Hidden = slices.Clone(f.Hidden)
			if n.Only != "" {
				a.status = "Only one reference is shown. Press a to show everything first."
				return nil
			}
			set(&n)
			return a.setFilter(n)
		}
	}
	a.modal = newChoice("Graph filter", "Now: "+a.filterSummary()+".\nThe current branch (HEAD) is always followed.", []choice{
		{"l", "local branches: " + shownHidden(f.HideLocal), toggle(func(n *git.RefFilter) { n.HideLocal = !n.HideLocal })},
		{"r", "remote branches: " + shownHidden(f.HideRemote), toggle(func(n *git.RefFilter) { n.HideRemote = !n.HideRemote })},
		{"t", "tags: " + shownHidden(f.HideTags), toggle(func(n *git.RefFilter) { n.HideTags = !n.HideTags })},
		{"h", "hide or show the selected reference (branch pane)", func() tea.Cmd {
			if !hasRef {
				a.status = "Select a branch or tag in the branch pane first (tab)."
				return nil
			}
			if ref.IsHead {
				a.status = "The current branch is always shown."
				return nil
			}
			full := ref.FullName()
			return toggle(func(n *git.RefFilter) {
				if slices.Contains(n.Hidden, full) {
					n.Hidden = slices.DeleteFunc(n.Hidden, func(s string) bool { return s == full })
				} else {
					n.Hidden = append(n.Hidden, full)
				}
			})()
		}},
		{"s", "show only the selected reference", func() tea.Cmd {
			if !hasRef {
				a.status = "Select a branch or tag in the branch pane first (tab)."
				return nil
			}
			return a.setFilter(git.RefFilter{Only: ref.FullName()})
		}},
		{"a", "show everything", func() tea.Cmd { return a.setFilter(git.RefFilter{}) }},
	})
}

// ---- jump ----

type jumpResolvedMsg struct {
	repo git.Client
	rev  string
	hash string
	err  error
}

// openJumpDialog offers quick targets and a free text target.
func (a *App) openJumpDialog() {
	a.modal = newChoice("Jump to", "Select a commit in the history view.", []choice{
		{"h", "HEAD (the current commit)", func() tea.Cmd { return a.resolveJump("HEAD") }},
		{"u", "the upstream of the current branch", func() tea.Cmd {
			h, ok := a.headRef()
			if !ok || h.Upstream == "" {
				a.status = "The current branch has no upstream."
				return nil
			}
			return a.resolveJump("refs/remotes/" + h.Upstream)
		}},
		{"p", "the previous branch (@{-1})", func() tea.Cmd { return a.resolveJump("@{-1}") }},
		{"n", "a branch, tag or hash that you type", func() tea.Cmd {
			a.modal = newInput("Jump to", "Branch, tag or commit hash (a short hash works):", "", func(s string) tea.Cmd {
				if s == "" {
					return nil
				}
				return a.resolveJump(s)
			})
			return nil
		}},
	})
}

func (a *App) resolveJump(rev string) tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		h, err := repo.ResolveCommit(context.Background(), rev)
		return jumpResolvedMsg{repo: repo, rev: rev, hash: h, err: err}
	}
}

func (a *App) onJumpResolved(msg jumpResolvedMsg) tea.Cmd {
	if msg.repo != a.repo {
		return nil
	}
	if msg.err != nil {
		a.modal = newMessage("Cannot jump", fmt.Sprintf("No commit found for %q.", msg.rev))
		return nil
	}
	return a.startJump(msg.hash)
}

func (a *App) commitIndex(hash string) int {
	return slices.IndexFunc(a.commits, func(c git.Commit) bool { return c.Hash == hash })
}

// selectCommit shows the history view with the commit selected.
func (a *App) selectCommit(i int) tea.Cmd {
	a.closeScreen()
	a.jumpTarget = ""
	a.mode = modeHistory
	a.focus = paneCommits
	a.resize()
	a.commitsList.set(i, len(a.commits), a.paneHeight(paneCommits))
	return a.loadSelected()
}

// startJump selects a commit in the commit list. If the commit is not loaded, it loads more pages
// until it finds the commit. Any key cancels the search.
func (a *App) startJump(hash string) tea.Cmd {
	if i := a.commitIndex(hash); i >= 0 {
		return a.selectCommit(i)
	}
	if a.commitsDone {
		a.status = "The commit is not in the shown history. Check the graph filter (V)."
		return nil
	}
	a.closeScreen()
	a.mode = modeHistory
	a.focus = paneCommits
	a.resize()
	a.jumpTarget = hash
	a.status = "Looking for the commit… (any key cancels)"
	if a.commitsLoading {
		return nil // onCommits continues when the page arrives
	}
	return a.loadCommits(len(a.commits))
}

// continueJump runs after a page of commits arrived.
func (a *App) continueJump() tea.Cmd {
	if a.jumpTarget == "" {
		return nil
	}
	if i := a.commitIndex(a.jumpTarget); i >= 0 {
		a.status = ""
		return a.selectCommit(i)
	}
	if a.commitsDone {
		a.jumpTarget = ""
		a.status = "The commit is not in the shown history. Check the graph filter (V)."
		return nil
	}
	return a.loadCommits(len(a.commits))
}

// ---- compare ----

// cmpTarget is one side of a comparison.
type cmpTarget struct {
	rev   string // revision for git
	label string // text for the user
}

const compareLimit = 500

// markCompare sets the base of a comparison, or opens the comparison when a base exists.
func (a *App) markCompare() tea.Cmd {
	var t cmpTarget
	if ref, ok := a.selectedRef(); ok {
		t = cmpTarget{rev: ref.FullName(), label: ref.Name}
	} else if c, ok := a.selectedCommit(); ok {
		t = cmpTarget{rev: c.Hash, label: c.ShortHash()}
	} else {
		a.status = "Select a branch, tag or commit to compare."
		return nil
	}
	if a.cmpBase == nil {
		a.cmpBase = &t
		a.status = "Compare base: " + t.label + ". Select a second branch or commit and press = again. esc cancels."
		return nil
	}
	base := *a.cmpBase
	if base.rev == t.rev {
		a.status = "Select a different branch or commit to compare with " + base.label + "."
		return nil
	}
	a.cmpBase = nil
	return a.openCompare(base, t)
}

func (a *App) openCompare(from, to cmpTarget) tea.Cmd {
	repo := a.repo
	s := &screen{kind: screenCompare, title: "Compare " + from.label + " → " + to.label, cmpFrom: from, cmpTo: to}
	return a.openScreen(s, func(ctx context.Context) screenDataMsg {
		c, err := repo.Compare(ctx, from.rev, to.rev, compareLimit)
		return screenDataMsg{cmp: &c, err: err}
	})
}

// cmpRows returns the number of rows of a comparison: one for the whole diff, then the commits.
func (s *screen) cmpRows() int {
	if s.cmp == nil {
		return 0
	}
	return 1 + len(s.cmp.Ahead) + len(s.cmp.Behind)
}

// cmpCommit returns the commit of row i. Row 0 is the whole diff and has no commit.
// The second result is true for a commit that only the second side has.
func (s *screen) cmpCommit(i int) (c git.Commit, onlyTo, ok bool) {
	if s.cmp == nil || i <= 0 || i > len(s.cmp.Ahead)+len(s.cmp.Behind) {
		return git.Commit{}, false, false
	}
	if i <= len(s.cmp.Ahead) {
		return s.cmp.Ahead[i-1], true, true
	}
	return s.cmp.Behind[i-1-len(s.cmp.Ahead)], false, true
}

func (a *App) compareTitle() string {
	s := a.screen
	if s.cmp == nil {
		return s.title
	}
	t := fmt.Sprintf("%s: %d only in %s, %d only in %s", s.title, len(s.cmp.Ahead), s.cmpTo.label, len(s.cmp.Behind), s.cmpFrom.label)
	if s.cmp.Truncated {
		t += fmt.Sprintf(" (first %d shown)", compareLimit)
	}
	return t
}

// compareSummary is the text of row 0.
func (s *screen) compareSummary() string {
	stat := s.cmp.Stat
	if stat == "" {
		stat = "no file differences"
	}
	t := "Diff " + s.cmpFrom.label + " → " + s.cmpTo.label + ": " + stat
	if s.cmp.MergeBase == "" {
		t += " (no common history)"
	}
	return t
}

// ---- white space option ----

func (a *App) diffOpts() git.DiffOptions { return git.DiffOptions{IgnoreSpace: a.ignoreWS} }

// wsKey is part of the cache key of every diff, so a toggle loads the diff again.
func (a *App) wsKey() string {
	if a.ignoreWS {
		return "\x00-w"
	}
	return ""
}

// toggleIgnoreSpace turns "ignore white space" on or off and loads the shown diff again.
func (a *App) toggleIgnoreSpace() tea.Cmd {
	a.ignoreWS = !a.ignoreWS
	state := "off"
	if a.ignoreWS {
		state = "on"
	}
	a.status = "Ignore white space: " + state
	if a.ignoreWS && a.mode == modeChanges {
		a.status += ". Hunk and line staging need it off."
	}
	var cmds []tea.Cmd
	if a.screen != nil {
		return a.schedulePreview()
	}
	if a.mode == modeChanges {
		cmds = append(cmds, a.syncWorkDiff())
	} else {
		a.diffKey = ""
		cmds = append(cmds, a.loadDiff())
	}
	return tea.Batch(cmds...)
}

// ---- inline merge tool ----

// splitKeep splits text into lines that keep their line ending. An empty text has no lines.
func splitKeep(text string) []string {
	if text == "" {
		return nil
	}
	return strings.SplitAfter(strings.TrimSuffix(text, "\n"), "\n")
}
